package cli

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/300Ech/codepatch/internal/config"
	gitpkg "github.com/300Ech/codepatch/internal/git"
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
			root, err := git.Root()
			if err != nil {
				return err
			}
			clean, err := git.IsClean(root)
			if err != nil {
				return err
			}
			if !clean && !allowDirty {
				return fmt.Errorf("working tree has uncommitted changes; use --allow-dirty to override")
			}

			cfg, err := config.Load(root)
			if err != nil {
				return err
			}
			data, err := readPatchInput(args, fromClipboard)
			if err != nil {
				return err
			}
			stored, err := patch.Store(root, data, time.Now())
			if err != nil {
				return err
			}
			storedData, err := os.ReadFile(stored)
			if err != nil {
				return err
			}
			if err := patch.Validate(storedData, patch.ValidationOptions{MaxPatchSizeKB: cfg.MaxPatchSizeKB}); err != nil {
				return err
			}
			if len(bytes.TrimSpace(storedData)) == 0 {
				fmt.Printf("Empty diff received. No changes applied.\nPatch saved to: %s\n", stored)
				return nil
			}
			if out, err := git.ApplyCheck(root, stored); err != nil {
				if out != "" {
					fmt.Fprintln(os.Stderr, out)
				}
				return fmt.Errorf("patch validation failed")
			}

			branch := ""
			if !noBranch {
				branch = "codepatch/apply-" + time.Now().Format("20060102-150405")
				if err := git.CreateBranch(root, branch); err != nil {
					return err
				}
			}
			if out, err := git.Apply3Way(root, stored); err != nil {
				if out != "" {
					fmt.Fprintln(os.Stderr, out)
				}
				return fmt.Errorf("patch apply failed")
			}

			names, err := git.DiffNameOnly(root)
			if err != nil {
				return err
			}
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
			return nil
		},
	}

	cmd.Flags().BoolVar(&fromClipboard, "from-clipboard", false, "Read patch from the macOS clipboard using pbpaste")
	cmd.Flags().BoolVar(&allowDirty, "allow-dirty", false, "Allow applying when the working tree has uncommitted changes")
	cmd.Flags().BoolVar(&noBranch, "no-branch", false, "Do not create a safety branch before applying")
	cmd.Flags().BoolVar(&showDiff, "show-diff", false, "Show the full diff after applying")
	return cmd
}

func readPatchInput(args []string, fromClipboard bool) ([]byte, error) {
	if fromClipboard {
		out, err := exec.Command("pbpaste").Output()
		if err != nil {
			return nil, fmt.Errorf("read clipboard with pbpaste: %w", err)
		}
		return out, nil
	}
	return os.ReadFile(args[0])
}
