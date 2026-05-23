package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/300Ech/codepatch/internal/compress"
	"github.com/300Ech/codepatch/internal/config"
	contextpkg "github.com/300Ech/codepatch/internal/context"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/300Ech/codepatch/internal/smartcontext"
	"github.com/spf13/cobra"
)

func newContextCommand() *cobra.Command {
	var files []string
	var minimal bool
	var symbol string
	var aroundError string
	var changed bool
	var deps []string
	var budget int
	var stripImports bool
	var compression string
	var fromInvestigation string

	cmd := &cobra.Command{
		Use:   "context",
		Short: "Generate copy-friendly repository context for an AI",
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
			if budget <= 0 {
				budget = cfg.ContextBudgetTokens
			}
			if compression == "" {
				compression = cfg.Compression.Mode
			}
			if stripImports {
				cfg.MinimalContext.StripImports = true
			}
			return runContext(root, cfg, git, contextRequest{
				files:             files,
				minimal:           minimal,
				symbol:            symbol,
				aroundError:       aroundError,
				changed:           changed,
				deps:              deps,
				budget:            budget,
				compression:       compression,
				fromInvestigation: fromInvestigation,
			})
		},
	}

	cmd.Flags().StringSliceVar(&files, "files", nil, "Files to include in context")
	cmd.Flags().BoolVar(&minimal, "minimal", false, "Generate compressed context with imports and unrelated code omitted")
	cmd.Flags().StringVar(&symbol, "symbol", "", "Include context for a single Kotlin/Java symbol")
	cmd.Flags().StringVar(&aroundError, "around-error", "", "Include code windows around file:line errors from a summary file")
	cmd.Flags().BoolVar(&changed, "changed", false, "Include changed files from the current git diff")
	cmd.Flags().StringSliceVar(&deps, "deps", nil, "Include local dependencies for the given file")
	cmd.Flags().IntVar(&budget, "budget", 0, "Approximate token budget for generated context")
	cmd.Flags().BoolVar(&stripImports, "strip-imports", false, "Omit imports unless they are likely relevant")
	cmd.Flags().StringVar(&compression, "compression", "", "Prompt compression mode: light, medium, aggressive")
	cmd.Flags().StringVar(&fromInvestigation, "from-investigation", "", "Read confirmed file paths from an investigation confirmed-files.txt")
	return cmd
}

type contextRequest struct {
	files             []string
	minimal           bool
	symbol            string
	aroundError       string
	changed           bool
	deps              []string
	budget            int
	compression       string
	fromInvestigation string
}

func runContext(root string, cfg config.Config, git gitpkg.Runner, req contextRequest) error {
	var sections []string
	sections = append(sections, compactHeader(compress.Mode(req.compression)))

	switch {
	case req.fromInvestigation != "":
		paths, err := readConfirmedFiles(req.fromInvestigation)
		if err != nil {
			return err
		}
		collected, err := contextpkg.Collect(root, paths, cfg)
		if err != nil {
			return err
		}
		return contextpkg.Render(os.Stdout, root, collected)
	case req.symbol != "":
		symbols, err := smartcontext.FindSymbol(root, cfg, req.symbol)
		if err != nil {
			return err
		}
		sections = append(sections, "Relevant context:\n"+smartcontext.RenderSymbols(symbols))
	case req.aroundError != "":
		data, err := os.ReadFile(req.aroundError)
		if err != nil {
			return err
		}
		locations := smartcontext.ExtractErrorLocations(string(data))
		files, err := smartcontext.ErrorWindows(root, locations, cfg.MaxLinesAroundError)
		if err != nil {
			return err
		}
		sections = append(sections, "Errors:\n"+string(data))
		sections = append(sections, renderFilesSection(files, req.minimal || cfg.MinimalContext.StripImports, false))
	case req.changed:
		names, err := git.DiffNameOnly(root)
		if err != nil {
			return err
		}
		paths := nonEmptyLines(names)
		files, err := contextpkg.Collect(root, paths, cfg)
		if err != nil {
			return err
		}
		sections = append(sections, renderFilesSection(files, req.minimal || cfg.MinimalContext.StripImports, req.minimal))
	case len(req.deps) > 0:
		files, err := smartcontext.Dependencies(root, cfg, req.deps, 8)
		if err != nil {
			return err
		}
		sections = append(sections, renderFilesSection(files, req.minimal || cfg.MinimalContext.StripImports, req.minimal))
	default:
		if req.minimal && len(req.files) == 0 {
			names, err := git.DiffNameOnly(root)
			if err != nil {
				return err
			}
			req.files = nonEmptyLines(names)
		}
		collected, err := contextpkg.Collect(root, req.files, cfg)
		if err != nil {
			return err
		}
		if req.minimal {
			sections = append(sections, renderFilesSection(collected, cfg.MinimalContext.StripImports, cfg.MinimalContext.CollapseUnchangedCode))
		} else {
			return contextpkg.Render(os.Stdout, root, collected)
		}
	}

	if cfg.MinimalContext.IncludeRepoMap && cfg.RepoMap.Enabled && req.minimal {
		repoMap, err := smartcontext.RepoMap(root, cfg)
		if err == nil && strings.TrimSpace(repoMap) != "" {
			sections = append(sections, "Repo map:\n"+repoMap)
		}
	}

	fmt.Print(smartcontext.ApplyBudget(sections, req.budget))
	return nil
}

func readConfirmedFiles(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		files = append(files, line)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no confirmed files found in %s", path)
	}
	return files, nil
}

func compactHeader(mode compress.Mode) string {
	base := `Goal:
Provide source context for a safe patch.

Constraints:
Return ONLY a valid unified git diff.
No markdown.
No explanations.
Use diff --git a/path b/path format.
Do not modify files outside this context.
Preserve existing style.

Expected:
Return an empty diff if the change is unsafe or lacks enough context.`
	return compress.Prompt(base, mode)
}

func renderFilesSection(files []contextpkg.File, stripImports bool, collapse bool) string {
	files = smartcontext.MinimalFiles(files, stripImports, collapse)
	var b strings.Builder
	b.WriteString("Relevant context:\n")
	for _, file := range files {
		fmt.Fprintf(&b, "FILE: %s\n----- BEGIN FILE -----\n%s", file.Path, file.Content)
		if !strings.HasSuffix(file.Content, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("----- END FILE -----\n")
	}
	return b.String()
}

func nonEmptyLines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
