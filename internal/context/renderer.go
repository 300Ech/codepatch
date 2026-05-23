package context

import (
	"fmt"
	"io"
)

const Instructions = "You are editing an existing source code repository.\n\nReturn ONLY a valid unified git diff.\nDo not use markdown.\nDo not explain the changes.\nDo not wrap the diff in code fences.\nUse `diff --git a/path b/path` format.\nOnly modify files included in the context.\nDo not invent files or paths unless explicitly requested.\nPreserve the existing code style.\nInclude enough context in each hunk.\nIf the change cannot be done safely with the provided files, return an empty diff.\n"

func Render(w io.Writer, root string, files []File) error {
	if _, err := fmt.Fprintf(w, "Repository root: %s\n\nSelected files:\n", root); err != nil {
		return err
	}
	for _, file := range files {
		if _, err := fmt.Fprintf(w, "- %s\n", file.Path); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "\nInstructions:\n%s\n", Instructions); err != nil {
		return err
	}
	for _, file := range files {
		if _, err := fmt.Fprintf(w, "FILE: %s\n----- BEGIN FILE -----\n%s", file.Path, file.Content); err != nil {
			return err
		}
		if len(file.Content) == 0 || file.Content[len(file.Content)-1] != '\n' {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(w, "----- END FILE -----"); err != nil {
			return err
		}
	}
	return nil
}
