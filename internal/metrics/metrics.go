package metrics

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/300Ech/codepatch/internal/config"
)

type Record struct {
	Timestamp                string         `json:"timestamp"`
	SessionID                string         `json:"session_id"`
	Command                  string         `json:"command"`
	InputChars               int            `json:"input_chars,omitempty"`
	OutputChars              int            `json:"output_chars,omitempty"`
	InputEstimatedTokens     int            `json:"input_estimated_tokens,omitempty"`
	OutputEstimatedTokens    int            `json:"output_estimated_tokens,omitempty"`
	TotalEstimatedTokens     int            `json:"total_estimated_tokens,omitempty"`
	EstimatedTokens          int            `json:"estimated_tokens,omitempty"`
	Chars                    int            `json:"chars,omitempty"`
	FilesIncluded            int            `json:"files_included,omitempty"`
	FilesSkipped             int            `json:"files_skipped,omitempty"`
	LinesIncluded            int            `json:"lines_included,omitempty"`
	CharsIncluded            int            `json:"chars_included,omitempty"`
	BudgetTokens             int            `json:"budget_tokens,omitempty"`
	BudgetUsedPercent        float64        `json:"budget_used_percent,omitempty"`
	CompressionMode          string         `json:"compression_mode,omitempty"`
	MinimalModeEnabled       bool           `json:"minimal_mode_enabled,omitempty"`
	ImportsStripped          bool           `json:"imports_stripped,omitempty"`
	CollapsedRegions         int            `json:"collapsed_regions,omitempty"`
	RepoMapIncluded          bool           `json:"repo_map_included,omitempty"`
	AroundErrorEnabled       bool           `json:"around_error_enabled,omitempty"`
	SymbolModeEnabled        bool           `json:"symbol_mode_enabled,omitempty"`
	DepsModeEnabled          bool           `json:"deps_mode_enabled,omitempty"`
	ChangedModeEnabled       bool           `json:"changed_mode_enabled,omitempty"`
	CandidateFilesFound      int            `json:"candidate_files_found,omitempty"`
	RankedFilesCount         int            `json:"ranked_files_count,omitempty"`
	FilesInPrompt            int            `json:"files_in_prompt,omitempty"`
	SnippetsIncluded         int            `json:"snippets_included,omitempty"`
	KeywordMatches           int            `json:"keyword_matches,omitempty"`
	FlowStepsDetected        int            `json:"flow_steps_detected,omitempty"`
	VerificationCommandCount int            `json:"verification_command_count,omitempty"`
	FailedCommand            string         `json:"failed_command,omitempty"`
	RawLogChars              int            `json:"raw_log_chars,omitempty"`
	RawLogEstimatedTokens    int            `json:"raw_log_estimated_tokens,omitempty"`
	AIReportChars            int            `json:"ai_report_chars,omitempty"`
	AIReportEstimatedTokens  int            `json:"ai_report_estimated_tokens,omitempty"`
	ReductionPercent         float64        `json:"reduction_percent,omitempty"`
	ErrorCount               int            `json:"error_count,omitempty"`
	WarningCount             int            `json:"warning_count_if_available,omitempty"`
	SessionPath              string         `json:"session_path,omitempty"`
	PatchChars               int            `json:"patch_chars,omitempty"`
	PatchEstimatedTokens     int            `json:"patch_estimated_tokens,omitempty"`
	FilesChanged             int            `json:"files_changed,omitempty"`
	Insertions               int            `json:"insertions,omitempty"`
	Deletions                int            `json:"deletions,omitempty"`
	ValidationPassed         bool           `json:"validation_passed,omitempty"`
	AppliedSuccessfully      bool           `json:"applied_successfully,omitempty"`
	BranchCreated            bool           `json:"branch_created,omitempty"`
	PatchPath                string         `json:"patch_path,omitempty"`
	Success                  bool           `json:"success"`
	Result                   string         `json:"result,omitempty"`
	MetricsPath              string         `json:"-"`
	Details                  map[string]any `json:"details,omitempty"`
}

type Comparison struct {
	Timestamp       string  `json:"timestamp"`
	Task            string  `json:"task"`
	BaselineName    string  `json:"baseline_name"`
	BaselineInput   int     `json:"baseline_input"`
	BaselineOutput  int     `json:"baseline_output"`
	BaselineTotal   int     `json:"baseline_total"`
	CodepatchInput  int     `json:"codepatch_input"`
	CodepatchOutput int     `json:"codepatch_output"`
	CodepatchTotal  int     `json:"codepatch_total"`
	TokensSaved     int     `json:"tokens_saved"`
	SavingsPercent  float64 `json:"savings_percent"`
}

func EstimateTokens(chars int, ratio float64) int {
	if ratio <= 0 {
		ratio = 4
	}
	return int(math.Ceil(float64(chars) / ratio))
}

func ReductionPercent(inputChars, outputChars int) float64 {
	if inputChars <= 0 {
		return 0
	}
	return 100 * (1 - float64(outputChars)/float64(inputChars))
}

