package cli

import "github.com/spf13/cobra"

var noMetricsSummary bool

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "codepatch",
		Short:        "Safely apply AI-generated unified git diffs",
		SilenceUsage: true,
	}
	cmd.PersistentFlags().BoolVar(&noMetricsSummary, "no-metrics-summary", false, "Hide metrics summary while still recording metrics")

	cmd.AddCommand(newContextCommand())
	cmd.AddCommand(newApplyCommand())
	cmd.AddCommand(newVerifyCommand())
	cmd.AddCommand(newReportCommand())
	cmd.AddCommand(newFixContextCommand())
	cmd.AddCommand(newCompressPromptCommand())
	cmd.AddCommand(newRepoMapCommand())
	cmd.AddCommand(newInvestigateCommand())
	cmd.AddCommand(newMetricsCommand())
	cmd.AddCommand(newCleanCommand())
	cmd.AddCommand(newInitCommand())

	return cmd
}
