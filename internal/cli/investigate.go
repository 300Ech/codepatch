package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/300Ech/codepatch/internal/config"
	"github.com/300Ech/codepatch/internal/investigation"
	"github.com/300Ech/codepatch/internal/metrics"
	"github.com/spf13/cobra"
)

func newInvestigateCommand() *cobra.Command {
	var module string
	var feature string
	var budget int
	var maxFiles int
	var maxSnippetsPerFile int
	var includeTests bool
	var noTests bool
	var keywords string
	var output string
	var writeConfirmedTemplate bool

	cmd := &cobra.Command{
		Use:   "investigate <bug description>",
		Short: "Build compact investigation context for a feature-level bug",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := resolveRepoRoot()
			if err != nil {
				return err
			}
			cfg, err := config.Load(root)
			if err != nil {
				return err
			}
			tests := cfg.Investigation.IncludeTests
			if includeTests {
				tests = true
			}
			if noTests {
				tests = false
			}
			result, err := investigation.Build(investigation.Options{
				Root:                   root,
				Bug:                    strings.Join(args, " "),
				Module:                 module,
				Feature:                feature,
				Budget:                 budget,
				MaxFiles:               maxFiles,
				MaxSnippetsPerFile:     maxSnippetsPerFile,
				IncludeTests:           tests,
				Keywords:               splitCSV(keywords),
				OutputPath:             output,
				WriteConfirmedTemplate: writeConfirmedTemplate,
				Config:                 cfg,
			})
			if err != nil {
				return err
			}
			fmt.Println("Investigation saved:")
			fmt.Println(relDisplayPath(root, result.InvestigationArtifact))
			fmt.Println()
			fmt.Println("Likely cause:")
			fmt.Println("- See investigation artifact.")
			fmt.Println()
			fmt.Println("Confirmed files:")
			fmt.Println(relDisplayPath(root, result.ConfirmedFilesArtifact))
			fmt.Println()
			fmt.Println("Next:")
			fmt.Println("Generate patch.")
			promptData, _ := os.ReadFile(result.PromptPath)
			snippetsData, _ := os.ReadFile(filepath.Join(result.SessionDir, "snippets.txt"))
			flowData, _ := os.ReadFile(filepath.Join(result.SessionDir, "flow-map.txt"))
			record := metrics.NewRecord("investigate", cfg.Metrics.TokenCharsRatio)
			record.OutputChars = len(promptData)
			record.CandidateFilesFound = len(result.Candidates)
			record.RankedFilesCount = len(result.Candidates)
			record.FilesInPrompt = minInt(len(result.Candidates), effectiveMaxFiles(maxFiles, cfg))
			record.SnippetsIncluded = strings.Count(string(snippetsData), "FILE: ")
			record.LinesIncluded = metrics.CountLines(string(promptData))
			record.BudgetTokens = budget
			if record.BudgetTokens <= 0 {
				record.BudgetTokens = cfg.ContextBudgetTokens
			}
			record.FlowStepsDetected = strings.Count(string(flowData), "Candidate files:")
			record.KeywordMatches = strings.Count(strings.ToLower(string(promptData)), "file contains")
			record.SessionPath = result.SessionDir
			_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
			return nil
		},
	}

	cmd.Flags().StringVar(&module, "module", "", "Optional module or folder name")
	cmd.Flags().StringVar(&feature, "feature", "", "Optional feature keyword")
	cmd.Flags().IntVar(&budget, "budget", 0, "Approximate token budget")
	cmd.Flags().IntVar(&maxFiles, "max-files", 0, "Max candidate files to include in the prompt")
	cmd.Flags().IntVar(&maxSnippetsPerFile, "max-snippets-per-file", 0, "Max snippets per file")
	cmd.Flags().BoolVar(&includeTests, "include-tests", false, "Include related tests")
	cmd.Flags().BoolVar(&noTests, "no-tests", false, "Exclude tests")
	cmd.Flags().StringVar(&keywords, "keywords", "", "Additional comma-separated search terms")
	cmd.Flags().StringVar(&output, "output", "", "Write investigation prompt to a custom path")
	cmd.Flags().BoolVar(&writeConfirmedTemplate, "write-confirmed-template", false, "Populate confirmed-files.txt with top candidates")
	return cmd
}

func effectiveMaxFiles(flag int, cfg config.Config) int {
	if flag > 0 {
		return flag
	}
	return cfg.Investigation.MaxFilesInPrompt
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func splitCSV(input string) []string {
	var out []string
	for _, item := range strings.Split(input, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func relDisplayPath(root string, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}