func NewRecord(command string, ratio float64) Record {
	now := time.Now().UTC()
	session := now.Format("20060102-150405") + fmt.Sprintf("-%09d", now.Nanosecond())
	return Record{
		Timestamp: now.Format(time.RFC3339),
		SessionID: session,
		Command:   command,
		Success:   true,
		Details:   map[string]any{},
	}
}

func Finalize(record *Record, ratio float64) {
	record.InputEstimatedTokens = EstimateTokens(record.InputChars, ratio)
	record.OutputEstimatedTokens = EstimateTokens(record.OutputChars, ratio)
	record.TotalEstimatedTokens = record.InputEstimatedTokens + record.OutputEstimatedTokens
	if record.EstimatedTokens == 0 {
		if record.OutputEstimatedTokens > 0 {
			record.EstimatedTokens = record.OutputEstimatedTokens
		} else {
			record.EstimatedTokens = record.TotalEstimatedTokens
		}
	}
	if record.Chars == 0 {
		if record.OutputChars > 0 {
			record.Chars = record.OutputChars
		} else {
			record.Chars = record.InputChars
		}
	}
	if record.BudgetTokens > 0 && record.EstimatedTokens > 0 {
		record.BudgetUsedPercent = float64(record.EstimatedTokens) * 100 / float64(record.BudgetTokens)
	}
}

func RecordAndMaybePrint(root string, cfg config.Config, record Record, suppressSummary bool) error {
	if !cfg.Metrics.Enabled {
		return nil
	}
	Finalize(&record, cfg.Metrics.TokenCharsRatio)
	path, err := Save(root, cfg, record)
	if err != nil {
		return err
	}
	record.MetricsPath = path
	if cfg.Metrics.PrintSummary && !suppressSummary {
		fmt.Print(FormatSummary(record))
	}
	return nil
}

func Save(root string, cfg config.Config, record Record) (string, error) {
	dir := filepath.Join(root, ".codepatch", "metrics")
	sessionDir := filepath.Join(dir, "sessions")
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return "", err
	}
	codepatchSessionDir := filepath.Join(root, ".codepatch", "sessions", record.SessionID)
	if err := os.MkdirAll(codepatchSessionDir, 0o755); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return "", err
	}
	latest := filepath.Join(dir, "latest.json")
	if err := os.WriteFile(latest, data, 0o644); err != nil {
		return "", err
	}
	sessionPath := filepath.Join(sessionDir, record.SessionID+".json")
	if err := os.WriteFile(sessionPath, data, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(codepatchSessionDir, "metadata.json"), data, 0o644); err != nil {
		return "", err
	}
	if cfg.Metrics.HistoryEnabled {
		line, err := json.Marshal(record)
		if err != nil {
			return "", err
		}
		f, err := os.OpenFile(filepath.Join(dir, "history.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return "", err
		}
		defer f.Close()
		if _, err := f.Write(append(line, '\n')); err != nil {
			return "", err
		}
	}
	return latest, nil
}

func FormatSummary(record Record) string {
	var b strings.Builder
	b.WriteString("\nMetrics:\n")
	switch record.Command {
	case "context":
		fmt.Fprintf(&b, "- files: %d included, %d skipped\n", record.FilesIncluded, record.FilesSkipped)
		fmt.Fprintf(&b, "- lines: %d\n", record.LinesIncluded)
		fmt.Fprintf(&b, "- estimated tokens: %s\n", formatInt(record.EstimatedTokens))
		if record.BudgetTokens > 0 {
			fmt.Fprintf(&b, "- budget: %s (%.0f%% used)\n", formatInt(record.BudgetTokens), record.BudgetUsedPercent)
		}
		if record.CompressionMode != "" {
			fmt.Fprintf(&b, "- compression: %s\n", record.CompressionMode)
		}
		fmt.Fprintf(&b, "- collapsed regions: %d\n", record.CollapsedRegions)
		fmt.Fprintf(&b, "- imports stripped: %s\n", yesNo(record.ImportsStripped))
	case "investigate":
		fmt.Fprintf(&b, "- candidates: %d\n", record.CandidateFilesFound)
		fmt.Fprintf(&b, "- files in prompt: %d\n", record.FilesInPrompt)
		fmt.Fprintf(&b, "- snippets: %d\n", record.SnippetsIncluded)
		fmt.Fprintf(&b, "- estimated tokens: %s\n", formatInt(record.EstimatedTokens))
		if record.BudgetTokens > 0 {
			fmt.Fprintf(&b, "- budget: %s\n", formatInt(record.BudgetTokens))
		}
	case "verify", "report":
		fmt.Fprintf(&b, "- raw log: %s chars / ~%s tokens\n", formatInt(record.RawLogChars), formatInt(record.RawLogEstimatedTokens))
		fmt.Fprintf(&b, "- ai report: %s chars / ~%s tokens\n", formatInt(record.AIReportChars), formatInt(record.AIReportEstimatedTokens))
		fmt.Fprintf(&b, "- reduction: %.1f%%\n", record.ReductionPercent)
		if record.SessionPath != "" {
			fmt.Fprintf(&b, "- saved to: %s\n", record.SessionPath)
		}
	case "apply":
		fmt.Fprintf(&b, "- patch size: %s chars / ~%s tokens\n", formatInt(record.PatchChars), formatInt(record.PatchEstimatedTokens))
		fmt.Fprintf(&b, "- files changed: %d\n", record.FilesChanged)
		fmt.Fprintf(&b, "- insertions: %d\n", record.Insertions)
		fmt.Fprintf(&b, "- deletions: %d\n", record.Deletions)
		fmt.Fprintf(&b, "- validation: %s\n", passed(record.ValidationPassed))
		fmt.Fprintf(&b, "- applied: %s\n", yesNo(record.AppliedSuccessfully))
	case "compress-prompt":
		fmt.Fprintf(&b, "- input: %s chars / ~%s tokens\n", formatInt(record.InputChars), formatInt(record.InputEstimatedTokens))
		fmt.Fprintf(&b, "- output: %s chars / ~%s tokens\n", formatInt(record.OutputChars), formatInt(record.OutputEstimatedTokens))
		fmt.Fprintf(&b, "- reduction: %.1f%%\n", record.ReductionPercent)
	default:
		fmt.Fprintf(&b, "- estimated tokens: %s\n", formatInt(record.EstimatedTokens))
		fmt.Fprintf(&b, "- chars: %s\n", formatInt(record.Chars))
	}
	b.WriteString("- saved: .codepatch/metrics/latest.json\n")
	return b.String()
}

