package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/300Ech/codepatch/internal/config"
	"github.com/spf13/cobra"
)

func newInitCommand() *cobra.Command {
	var noGitignore bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Create a default .codepatch.yml",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := resolveRepoRoot()
			if err != nil {
				return err
			}
			path := filepath.Join(root, config.FileName)
			if _, err := os.Stat(path); err == nil {
				fmt.Printf("%s already exists\n", config.FileName)
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			} else {
				data, err := config.RenderDefault()
				if err != nil {
					return err
				}
				if err := os.WriteFile(path, data, 0o644); err != nil {
					return err
				}
				fmt.Printf("Created %s\n", config.FileName)
			}
			if !noGitignore {
				if err := ensureCodepatchGitignore(root); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&noGitignore, "no-gitignore", false, "Do not update .gitignore with codepatch runtime artifacts")
	return cmd
}

func ensureCodepatchGitignore(root string) error {
	path := filepath.Join(root, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	content := string(data)
	lines := strings.Split(content, "\n")
	hasCodepatch := false
	hasConfigException := false
	for _, line := range lines {
		switch strings.TrimSpace(line) {
		case ".codepatch/":
			hasCodepatch = true
		case "!.codepatch.yml":
			hasConfigException = true
		}
	}
	if hasCodepatch && hasConfigException {
		return nil
	}

	var b strings.Builder
	b.WriteString(content)
	if content != "" && !strings.HasSuffix(content, "\n") {
		b.WriteString("\n")
	}
	if content != "" && !strings.HasSuffix(content, "\n\n") {
		b.WriteString("\n")
	}
	if !hasCodepatch {
		b.WriteString(".codepatch/\n")
	}
	if !hasConfigException {
		b.WriteString("!.codepatch.yml\n")
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Println("Added codepatch runtime artifacts to .gitignore:")
	fmt.Println(".codepatch/")
	return nil
}
