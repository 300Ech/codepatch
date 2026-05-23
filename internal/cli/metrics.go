package cli

import (
	"fmt"

	"github.com/300Ech/codepatch/internal/config"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/300Ech/codepatch/internal/metrics"
	"github.com/spf13/cobra"
)

func newMetricsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "metrics",
		Short: "Inspect local codepatch metrics",
	}
	cmd.AddCommand(newMetricsSummaryCommand())
	cmd.AddCommand(newMetricsHistoryCommand())
	cmd.AddCommand(newMetricsCompareCommand())
	cmd.AddCommand(newMetricsResetCommand())
	return cmd
}

func metricsRootAndConfig() (string, config.Config, error) {
	git := gitpkg.NewRunner()
	root, err := git.Root()
	if err != nil {
		return "", config.Config{}, err
	}
	cfg, err := config.Load(root)
	return root, cfg, err
}

func newMetricsSummaryCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "summary",
		Short: "Show latest metrics",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, _, err := metricsRootAndConfig()
			if err != nil {
				return err
			}
			record, err := metrics.LoadLatest(root)
			if err != nil {
				return err
			}
			fmt.Println("Last session:")
			fmt.Printf("- command: %s\n", record.Command)
			fmt.Printf("- estimated tokens: %d\n", record.EstimatedTokens)
			if record.FilesIncluded > 0 {
				fmt.Printf("- files included: %d\n", record.FilesIncluded)
			}
			if record.ReductionPercent > 0 {
				fmt.Printf("- reduction: %.1f%%\n", record.ReductionPercent)
			}
			fmt.Printf("- success: %v\n", record.Success)
			return nil
		},
	}
}

func newMetricsHistoryCommand() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "history",
		Short: "Show metrics history rows",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, _, err := metricsRootAndConfig()
			if err != nil {
				return err
			}
			records, err := metrics.LoadHistory(root, limit)
			if err != nil {
				return err
			}
			fmt.Println("timestamp | command | estimated tokens | files | result")
			for _, record := range records {
				files := record.FilesIncluded
				if files == 0 {
					files = record.FilesChanged
				}
				result := record.Result
				if result == "" && record.Success {
					result = "success"
				}
				if result == "" {
					result = "failed"
				}
				fmt.Printf("%s | %s | %d | %d | %s\n", record.Timestamp, record.Command, record.EstimatedTokens, files, result)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "Number of history rows to show")
	return cmd
}

func newMetricsCompareCommand() *cobra.Command {
	var baselineName string
	var baselineInput int
	var baselineOutput int
	var codepatchInput int
	var codepatchOutput int
	var task string
	cmd := &cobra.Command{
		Use:   "compare",
		Short: "Compare token usage against an external baseline",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, _, err := metricsRootAndConfig()
			if err != nil {
				return err
			}
			c := metrics.NewComparison(task, baselineName, baselineInput, baselineOutput, codepatchInput, codepatchOutput)
			if err := metrics.SaveComparison(root, c); err != nil {
				return err
			}
			fmt.Printf("Task: %s\n\n", task)
			fmt.Printf("%s:\n- input tokens: %d\n- output tokens: %d\n- total: %d\n\n", baselineName, baselineInput, baselineOutput, c.BaselineTotal)
			fmt.Printf("Codepatch:\n- input tokens: %d\n- output tokens: %d\n- total: %d\n\n", codepatchInput, codepatchOutput, c.CodepatchTotal)
			fmt.Printf("Savings:\n- tokens saved: %d\n- savings: %.1f%%\n", c.TokensSaved, c.SavingsPercent)
			return nil
		},
	}
	cmd.Flags().StringVar(&baselineName, "baseline-name", "baseline", "Baseline tool name")
	cmd.Flags().IntVar(&baselineInput, "baseline-input", 0, "Baseline input tokens")
	cmd.Flags().IntVar(&baselineOutput, "baseline-output", 0, "Baseline output tokens")
	cmd.Flags().IntVar(&codepatchInput, "codepatch-input", 0, "Codepatch input tokens")
	cmd.Flags().IntVar(&codepatchOutput, "codepatch-output", 0, "Codepatch output tokens")
	cmd.Flags().StringVar(&task, "task", "task", "Task name")
	return cmd
}

func newMetricsResetCommand() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "reset",
		Short: "Delete local metrics after confirmation",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes {
				return fmt.Errorf("refusing to reset metrics without --yes")
			}
			root, _, err := metricsRootAndConfig()
			if err != nil {
				return err
			}
			if err := metrics.Reset(root); err != nil {
				return err
			}
			fmt.Println("Metrics reset.")
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deleting local metrics")
	return cmd
}
