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
	var repoOverride string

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
			currentRoot, err := resolveRepoRoot()
			if err != nil {
				currentRoot = ""
			}
			root, err := resolveApplyRepoRoot(git, currentRoot, args, fromClipboard, repoOverride)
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
				if !cfg.Apply.AllowCodepatchDirty || !artifacts.OnlyCodepatchPaths(dirtyPaths) {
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
			now := time.Now()
			branch, _ := git.Branch(root)
			stored, err := patch.Store(root, data, now, patchInputPath(root, args, fromClipboard), patch.NewMetadata(root, branch, now))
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

			if !noBranch {
				branch := "codepatch/apply-" + time.Now().Format("20060102-150405")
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
			fmt.Println("Applied:")
			fmt.Println(relDisplayPath(root, stored))
			fmt.Println("Changed:")
			changed := nonEmptyLines(names)
			for i, name := range changed {
				if i >= 2 {
					fmt.Printf("- +%d more\n", len(changed)-i)
					break
				}
				fmt.Println("- " + name)
			}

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
	cmd.Flags().StringVar(&repoOverride, "repo", "", "Apply in this repository instead of the current directory")
	return cmd
}

func resolveApplyRepoRoot(git gitpkg.Runner, currentRoot string, args []string, fromClipboard bool, repoOverride string) (string, error) {
	if repoOverride != "" {
		return git.RootAt(repoOverride)
	}
	metadata, ok, err := readApplyMetadata(currentRoot, args, fromClipboard)
	if err != nil {
		return "", err
	}
	if !ok || strings.TrimSpace(metadata.RepoRoot) == "" {
		if currentRoot == "" {
			return "", fmt.Errorf("current directory is not inside a git repository")
		}
		return currentRoot, nil
	}
	targetRoot, err := git.RootAt(metadata.RepoRoot)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(metadata.RepoName) == "" {
		metadata.RepoName = filepath.Base(targetRoot)
	}
	currentDirName := currentDirectoryName()
	if currentRoot != "" {
		currentDirName = filepath.Base(currentRoot)
	}
	if !samePath(currentRoot, targetRoot) {
		fmt.Println("Patch target repo:")
		fmt.Println(metadata.RepoName)
		fmt.Println()
		fmt.Println("Current directory:")
		fmt.Println(currentDirName)
		fmt.Println()
		fmt.Println("Applying to target repo automatically.")
		fmt.Println()
	}
	return targetRoot, nil
}

func readApplyMetadata(currentRoot string, args []string, fromClipboard bool) (patch.Metadata, bool, error) {
	patchPath := metadataInputPath(currentRoot, args, fromClipboard)
	if patchPath == "" {
		return patch.Metadata{}, false, nil
	}
	return patch.ReadMetadata(patchPath)
}

func metadataInputPath(currentRoot string, args []string, fromClipboard bool) string {
	if fromClipboard || len(args) == 0 {
		return ""
	}
	path := args[0]
	if filepath.IsAbs(path) {
		return path
	}
	if _, err := os.Stat(path); err == nil {
		abs, absErr := filepath.Abs(path)
		if absErr == nil {
			return abs
		}
		return path
	}
	if currentRoot != "" && artifacts.IsCodepatchPath(path) {
		return filepath.Join(currentRoot, path)
	}
	return path
}

func samePath(left, right string) bool {
	if left == "" || right == "" {
		return false
	}
	leftAbs, leftErr := filepath.Abs(left)
	rightAbs, rightErr := filepath.Abs(right)
	if leftErr == nil {
		left = leftAbs
	}
	if rightErr == nil {
		right = rightAbs
	}
	leftClean, leftErr := filepath.EvalSymlinks(left)
	rightClean, rightErr := filepath.EvalSymlinks(right)
	if leftErr == nil {
		left = leftClean
	}
	if rightErr == nil {
		right = rightClean
	}
	return filepath.Clean(left) == filepath.Clean(right)
}

func currentDirectoryName() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return filepath.Base(wd)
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
