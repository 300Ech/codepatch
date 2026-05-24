package investigation

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/300Ech/codepatch/internal/artifacts"
	"github.com/300Ech/codepatch/internal/config"
	"github.com/300Ech/codepatch/internal/smartcontext"
)

type Options struct {
	Root                   string
	Bug                    string
	Module                 string
	Feature                string
	Budget                 int
	MaxFiles               int
	MaxSnippetsPerFile     int
	IncludeTests           bool
	Keywords               []string
	OutputPath             string
	WriteConfirmedTemplate bool
	Config                 config.Config
	Now                    time.Time
}

type Candidate struct {
	Path    string
	Score   int
	Reasons []string
}

type Snippet struct {
	Path   string
	Start  int
	End    int
	Reason string
	Text   string
}

type Result struct {
	SessionDir             string
	PromptPath             string
	InvestigationArtifact  string
	ConfirmedFilesArtifact string
	Candidates             []Candidate
}

var (
	wordPattern      = regexp.MustCompile(`[A-Za-z][A-Za-z0-9_]+`)
	symbolPattern    = regexp.MustCompile(`\b(class|interface|object|data class|enum class|fun)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	importPattern    = regexp.MustCompile(`(?m)^\s*import\s+(.+)$`)
	referencePattern = regexp.MustCompile(`\b[A-Z][A-Za-z0-9_]+\b`)
)

var stopWords = map[string]bool{
	"the": true, "and": true, "does": true, "not": true, "with": true, "when": true, "from": true,
	"this": true, "that": true, "into": true, "para": true, "como": true, "una": true, "uno": true,
}

var platformTerms = []string{
	"Ringtone", "RingtoneManager", "AudioManager", "AudioAttributes", "AudioFocus", "Notification",
	"NotificationChannel", "ForegroundService", "Service", "BroadcastReceiver", "FirebaseMessagingService",
	"FCM", "Push", "fullScreenIntent", "POST_NOTIFICATIONS", "VIBRATE", "WAKE_LOCK", "Telecom",
	"ConnectionService",
}

var quickCallHints = []string{
	"quickcall", "quick call", "huddle", "meeting", "answer", "decline", "timeout",
	"foreground service", "full screen intent",
}

func Build(opts Options) (Result, error) {
	if strings.TrimSpace(opts.Bug) == "" {
		return Result{}, fmt.Errorf("bug description is required")
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now()
	}
	if opts.Budget <= 0 {
		opts.Budget = opts.Config.ContextBudgetTokens
	}
	if opts.MaxFiles <= 0 {
		opts.MaxFiles = opts.Config.Investigation.MaxFilesInPrompt
	}
	if opts.MaxSnippetsPerFile <= 0 {
		opts.MaxSnippetsPerFile = opts.Config.Investigation.MaxSnippetsPerFile
	}

	repoMap, _ := loadOrBuildRepoMap(opts.Root, opts.Config)
	keywords := ExpandKeywords(opts.Bug, opts.Module, opts.Feature, opts.Keywords, opts.Config.Investigation.KeywordGroups)
	files, err := sourceFiles(opts.Root, opts.Config, opts.IncludeTests)
	if err != nil {
		return Result{}, err
	}
	recent := map[string]bool{}
	if opts.Config.Investigation.IncludeRecentGitFiles {
		recent = recentFiles(opts.Root)
	}
	candidates := rankFiles(opts.Root, files, keywords, opts.Module, opts.Feature, recent, repoMap)
	if len(candidates) > opts.Config.Investigation.MaxCandidateFiles {
		candidates = candidates[:opts.Config.Investigation.MaxCandidateFiles]
	}

	promptCandidates := candidates
	if len(promptCandidates) > opts.MaxFiles {
		promptCandidates = promptCandidates[:opts.MaxFiles]
	}
	snippets := extractSnippets(opts.Root, promptCandidates, keywords, opts.Config.Investigation.SnippetContextLines, opts.MaxSnippetsPerFile)
	flow := flowMap(promptCandidates)

	sessionDir := filepath.Join(opts.Root, ".codepatch", "investigations", opts.Now.Format("20060102-150405"))
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return Result{}, err
	}

	candidateText := renderCandidateFiles(candidates)
	rankedText := renderRankedFiles(candidates)
	flowText := renderFlowMap(flow)
	snippetText := renderSnippets(snippets)
	confirmedText := renderConfirmedTemplate(promptCandidates, opts.WriteConfirmedTemplate)
	prompt := renderPrompt(opts, flowText, rankedText, snippetText, repoMap)
	prompt = smartcontext.ApplyBudget([]string{prompt}, opts.Budget)

	filesToWrite := map[string]string{
		"investigation-prompt.txt": prompt,
		"candidate-files.txt":      candidateText,
		"ranked-files.txt":         rankedText,
		"flow-map.txt":             flowText,
		"snippets.txt":             snippetText,
		"confirmed-files.txt":      confirmedText,
	}
	for name, text := range filesToWrite {
		if err := os.WriteFile(filepath.Join(sessionDir, name), []byte(text), 0o644); err != nil {
			return Result{}, err
		}
	}
	investigationArtifact, confirmedArtifact, err := writeLatestAIArtifacts(opts.Root, opts.Now, prompt, confirmedText)
	if err != nil {
		return Result{}, err
	}
	if opts.OutputPath != "" {
		if err := os.MkdirAll(filepath.Dir(opts.OutputPath), 0o755); err != nil {
			return Result{}, err
		}
		if err := os.WriteFile(opts.OutputPath, []byte(prompt), 0o644); err != nil {
			return Result{}, err
		}
	}

	return Result{
		SessionDir:             sessionDir,
		PromptPath:             filepath.Join(sessionDir, "investigation-prompt.txt"),
		InvestigationArtifact:  investigationArtifact,
		ConfirmedFilesArtifact: confirmedArtifact,
		Candidates:             candidates,
	}, nil
}

func writeLatestAIArtifacts(root string, now time.Time, investigationText string, confirmedText string) (string, string, error) {
	dir := artifacts.AIGeneratedDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	stamp := now.Format("20060102-150405")
	investigationPath := filepath.Join(dir, stamp+"-investigation.txt")
	confirmedPath := filepath.Join(dir, stamp+"-confirmed-files.txt")
	if err := os.WriteFile(investigationPath, []byte(investigationText), 0o644); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(confirmedPath, []byte(confirmedText), 0o644); err != nil {
		return "", "", err
	}
	return investigationPath, confirmedPath, nil
}

func ExpandKeywords(bug, module, feature string, extra []string, groups map[string][]string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(term string) {
		term = strings.TrimSpace(term)
		if term == "" {
			return
		}
		key := strings.ToLower(term)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, term)
	}
	for _, raw := range []string{bug, module, feature} {
		for _, term := range wordPattern.FindAllString(raw, -1) {
			if len(term) < 3 || stopWords[strings.ToLower(term)] {
				continue
			}
			add(term)
		}
	}
	for _, term := range extra {
		add(term)
	}
	callLike := containsAny(strings.ToLower(bug+" "+feature), []string{"call", "ring", "incoming", "notification", "push", "quickcall", "audio"})
	if callLike {
		for _, term := range []string{"ringtone", "sound", "audio", "notification", "push"} {
			add(term)
		}
		for _, term := range platformTerms {
			add(term)
		}
	}
	if strings.Contains(strings.ToLower(feature), "quick") || strings.Contains(strings.ToLower(feature), "call") {
		for _, term := range quickCallHints {
			add(term)
		}
	}
	for name, terms := range groups {
		if callLike || containsAny(strings.ToLower(name), strings.Fields(strings.ToLower(bug+" "+feature+" "+module))) {
			for _, term := range terms {
				add(term)
			}
		}
	}
	return out
}

func rankFiles(root string, files []string, keywords []string, module, feature string, recent map[string]bool, repoMap string) []Candidate {
	var candidates []Candidate
	lowerModule := strings.ToLower(module)
	lowerFeature := strings.ToLower(feature)
	for _, path := range files {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			continue
		}
		content := string(data)
		lowerPath := strings.ToLower(path)
		lowerContent := strings.ToLower(content)
		score := 0
		var reasons []string

		if lowerModule != "" && strings.Contains(lowerPath, lowerModule) {
			score += 10
			reasons = append(reasons, "path contains module")
		}
		if lowerFeature != "" && strings.Contains(lowerPath, lowerFeature) {
			score += 10
			reasons = append(reasons, "path contains feature")
		}
		for _, keyword := range keywords {
			lowerKeyword := strings.ToLower(keyword)
			if strings.Contains(strings.ToLower(filepath.Base(path)), lowerKeyword) {
				score += 8
				reasons = append(reasons, "filename contains "+keyword)
			}
			if strings.Contains(lowerContent, lowerKeyword) {
				score += 3
				reasons = append(reasons, "file contains "+keyword)
			}
		}
		for _, imp := range importPattern.FindAllStringSubmatch(content, -1) {
			if len(imp) > 1 && containsAny(imp[1], platformTerms) {
				score += 5
				reasons = append(reasons, "imports relevant Android API")
				break
			}
		}
		if isEntryPoint(path, content) {
			score += 6
			reasons = append(reasons, "likely entry point")
		}
		if isCoordinator(path) {
			score += 4
			reasons = append(reasons, "manager/coordinator/service class")
		}
		if strings.Contains(repoMap, path) && containsAny(strings.ToLower(repoMap), keywords) {
			score += 4
			reasons = append(reasons, "appears in repo map near matching symbols")
		}
		if recent[path] {
			score += 3
			reasons = append(reasons, "changed recently in git")
		}
		if isTest(path) {
			score += 2
			reasons = append(reasons, "related test file")
		}
		if score > 0 {
			candidates = append(candidates, Candidate{Path: path, Score: score, Reasons: dedupe(reasons)})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Score == candidates[j].Score {
			return candidates[i].Path < candidates[j].Path
		}
		return candidates[i].Score > candidates[j].Score
	})
	return addReferenceScores(root, candidates)
}

func addReferenceScores(root string, candidates []Candidate) []Candidate {
	if len(candidates) == 0 {
		return candidates
	}
	topNames := map[string]bool{}
	for _, candidate := range candidates {
		base := strings.TrimSuffix(filepath.Base(candidate.Path), filepath.Ext(candidate.Path))
		topNames[base] = true
	}
	for i := range candidates {
		data, err := os.ReadFile(filepath.Join(root, candidates[i].Path))
		if err != nil {
			continue
		}
		for name := range topNames {
			if strings.Contains(string(data), name) && !strings.Contains(candidates[i].Path, name) {
				candidates[i].Score += 4
				candidates[i].Reasons = append(candidates[i].Reasons, "references another candidate")
				break
			}
		}
		candidates[i].Reasons = dedupe(candidates[i].Reasons)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Score == candidates[j].Score {
			return candidates[i].Path < candidates[j].Path
		}
		return candidates[i].Score > candidates[j].Score
	})
	return candidates
}

func extractSnippets(root string, candidates []Candidate, keywords []string, contextLines, maxPerFile int) []Snippet {
	if contextLines <= 0 {
		contextLines = 40
	}
	if maxPerFile <= 0 {
		maxPerFile = 3
	}
	var snippets []Snippet
	for _, candidate := range candidates {
		data, err := os.ReadFile(filepath.Join(root, candidate.Path))
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		var matches []int
		reasons := map[int]string{}
		for i, line := range lines {
			lowerLine := strings.ToLower(line)
			for _, keyword := range keywords {
				if strings.Contains(lowerLine, strings.ToLower(keyword)) {
					matches = append(matches, i+1)
					reasons[i+1] = "matched keyword/API: " + keyword
					break
				}
			}
			if symbolPattern.MatchString(line) && len(matches) < maxPerFile {
				matches = append(matches, i+1)
				reasons[i+1] = "class or method declaration"
			}
		}
		matches = uniqueInts(matches)
		for _, line := range matches {
			if countSnippetsFor(snippets, candidate.Path) >= maxPerFile {
				break
			}
			half := contextLines / 2
			start := line - half
			if start < 1 {
				start = 1
			}
			end := line + half
			if end > len(lines) {
				end = len(lines)
			}
			if overlaps(snippets, candidate.Path, start, end) {
				continue
			}
			snippets = append(snippets, Snippet{
				Path:   candidate.Path,
				Start:  start,
				End:    end,
				Reason: reasons[line],
				Text:   strings.Join(lines[start-1:end], "\n"),
			})
		}
	}
	return snippets
}

func flowMap(candidates []Candidate) map[string][]string {
	steps := map[string][]string{
		"1. Push received":                     {},
		"2. Incoming call payload parsed":      {},
		"3. Foreground service started":        {},
		"4. Notification/full-screen UI shown": {},
		"5. Ringtone started":                  {},
		"6. Call answered/declined/timeout":    {},
		"7. Ringtone stopped":                  {},
		"8. State coordinated":                 {},
	}
	for _, candidate := range candidates {
		lower := strings.ToLower(candidate.Path)
		switch {
		case containsAny(lower, []string{"push", "fcm", "messaging", "receiver"}):
			steps["1. Push received"] = append(steps["1. Push received"], candidate.Path)
		case containsAny(lower, []string{"payload", "mapper", "parser"}):
			steps["2. Incoming call payload parsed"] = append(steps["2. Incoming call payload parsed"], candidate.Path)
		case containsAny(lower, []string{"service", "foreground"}):
			steps["3. Foreground service started"] = append(steps["3. Foreground service started"], candidate.Path)
		case containsAny(lower, []string{"notification", "fullscreen", "full_screen", "intent"}):
			steps["4. Notification/full-screen UI shown"] = append(steps["4. Notification/full-screen UI shown"], candidate.Path)
		case containsAny(lower, []string{"ring", "audio", "sound"}):
			steps["5. Ringtone started"] = append(steps["5. Ringtone started"], candidate.Path)
			steps["7. Ringtone stopped"] = append(steps["7. Ringtone stopped"], candidate.Path)
		case containsAny(lower, []string{"answer", "decline", "timeout"}):
			steps["6. Call answered/declined/timeout"] = append(steps["6. Call answered/declined/timeout"], candidate.Path)
		case containsAny(lower, []string{"manager", "coordinator", "viewmodel", "repository"}):
			steps["8. State coordinated"] = append(steps["8. State coordinated"], candidate.Path)
		}
	}
	return steps
}

func renderPrompt(opts Options, flow, ranked, snippets, repoMap string) string {
	var b strings.Builder
	b.WriteString("Goal:\nInvestigate this bug before proposing code changes.\n\n")
	b.WriteString("Bug:\n")
	b.WriteString(opts.Bug)
	b.WriteString("\n\n")
	if opts.Module != "" {
		b.WriteString("Module:\n")
		b.WriteString(opts.Module)
		b.WriteString("\n\n")
	}
	if opts.Feature != "" {
		b.WriteString("Feature:\n")
		b.WriteString(opts.Feature)
		b.WriteString("\n\n")
	}
	b.WriteString("Important:\n")
	b.WriteString("- Analyze likely cause first.\n")
	b.WriteString("- Do not return a patch yet unless confidence is high.\n")
	b.WriteString("- Identify the most suspicious files and flow gaps.\n")
	b.WriteString("- Ask for missing context if needed.\n")
	b.WriteString("- Prefer small, surgical fixes.\n")
	b.WriteString("- If suggesting files for patching, output them under \"Confirmed files\".\n\n")
	b.WriteString("Candidate flow:\n")
	b.WriteString(flow)
	b.WriteString("\nRanked files:\n")
	b.WriteString(ranked)
	if opts.Config.Investigation.IncludeRepoMap && strings.TrimSpace(repoMap) != "" {
		b.WriteString("\nRepo map excerpt:\n")
		b.WriteString(limitLines(repoMap, 120))
	}
	b.WriteString("\nRelevant snippets:\n")
	b.WriteString(snippets)
	b.WriteString("\nExpected AI response format:\n\n")
	b.WriteString("Analysis:\n- likely runtime flow\n- likely failure point\n- why\n\n")
	b.WriteString("Suspicious files:\n- path + reason\n\n")
	b.WriteString("Missing context:\n- files or logs needed, if any\n\n")
	b.WriteString("Confirmed files:\n- list of file paths that should be passed to `codepatch context --files`\n\n")
	b.WriteString("Patch recommendation:\n- only if confidence is high\n- otherwise say \"not enough confidence yet\"\n")
	return b.String()
}

func renderCandidateFiles(candidates []Candidate) string {
	var b strings.Builder
	for _, candidate := range candidates {
		b.WriteString(candidate.Path)
		b.WriteString("\n")
	}
	return b.String()
}

func renderRankedFiles(candidates []Candidate) string {
	var b strings.Builder
	for i, candidate := range candidates {
		fmt.Fprintf(&b, "%d. %s\n   score: %d\n   reasons:\n", i+1, candidate.Path, candidate.Score)
		for _, reason := range candidate.Reasons {
			fmt.Fprintf(&b, "   - %s\n", reason)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func renderFlowMap(steps map[string][]string) string {
	keys := make([]string, 0, len(steps))
	for key := range steps {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("Potential flow:\n")
	for _, key := range keys {
		files := dedupe(steps[key])
		if len(files) == 0 {
			continue
		}
		b.WriteString(key)
		b.WriteString("\n   Candidate files:\n")
		for _, file := range files {
			fmt.Fprintf(&b, "   - %s\n", file)
		}
	}
	if b.String() == "Potential flow:\n" {
		b.WriteString("- No clear flow detected. Use ranked files and snippets first.\n")
	}
	return b.String()
}

func renderSnippets(snippets []Snippet) string {
	var b strings.Builder
	for _, snippet := range snippets {
		fmt.Fprintf(&b, "FILE: %s\nLINES: %d-%d\nREASON: %s\n\n%s\n\n", snippet.Path, snippet.Start, snippet.End, snippet.Reason, snippet.Text)
	}
	return b.String()
}

func renderConfirmedTemplate(candidates []Candidate, populate bool) string {
	var b strings.Builder
	b.WriteString("# Edit this list before generating patch context.\n")
	b.WriteString("# One file path per line.\n\n")
	if populate {
		for _, candidate := range candidates {
			b.WriteString(candidate.Path)
			b.WriteString("\n")
		}
	}
	return b.String()
}

func loadOrBuildRepoMap(root string, cfg config.Config) (string, error) {
	path := filepath.Join(root, ".codepatch", "repo-map.txt")
	if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < 24*time.Hour {
		data, err := os.ReadFile(path)
		return string(data), err
	}
	return smartcontext.RepoMap(root, cfg)
}

func sourceFiles(root string, cfg config.Config, includeTests bool) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if ignored(rel, cfg.Ignore) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !includeTests && isTest(rel) {
			return nil
		}
		if isSource(rel) {
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

func recentFiles(root string) map[string]bool {
	out := map[string]bool{}
	cmd := exec.Command("git", "log", "--name-only", "--pretty=format:", "-n", "50")
	cmd.Dir = root
	data, err := cmd.Output()
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out[filepath.ToSlash(line)] = true
		}
	}
	return out
}

func ignored(path string, patterns []string) bool {
	for _, pattern := range patterns {
		p := strings.TrimSpace(filepath.ToSlash(pattern))
		if p == "" {
			continue
		}
		if strings.HasSuffix(p, "/") && strings.HasPrefix(path, p) {
			return true
		}
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

func isSource(path string) bool {
	for _, suffix := range []string{".kt", ".java", ".xml", ".gradle", ".kts"} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

func isTest(path string) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, "/test/") || strings.Contains(lower, "/androidtest/") || strings.Contains(lower, "test.")
}

func isEntryPoint(path, content string) bool {
	lowerPath := strings.ToLower(path)
	return containsAny(content, []string{"FirebaseMessagingService", "BroadcastReceiver", "Service", "Activity", "Fragment", "ViewModel", "Worker"}) ||
		containsAny(lowerPath, []string{"service", "receiver", "activity", "fragment", "viewmodel", "worker", "notification", "module"})
}

func isCoordinator(path string) bool {
	return containsAny(strings.ToLower(path), []string{"manager", "coordinator", "service", "repository", "module", "handler", "builder"})
}

func containsAny(text string, terms []string) bool {
	lower := strings.ToLower(text)
	for _, term := range terms {
		if term != "" && strings.Contains(lower, strings.ToLower(term)) {
			return true
		}
	}
	return false
}

func dedupe(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range items {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func uniqueInts(items []int) []int {
	seen := map[int]bool{}
	var out []int
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	sort.Ints(out)
	return out
}

func countSnippetsFor(snippets []Snippet, path string) int {
	count := 0
	for _, snippet := range snippets {
		if snippet.Path == path {
			count++
		}
	}
	return count
}

func overlaps(snippets []Snippet, path string, start, end int) bool {
	for _, snippet := range snippets {
		if snippet.Path == path && start <= snippet.End && end >= snippet.Start {
			return true
		}
	}
	return false
}

func limitLines(text string, max int) string {
	lines := strings.Split(text, "\n")
	if len(lines) <= max {
		return text
	}
	return strings.Join(lines[:max], "\n") + "\n... repo map truncated ...\n"
}
