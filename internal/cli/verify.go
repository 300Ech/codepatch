package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/everts/codepatch/internal/config"
	gitpkg "github.com/everts/codepatch/internal/git"
	"github.com/everts/codepatch/internal/report"
	"github.com/everts/codepatch/internal/runner"
	"github.com/spf13/cobra"
)

func newVerifyCommand() *cobra.Command {
	var aiReport bool
	var alwaysReport bool

	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Run verification commands from .codepatch.yml",
		RunE: func(cmd *cobra.Command, args []string) error {
			git := gitpkg.NewRunner()
			root, err := git.Root()
			if err != nil {
				return err
			}
			cfg, err := config.Load(root)
			if err != nil {
				return err
			}
			if len(cfg.Verify) == 0 {
				fmt.Println("No verification commands configured.")
				return nil
			}
			if aiReport || alwaysReport {
				return runVerifyWithAIReport(root, cfg, git, alwaysReport)
			}
			for _, command := range cfg.Verify {
				fmt.Printf("Running: %s\n", command)
				out, err := runner.Run(command, root)
				if out != "" {
					fmt.Print(out)
				}
				if err != nil {
					return err
				}
			}
			fmt.Println("Verification completed successfully.")
			return nil
		},
	}

	cmd.Flags().BoolVar(&aiReport, "ai-report", false, "Write compact AI-ready failure report under .codepatch/sessions")
	cmd.Flags().BoolVar(&alwaysReport, "always-report", false, "Write an AI report even when verification succeeds")
	return cmd
}

func runVerifyWithAIReport(root string, cfg config.Config, git gitpkg.Runner, alwaysReport bool) error {
	var raw strings.Builder
	for _, command := range cfg.Verify {
		fmt.Printf("Running: %s\n", command)
		fmt.Fprintf(&raw, "$ %s\n", command)
		result, err := runner.RunWithResult(command, root)
		raw.WriteString(result.Output)
		if !strings.HasSuffix(result.Output, "\n") {
			raw.WriteString("\n")
		}
		if result.Output != "" {
			fmt.Print(result.Output)
		}
		if err == nil {
			fmt.Fprintf(&raw, "# exit code: %d\n\n", result.ExitCode)
			continue
		}
		fmt.Fprintf(&raw, "# exit code: %d\n", result.ExitCode)

		output, reportErr := generateVerifyReport(root, cfg, git, command, result.ExitCode, raw.String())
		if reportErr != nil {
			return reportErr
		}
		fmt.Println()
		fmt.Println("Verification failed.")
		fmt.Println("AI report written to:")
		fmt.Println(output.ReportPath)
		fmt.Println()
		fmt.Println("Raw log:")
		fmt.Println(output.RawLogPath)
		return err
	}
	fmt.Println("Verification completed successfully.")
	if alwaysReport {
		output, err := generateVerifyReport(root, cfg, git, "all verification commands", 0, raw.String())
		if err != nil {
			return err
		}
		fmt.Println("AI report written to:")
		fmt.Println(output.ReportPath)
	}
	return nil
}

func generateVerifyReport(root string, cfg config.Config, git gitpkg.Runner, command string, exitCode int, raw string) (report.Output, error) {
	diff, err := git.Diff(root)
	if err != nil {
		return report.Output{}, err
	}
	changedFiles, err := git.DiffNameOnly(root)
	if err != nil {
		return report.Output{}, err
	}
	originalPatch := latestStoredPatch(root)
	return report.Generate(report.Input{
		Root:          root,
		Command:       command,
		ExitCode:      exitCode,
		RawOutput:     raw,
		Diff:          diff,
		ChangedFiles:  changedFiles,
		OriginalPatch: originalPatch,
		Config:        cfg.AIReport,
	})
}

func latestStoredPatch(root string) string {
	dir := filepath.Join(root, ".codepatch", "patches")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	latest := ""
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".patch" {
			continue
		}
		if latest == "" || entry.Name() > latest {
			latest = entry.Name()
		}
	}
	if latest == "" {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(dir, latest))
	if err != nil {
		return ""
	}
	return string(data)
}
