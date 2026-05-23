package cli

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/300Ech/codepatch/internal/artifacts"
	"github.com/300Ech/codepatch/internal/config"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/300Ech/codepatch/internal/metrics"
	"github.com/300Ech/codepatch/internal/patch"
	"github.com/spf13/cobra"
)

func newApplyCommand() *cobra.Command {
	var fromClipboard bool
	var allowDirty bool
	var noBranch bool
	var showDiff bool

	cmd := &cobra.Command{
		Use:   "apply [patch-file]",
		Short: "Validate and safely apply an AI-generated git diff",
		Args: func(cmd *cobra.Command, args []string) error {
			if fromClipboard {
				if len(args) != 0 {
					return fmt.Errorf("do not pass a patch file with --from-clipboard")
				}
				return nil
			}
			if len(args) != 1 {
				return fmt.Errorf("pass a patch file or use --from-clipboard")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			git := gitpkg.NewRunner()
			root, err := resolveRepoRoot()
			if err != nil {
				return err
			}
			cfg, err := config.Load(root)
			if err != nil {
				return err
			}
			status, err := git.StatusPorcelain(root)
			if err != nil {
				return err
			}
			dirtyPaths := dirtyPathsFromPorcelain(status)
			if len(dirtyPaths) > 0 && !allowDirty {
				if cfg.Apply.AllowCodepatchDirty && artifacts.OnlyCodepatchPaths(dirtyPaths) {
					fmt.Println("Working tree has only codepatch artifacts; continuing.")
					fmt.Println()
				} else {
					return fmt.Errorf("working tree has uncommitted source changes; use --allow-dirty to override")
				}
			}
			data, err := readPatchInput(root, args, fromClipboard)
			if err != nil {
				return err
			}
			record := metrics.NewRecord("apply", cfg.Metrics.TokenCharsRatio)
			record.InputChars = len(data)
			record.PatchChars = len(data)
			record.PatchEstimatedTokens = metrics.EstimateTokens(len(data), cfg.Metrics.TokenCharsRatio)
			record.PatchPath = argsPatchPath(args, fromClipboard)
			insertions, deletions := metrics.CountInsertionsDeletions(string(data))
			record.Insertions = insertions
			record.Deletions = deletions
			stored, err := patch.Store(root, data, time.Now(), patchInputPath(root, args, fromClipboard))
			if err != nil {
				return err
			}
			record.PatchPath = stored
			storedData, err := os.ReadFile(stored)
			if err != nil {
				return err
			}
			if err := patch.Validate(storedData, patch.ValidationOptions{MaxPatchSizeKB: cfg.MaxPatchSizeKB}); err != nil {
				record.Success = false
				record.Result = "validation_failed"
				_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
				return err
			}
			record.ValidationPassed = true
			if len(bytes.TrimSpace(storedData)) == 0 {
				fmt.Printf("Empty diff received. No changes applied.\nPatch saved to: %s\n", stored)
				record.AppliedSuccessfully = true
				record.Result = "empty_patch"
				_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
				return nil
			}
			if out, err := git.ApplyCheck(root, stored); err != nil {
				if out != "" {
					fmt.Fprintln(os.Stderr, out)
				}
				record.Success = false
				record.Result = "validation_failed"
				_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
				return fmt.Errorf("patch validation failed")
			}

			branch := ""
			if !noBranch {
				branch = "codepatch/apply-" + time.Now().Format("20060102-150405")
				if err := git.CreateBranch(root, branch); err != nil {
					return err
				}
				record.BranchCreated = true
			}
			if out, err := git.Apply3Way(root, stored); err != nil {
				if out != "" {
					fmt.Fprintln(os.Stderr, out)
				}
				record.Success = false
				record.Result = "apply_failed"
				_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
				return fmt.Errorf("patch apply failed")
			}
			record.AppliedSuccessfully = true
			record.Result = "applied"

			names, err := git.DiffNameOnly(root)
			if err != nil {
				return err
			}
			record.FilesChanged = metrics.CountChangedFiles(names)
			stat, err := git.DiffStat(root)
			if err != nil {
				return err
			}

			fmt.Println("Patch applied successfully.")
			fmt.Println()
			if branch != "" {
				fmt.Println("Branch:")
				fmt.Println(branch)
				fmt.Println()
			}
			fmt.Println("Files changed:")
			fmt.Print(names)
			fmt.Println()
			fmt.Println("Stats:")
			fmt.Print(stat)

			if showDiff {
				diff, err := git.Diff(root)
				if err != nil {
					return err
				}
				fmt.Println()
				fmt.Println("Diff:")
				fmt.Print(diff)
			}
			_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
			return nil
		},
	}

	cmd.Flags().BoolVar(&fromClipboard, "from-clipboard", false, "Read patch from the macOS clipboard using pbpaste")
	cmd.Flags().BoolVar(&allowDirty, "allow-dirty", false, "Allow applying when the working tree has uncommitted changes")
	cmd.Flags().BoolVar(&noBranch, "no-branch", false, "Do not create a safety branch before applying")
	cmd.Flags().BoolVar(&showDiff, "show-diff", false, "Show the full diff after applying")
	return cmd
}

func argsPatchPath(args []string, fromClipboard bool) string {
	if fromClipboard || len(args) == 0 {
		return "clipboard"
	}
	return args[0]
}

func dirtyPathsFromPorcelain(status string) []string {
	var paths []string
	for _, line := range strings.Split(status, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if len(line) < 4 {
			continue
		}
		pathPart := strings.TrimSpace(line[3:])
		if strings.Contains(pathPart, " -> ") {
			for _, part := range strings.Split(pathPart, " -> ") {
				paths = append(paths, cleanStatusPath(part))
			}
			continue
		}
		paths = append(paths, cleanStatusPath(pathPart))
	}
	return paths
}

func cleanStatusPath(path string) string {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, `"`)
	return path
}

func patchInputPath(root string, args []string, fromClipboard bool) string {
	if fromClipboard || len(args) == 0 {
		return ""
	}
	path := args[0]
	if filepath.IsAbs(path) {
		return path
	}
	if artifacts.IsCodepatchPath(path) {
		return filepath.Join(root, path)
	}
	if _, err := os.Stat(path); err == nil {
		abs, absErr := filepath.Abs(path)
		if absErr == nil {
			return abs
		}
		return path
	}
	return filepath.Join(root, path)
}

func readPatchInput(root string, args []string, fromClipboard bool) ([]byte, error) {
	if fromClipboard {
		out, err := exec.Command("pbpaste").Output()
		if err != nil {
			return nil, fmt.Errorf("read clipboard with pbpaste: %w", err)
		}
		return out, nil
	}
	path := args[0]
	if !filepath.IsAbs(path) && artifacts.IsCodepatchPath(path) {
		return os.ReadFile(filepath.Join(root, path))
	}
	data, err := os.ReadFile(path)
	if err == nil || filepath.IsAbs(args[0]) {
		return data, err
	}
	return os.ReadFile(filepath.Join(root, path))
}
