package smartcontext

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/300Ech/codepatch/internal/config"
	contextpkg "github.com/300Ech/codepatch/internal/context"
)

type ErrorLocation struct {
	Path string
	Line int
}

type Symbol struct {
	File    string
	Name    string
	Kind    string
	Uses    []string
	Methods []string
	Snippet string
}

var (
	errorLocationPattern = regexp.MustCompile(`([A-Za-z0-9_./-]+\.(?:kt|java|xml|gradle|kts)):\(?(\d+)`)
	symbolDeclPattern    = regexp.MustCompile(`\b(class|interface|object|enum class|data class)\s+([A-Za-z_][A-Za-z0-9_]*)`)
	kotlinFunPattern     = regexp.MustCompile(`\bfun\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	javaMethodPattern    = regexp.MustCompile(`\b(?:public|private|protected|static|\s)+[A-Za-z0-9_<>, ?\[\]]+\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(`)
	typeUsePattern       = regexp.MustCompile(`\b[A-Z][A-Za-z0-9_]+\b`)
)

func StripImports(content string) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	omitted := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "import ") || strings.HasPrefix(trimmed, "package ") {
			omitted = true
			continue
		}
		if omitted && trimmed == "" {
			continue
		}
		if omitted {
			out = append(out, "// imports omitted")
			omitted = false
		}
		out = append(out, line)
	}
	return dedupeOmitted(out)
}

func dedupeOmitted(lines []string) string {
	out := make([]string, 0, len(lines))
	lastOmitted := false
	for _, line := range lines {
		omitted := strings.TrimSpace(line) == "// imports omitted"
		if omitted && lastOmitted {
			continue
		}
		out = append(out, line)
		lastOmitted = omitted
	}
	return strings.Join(out, "\n")
}

func CollapseUnchanged(content string) string {
	lines := strings.Split(content, "\n")
	if len(lines) <= 80 {
		return content
	}
	out := make([]string, 0, len(lines))
	omitted := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if i < 8 || isDeclaration(trimmed) || strings.Contains(trimmed, "override ") || strings.Contains(trimmed, "interface ") || strings.Contains(trimmed, "extends ") || strings.Contains(trimmed, "implements ") {
			out = append(out, line)
			omitted = false
			continue
		}
		if trimmed == "}" || trimmed == "{" {
			out = append(out, line)
			omitted = false
			continue
		}
		if !omitted {
			out = append(out, "    // ... omitted unrelated code ...")
			omitted = true
		}
	}
	return strings.Join(out, "\n")
}

func MinimalFiles(files []contextpkg.File, stripImports bool, collapse bool) []contextpkg.File {
	out := make([]contextpkg.File, 0, len(files))
	for _, file := range files {
		content := file.Content
		if stripImports {
			content = StripImports(content)
		}
		if collapse {
			content = CollapseUnchanged(content)
		}
		out = append(out, contextpkg.File{Path: file.Path, Content: content})
	}
	return out
}

func ExtractErrorLocations(text string) []ErrorLocation {
	seen := map[string]bool{}
	var out []ErrorLocation
	for _, match := range errorLocationPattern.FindAllStringSubmatch(text, -1) {
		if len(match) < 3 {
			continue
		}
		var line int
		fmt.Sscanf(match[2], "%d", &line)
		if line <= 0 {
			continue
		}
		key := fmt.Sprintf("%s:%d", match[1], line)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, ErrorLocation{Path: match[1], Line: line})
	}
	return out
}

func ErrorWindows(root string, locations []ErrorLocation, window int) ([]contextpkg.File, error) {
	if window <= 0 {
		window = 60
	}
	byFile := map[string][]int{}
	for _, loc := range locations {
		byFile[loc.Path] = append(byFile[loc.Path], loc.Line)
	}
	files := make([]contextpkg.File, 0, len(byFile))
	for path, lines := range byFile {
		content, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return nil, err
		}
		all := strings.Split(string(content), "\n")
		start := len(all)
		end := 1
		for _, line := range lines {
			half := window / 2
			if line-half < start {
				start = line - half
			}
			if line+half > end {
				end = line + half
			}
		}
		if start < 1 {
			start = 1
		}
		if end > len(all) {
			end = len(all)
		}
		snippet := strings.Join(all[start-1:end], "\n")
		files = append(files, contextpkg.File{Path: fmt.Sprintf("%s\nLINES: %d-%d", path, start, end), Content: snippet})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

func FindSymbol(root string, cfg config.Config, name string) ([]Symbol, error) {
	var symbols []Symbol
	err := walkSource(root, cfg, func(path string) error {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		content := string(data)
		if !strings.Contains(content, name) {
			return nil
		}
		snippet := symbolSnippet(content, name)
		if snippet == "" {
			return nil
		}
		symbols = append(symbols, Symbol{
			File:    path,
			Name:    name,
			Kind:    symbolKind(snippet),
			Uses:    topUses(snippet, name, 12),
			Methods: methods(snippet, 20),
			Snippet: snippet,
		})
		return nil
	})
	return symbols, err
}

func RepoMap(root string, cfg config.Config) (string, error) {
	var b strings.Builder
	err := walkSource(root, cfg, func(path string) error {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		symbols := summarizeFile(string(data), cfg.RepoMap.MaxSymbolsPerFile)
		if len(symbols) == 0 {
			return nil
		}
		b.WriteString(path)
		b.WriteString("\n")
		for _, symbol := range symbols {
			b.WriteString("- ")
			b.WriteString(symbol)
			b.WriteString("\n")
		}
		b.WriteString("\n")
		return nil
	})
	return b.String(), err
}

func WriteRepoMap(root string, cfg config.Config) (string, error) {
	text, err := RepoMap(root, cfg)
	if err != nil {
		return "", err
	}
	path := filepath.Join(root, ".codepatch", "repo-map.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func EstimateTokens(text string) int {
	if text == "" {
		return 0
	}
	return (len(text) + 3) / 4
}

func ApplyBudget(sections []string, budget int) string {
	if budget <= 0 {
		return strings.Join(sections, "\n")
	}
	var out []string
	used := 0
	for _, section := range sections {
		cost := EstimateTokens(section)
		if used+cost > budget {
			out = append(out, fmt.Sprintf("\n[context truncated before budget %d tokens]", budget))
			break
		}
		out = append(out, section)
		used += cost
	}
	return strings.Join(out, "\n")
}

func RenderSymbols(symbols []Symbol) string {
	var b strings.Builder
	for _, symbol := range symbols {
		fmt.Fprintf(&b, "SYMBOL: %s\nFILE: %s\n", symbol.Name, symbol.File)
		if symbol.Kind != "" {
			fmt.Fprintf(&b, "kind: %s\n", symbol.Kind)
		}
		if len(symbol.Uses) > 0 {
			b.WriteString("uses:\n")
			for _, use := range symbol.Uses {
				fmt.Fprintf(&b, "- %s\n", use)
			}
		}
		if len(symbol.Methods) > 0 {
			b.WriteString("methods:\n")
			for _, method := range symbol.Methods {
				fmt.Fprintf(&b, "- %s\n", method)
			}
		}
		b.WriteString("----- BEGIN SYMBOL -----\n")
		b.WriteString(symbol.Snippet)
		if !strings.HasSuffix(symbol.Snippet, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("----- END SYMBOL -----\n\n")
	}
	return b.String()
}

func Dependencies(root string, cfg config.Config, paths []string, limit int) ([]contextpkg.File, error) {
	if limit <= 0 {
		limit = 8
	}
	base, err := contextpkg.Collect(root, paths, cfg)
	if err != nil {
		return nil, err
	}
	refs := map[string]bool{}
	for _, file := range base {
		for _, use := range topUses(file.Content, "", 40) {
			refs[use] = true
		}
	}
	var deps []contextpkg.File
	err = walkSource(root, cfg, func(path string) error {
		for _, original := range paths {
			if filepath.ToSlash(filepath.Clean(original)) == path {
				return nil
			}
		}
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		content := string(data)
		for ref := range refs {
			if regexp.MustCompile(`\b(class|interface|object|data class|enum class)\s+` + regexp.QuoteMeta(ref) + `\b`).MatchString(content) {
				deps = append(deps, contextpkg.File{Path: path, Content: symbolSnippet(content, ref)})
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(deps) > limit {
		deps = deps[:limit]
	}
	return append(base, deps...), nil
}

func walkSource(root string, cfg config.Config, fn func(path string) error) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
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
		if isIgnored(rel, cfg.Ignore) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(rel, ".kt") && !strings.HasSuffix(rel, ".java") && !strings.HasSuffix(rel, ".xml") && !strings.HasSuffix(rel, ".gradle") && !strings.HasSuffix(rel, ".kts") {
			return nil
		}
		return fn(rel)
	})
}

func isIgnored(path string, patterns []string) bool {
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

func symbolSnippet(content string, name string) string {
	lines := strings.Split(content, "\n")
	start := -1
	for i, line := range lines {
		if strings.Contains(line, name) && (strings.Contains(line, "class ") || strings.Contains(line, "interface ") || strings.Contains(line, "object ") || strings.Contains(line, "fun ") || strings.Contains(line, " val ") || strings.Contains(line, " var ")) {
			start = i
			break
		}
	}
	if start < 0 {
		return ""
	}
	end := matchingBlockEnd(lines, start)
	if end < start {
		end = start + 40
		if end >= len(lines) {
			end = len(lines) - 1
		}
	}
	if end-start > 140 {
		end = start + 140
	}
	return strings.Join(lines[start:end+1], "\n")
}

func matchingBlockEnd(lines []string, start int) int {
	depth := 0
	seenBrace := false
	for i := start; i < len(lines); i++ {
		for _, r := range lines[i] {
			if r == '{' {
				depth++
				seenBrace = true
			}
			if r == '}' {
				depth--
				if seenBrace && depth <= 0 {
					return i
				}
			}
		}
	}
	return -1
}

func summarizeFile(content string, max int) []string {
	var out []string
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		switch {
		case symbolDeclPattern.MatchString(line):
			out = append(out, symbolDeclPattern.FindString(line))
		case kotlinFunPattern.MatchString(line):
			out = append(out, "fun "+kotlinFunPattern.FindStringSubmatch(line)[1]+"()")
		case javaMethodPattern.MatchString(line):
			out = append(out, "method "+javaMethodPattern.FindStringSubmatch(line)[1]+"()")
		}
		if len(out) >= max {
			break
		}
	}
	return out
}

func symbolKind(snippet string) string {
	if match := symbolDeclPattern.FindStringSubmatch(snippet); len(match) >= 2 {
		return match[1]
	}
	if kotlinFunPattern.MatchString(snippet) {
		return "function"
	}
	return ""
}

func methods(content string, max int) []string {
	seen := map[string]bool{}
	var out []string
	for _, match := range kotlinFunPattern.FindAllStringSubmatch(content, -1) {
		name := match[1] + "()"
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
		if len(out) >= max {
			return out
		}
	}
	for _, match := range javaMethodPattern.FindAllStringSubmatch(content, -1) {
		name := match[1] + "()"
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
		if len(out) >= max {
			return out
		}
	}
	return out
}

func topUses(content string, exclude string, max int) []string {
	seen := map[string]bool{}
	var out []string
	for _, match := range typeUsePattern.FindAllString(content, -1) {
		if match == exclude || seen[match] || isBuiltin(match) {
			continue
		}
		seen[match] = true
		out = append(out, match)
		if len(out) >= max {
			break
		}
	}
	return out
}

func isBuiltin(name string) bool {
	switch name {
	case "String", "Int", "Long", "Boolean", "Float", "Double", "List", "Map", "Set", "Unit", "Override", "Return":
		return true
	default:
		return false
	}
}

func isDeclaration(trimmed string) bool {
	return strings.HasPrefix(trimmed, "class ") ||
		strings.HasPrefix(trimmed, "data class ") ||
		strings.HasPrefix(trimmed, "interface ") ||
		strings.HasPrefix(trimmed, "object ") ||
		strings.HasPrefix(trimmed, "fun ") ||
		strings.Contains(trimmed, " fun ") ||
		strings.Contains(trimmed, " val ") ||
		strings.Contains(trimmed, " var ")
}
