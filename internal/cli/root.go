package cli

import "github.com/spf13/cobra"

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "codepatch",
		Short:        "Safely apply AI-generated unified git diffs",
		SilenceUsage: true,
	}

	cmd.AddCommand(newContextCommand())
	cmd.AddCommand(newApplyCommand())
	cmd.AddCommand(newVerifyCommand())
	cmd.AddCommand(newReportCommand())
	cmd.AddCommand(newFixContextCommand())
	cmd.AddCommand(newCompressPromptCommand())
	cmd.AddCommand(newRepoMapCommand())
	cmd.AddCommand(newInvestigateCommand())
	cmd.AddCommand(newInitCommand())

	return cmd
}
