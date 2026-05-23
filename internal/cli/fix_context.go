package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/300Ech/codepatch/internal/config"
	contextpkg "github.com/300Ech/codepatch/internal/context"
	gitpkg "github.com/300Ech/codepatch/internal/git"
	"github.com/300Ech/codepatch/internal/metrics"
	"github.com/300Ech/codepatch/internal/patch"
	"github.com/300Ech/codepatch/internal/report"
	"github.com/300Ech/codepatch/internal/smartcontext"
	"github.com/spf13/cobra"
)

func newFixContextCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "fix-context",
		Short: "Generate compact context for fixing the latest failed patch verification",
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
			sessionDir, err := report.LatestSession(root)
			if err != nil {
				return err
			}
			return renderFixContext(root, sessionDir, cfg)
		},
	}
}

func renderFixContext(root, sessionDir string, cfg config.Config) error {
	summary, err := os.ReadFile(filepath.Join(sessionDir, "verify.summary.txt"))
	if err != nil {
		return err
	}
	diff, err := os.ReadFile(filepath.Join(sessionDir, "applied.diff"))
	if err != nil {
		return err
	}
	changedFiles, _ := os.ReadFile(filepath.Join(sessionDir, "files-changed.txt"))

	affected := affectedFiles(string(summary), string(changedFiles))
	locations := smartErrorLocations(string(summary))
	var files []contextpkg.File
	if len(locations) > 0 {
		files, err = smartcontext.ErrorWindows(root, locations, cfg.MaxLinesAroundError)
	} else {
		files, err = contextpkg.Collect(root, affected, cfg)
		files = smartcontext.MinimalFiles(files, cfg.MinimalContext.StripImports, cfg.MinimalContext.CollapseUnchangedCode)
	}
	if err != nil {
		return err
	}

	fmt.Println("Goal:")
	fmt.Println("Fix verification errors from the current patch.")
	fmt.Println()
	fmt.Println("Constraints:")
	fmt.Println("Return ONLY a valid unified git diff.")
	fmt.Println("No markdown.")
	fmt.Println("No explanations.")
	fmt.Println("Use diff --git a/path b/path format.")
	fmt.Println("Never auto-apply fixes.")
	fmt.Println("Preserve existing behavior and style.")
	fmt.Println()
	fmt.Println("Errors:")
	fmt.Print(string(summary))
	if !strings.HasSuffix(string(summary), "\n") {
		fmt.Println()
	}
	fmt.Println()
	fmt.Println("Current applied diff:")
	fmt.Print(string(diff))
	if !strings.HasSuffix(string(diff), "\n") {
		fmt.Println()
	}
	fmt.Println()
	fmt.Println("Relevant context:")
	for _, file := range files {
		fmt.Printf("FILE: %s\n", file.Path)
		fmt.Println("----- BEGIN FILE -----")
		fmt.Print(file.Content)
		if !strings.HasSuffix(file.Content, "\n") {
			fmt.Println()
		}
		fmt.Println("----- END FILE -----")
	}
	fmt.Println()
	fmt.Println("Expected:")
	fmt.Println("Return a minimal fix patch. Return an empty diff if unsafe.")
	outputChars := len(summary) + len(diff)
	lines := metrics.CountLines(string(summary)) + metrics.CountLines(string(diff))
	for _, file := range files {
		outputChars += len(file.Content) + len(file.Path) + 64
		lines += metrics.CountLines(file.Content)
	}
	record := metrics.NewRecord("fix-context", cfg.Metrics.TokenCharsRatio)
	record.OutputChars = outputChars
	record.FilesIncluded = len(files)
	record.LinesIncluded = lines
	record.EstimatedTokens = metrics.EstimateTokens(outputChars, cfg.Metrics.TokenCharsRatio)
	record.SessionPath = sessionDir
	_ = metrics.RecordAndMaybePrint(root, cfg, record, noMetricsSummary)
	return nil
}

func smartErrorLocations(summary string) []smartcontext.ErrorLocation {
	return smartcontext.ExtractErrorLocations(summary)
}

func affectedFiles(summary string, changedFiles string) []string {
	seen := map[string]bool{}
	for _, line := range strings.Split(changedFiles, "\n") {
		addAffected(seen, strings.TrimSpace(line))
	}
	locationPattern := regexp.MustCompile(`([A-Za-z0-9_./-]+\.(?:kt|java|xml|gradle|kts)):\d+`)
	for _, match := range locationPattern.FindAllStringSubmatch(summary, -1) {
		if len(match) >= 2 {
			addAffected(seen, match[1])
		}
	}
	files := make([]string, 0, len(seen))
	for file := range seen {
		files = append(files, file)
	}
	sort.Strings(files)
	return files
}

func addAffected(seen map[string]bool, path string) {
	if path == "" {
		return
	}
	if err := patch.ValidateRelativeRepoPath(path); err != nil {
		return
	}
	seen[path] = true
}
