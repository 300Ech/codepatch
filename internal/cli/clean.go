package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var runtimeArtifactDirs = []string{
	"ai-generated",
	"patches",
	"metrics",
	"sessions",
	"investigations",
}

func newCleanCommand() *cobra.Command {
	var yes bool

	cmd := &cobra.Command{
		Use:   "clean",
		Short: "Delete codepatch runtime artifacts",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := resolveRepoRoot()
			if err != nil {
				return err
			}
			if !yes {
				ok, err := confirmClean()
				if err != nil {
					return err
				}
				if !ok {
					fmt.Println("Clean cancelled.")
					return nil
				}
			}
			for _, dir := range runtimeArtifactDirs {
				if err := os.RemoveAll(filepath.Join(root, ".codepatch", dir)); err != nil {
					return err
				}
			}
			fmt.Println("Deleted codepatch runtime artifacts.")
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Delete runtime artifacts without confirmation")
	return cmd
}

func confirmClean() (bool, error) {
	fmt.Print("Delete codepatch runtime artifacts? [y/N] ")
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", nil
}
