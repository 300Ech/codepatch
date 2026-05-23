package cli

import (
	"fmt"
	"os"

	"github.com/300Ech/codepatch/internal/config"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/300Ech/codepatch/internal/metrics"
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
			raw, _ := os.ReadFile(output.RawLogPath)
			ai, _ := os.ReadFile(output.ReportPath)
			errCount, warnCount := metrics.CountErrorsWarnings(string(raw))
			record := metrics.NewRecord("report", cfg.Metrics.TokenCharsRatio)
			record.InputChars = len(raw)
			record.OutputChars = len(ai)
			record.RawLogChars = len(raw)
			record.RawLogEstimatedTokens = metrics.EstimateTokens(len(raw), cfg.Metrics.TokenCharsRatio)
			record.AIReportChars = len(ai)
			record.AIReportEstimatedTokens = metrics.EstimateTokens(len(ai), cfg.Metrics.TokenCharsRatio)
			record.ReductionPercent = metrics.ReductionPercent(len(raw), len(ai))
			record.ErrorCount = errCount
			record.WarningCount = warnCount
			record.SessionPath = output.ReportPath
			_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
			return nil
		},
	}
}
