package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/300Ech/codepatch/internal/compress"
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
			fmt.Println(compress.Prompt(string(data), compress.Mode(mode)))
			return nil
		},
	}
	cmd.Flags().StringVar(&mode, "compression", string(compress.Medium), "Compression mode: light, medium, aggressive")
	return cmd
}
