package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/300Ech/codepatch/internal/config"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/spf13/cobra"
)

func newInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create a default .codepatch.yml",
		RunE: func(cmd *cobra.Command, args []string) error {
			git := gitpkg.NewRunner()
			root, err := git.Root()
			if err != nil {
				return err
			}
			path := filepath.Join(root, config.FileName)
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("%s already exists", config.FileName)
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			data, err := config.RenderDefault()
			if err != nil {
				return err
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				return err
			}
			fmt.Printf("Created %s\n", config.FileName)
			return nil
		},
	}
}
