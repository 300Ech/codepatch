package cli

import (
	"fmt"

	"github.com/everts/codepatch/internal/config"
	gitpkg "github.com/everts/codepatch/internal/git"
	"github.com/everts/codepatch/internal/smartcontext"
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
			return nil
		},
	}
}
