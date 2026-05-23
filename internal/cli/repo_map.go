package cli

import (
	"fmt"
	"os"

	"github.com/300Ech/codepatch/internal/config"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/300Ech/codepatch/internal/metrics"
	"github.com/300Ech/codepatch/internal/smartcontext"
	"github.com/spf13/cobra"
)

func newRepoMapCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "repo-map",
		Short: "Generate a lightweight repository symbol map",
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
			path, err := smartcontext.WriteRepoMap(root, cfg)
			if err != nil {
				return err
			}
			fmt.Println("Repo map written to:")
			fmt.Println(path)
			data, _ := os.ReadFile(path)
			record := metrics.NewRecord("repo-map", cfg.Metrics.TokenCharsRatio)
			record.OutputChars = len(data)
			record.EstimatedTokens = metrics.EstimateTokens(len(data), cfg.Metrics.TokenCharsRatio)
			record.LinesIncluded = metrics.CountLines(string(data))
			_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
			return nil
		},
	}
}
