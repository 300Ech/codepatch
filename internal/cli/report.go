package cli

import (
	"fmt"

	"github.com/300Ech/codepatch/internal/config"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/300Ech/codepatch/internal/report"
	"github.com/spf13/cobra"
)

func newReportCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "report",
		Short: "Regenerate ai-report.txt from the latest codepatch session",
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
			output, err := report.Regenerate(root, cfg.AIReport)
			if err != nil {
				return err
			}
			fmt.Println("AI report written to:")
			fmt.Println(output.ReportPath)
			return nil
		},
	}
}
