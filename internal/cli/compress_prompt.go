package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/300Ech/codepatch/internal/compress"
	"github.com/300Ech/codepatch/internal/config"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/300Ech/codepatch/internal/metrics"
	"github.com/spf13/cobra"
)

func newCompressPromptCommand() *cobra.Command {
	var mode string
	cmd := &cobra.Command{
		Use:   "compress-prompt [file]",
		Short: "Compress a verbose prompt into compact AI-ready instructions",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var data []byte
			var err error
			if len(args) == 1 {
				data, err = os.ReadFile(args[0])
			} else {
				data, err = io.ReadAll(os.Stdin)
			}
			if err != nil {
				return err
			}
			output := compress.Prompt(string(data), compress.Mode(mode))
			fmt.Println(output)
			git := gitpkg.NewRunner()
			root, err := git.Root()
			if err == nil {
				cfg, err := config.Load(root)
				if err == nil {
					record := metrics.NewRecord("compress-prompt", cfg.Metrics.TokenCharsRatio)
					record.InputChars = len(data)
					record.OutputChars = len(output)
					record.ReductionPercent = metrics.ReductionPercent(record.InputChars, record.OutputChars)
					record.CompressionMode = mode
					_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&mode, "compression", string(compress.Medium), "Compression mode: light, medium, aggressive")
	return cmd
}