func LoadLatest(root string) (Record, error) {
	data, err := os.ReadFile(filepath.Join(root, ".codepatch", "metrics", "latest.json"))
	if err != nil {
		return Record{}, err
	}
	var record Record
	return record, json.Unmarshal(data, &record)
}

func LoadHistory(root string, limit int) ([]Record, error) {
	path := filepath.Join(root, ".codepatch", "metrics", "history.jsonl")
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var records []Record
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var record Record
		if json.Unmarshal(scanner.Bytes(), &record) == nil {
			records = append(records, record)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if limit > 0 && len(records) > limit {
		records = records[len(records)-limit:]
	}
	return records, nil
}

func SaveComparison(root string, c Comparison) error {
	dir := filepath.Join(root, ".codepatch", "metrics")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	line, err := json.Marshal(c)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "comparisons.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}

func NewComparison(task, baseline string, baselineInput, baselineOutput, codepatchInput, codepatchOutput int) Comparison {
	bTotal := baselineInput + baselineOutput
	cTotal := codepatchInput + codepatchOutput
	saved := bTotal - cTotal
	percent := 0.0
	if bTotal > 0 {
		percent = float64(saved) * 100 / float64(bTotal)
	}
	return Comparison{
		Timestamp:       time.Now().UTC().Format(time.RFC3339),
		Task:            task,
		BaselineName:    baseline,
		BaselineInput:   baselineInput,
		BaselineOutput:  baselineOutput,
		BaselineTotal:   bTotal,
		CodepatchInput:  codepatchInput,
		CodepatchOutput: codepatchOutput,
		CodepatchTotal:  cTotal,
		TokensSaved:     saved,
		SavingsPercent:  percent,
	}
}

func Reset(root string) error {
	return os.RemoveAll(filepath.Join(root, ".codepatch", "metrics"))
}

func CountLines(text string) int {
	if text == "" {
		return 0
	}
	return strings.Count(text, "\n") + 1
}

func CountNonEmptyLines(text string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

func CountChangedFiles(nameOnly string) int {
	return CountNonEmptyLines(nameOnly)
}

func CountInsertionsDeletions(diff string) (int, int) {
	insertions, deletions := 0, 0
	for _, line := range strings.Split(diff, "\n") {
		if strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---") {
			continue
		}
		if strings.HasPrefix(line, "+") {
			insertions++
		}
		if strings.HasPrefix(line, "-") {
			deletions++
		}
	}
	return insertions, deletions
}

func CountErrorsWarnings(text string) (int, int) {
	errs, warns := 0, 0
	for _, line := range strings.Split(strings.ToLower(text), "\n") {
		if strings.Contains(line, "error") || strings.Contains(line, "failed") || strings.Contains(line, "exception") {
			errs++
		}
		if strings.Contains(line, "warning") || strings.Contains(line, "warn") {
			warns++
		}
	}
	return errs, warns
}

func ListSessionFiles(root string) ([]string, error) {
	dir := filepath.Join(root, ".codepatch", "metrics", "sessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}

func formatInt(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	pre := len(s) % 3
	if pre == 0 {
		pre = 3
	}
	out = append(out, s[:pre]...)
	for i := pre; i < len(s); i += 3 {
		out = append(out, ',')
		out = append(out, s[i:i+3]...)
	}
	return string(out)
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

func passed(v bool) string {
	if v {
		return "passed"
	}
	return "failed"
}
