package compress

import (
	"regexp"
	"strings"
)

type Mode string

const (
	Light      Mode = "light"
	Medium     Mode = "medium"
	Aggressive Mode = "aggressive"
)

var fillerPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(could you please|can you please|please|kindly|i would like you to|i need you to|could you|can you|help me|thanks|thank you)\b`),
	regexp.MustCompile(`(?i)\b(as you can see|basically|actually|really|just|maybe|perhaps)\b`),
}

var replacements = map[string]string{
	"identify the issue causing": "fix",
	"make sure that":             "ensure",
	"do not use":                 "avoid",
	"return only":                "return",
	"unified git diff":           "unified diff",
}

func Prompt(input string, mode Mode) string {
	lines := splitLines(input)
	out := make([]string, 0, len(lines))
	seen := map[string]bool{}
	for _, line := range lines {
		line = strings.TrimSpace(removeFillers(line))
		if line == "" {
			continue
		}
		if mode == Medium || mode == Aggressive {
			line = compact(line)
		}
		if mode == Aggressive {
			line = aggressive(line)
		}
		key := strings.ToLower(strings.Trim(line, ". "))
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, ensureSentence(line))
	}
	return strings.Join(out, "\n")
}

func splitLines(input string) []string {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	var lines []string
	for _, line := range strings.Split(input, "\n") {
		lines = append(lines, splitSentences(line)...)
	}
	return lines
}

func splitSentences(line string) []string {
	var out []string
	start := 0
	for i, r := range line {
		if r != '.' && r != '!' && r != '?' {
			continue
		}
		end := i + 1
		out = append(out, line[start:end])
		start = end
	}
	if start < len(line) {
		out = append(out, line[start:])
	}
	return out
}

func removeFillers(line string) string {
	for _, pattern := range fillerPatterns {
		line = pattern.ReplaceAllString(line, "")
	}
	return strings.Join(strings.Fields(line), " ")
}

func compact(line string) string {
	lower := strings.ToLower(line)
	for from, to := range replacements {
		pattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(from))
		line = pattern.ReplaceAllString(line, to)
	}
	if strings.HasPrefix(lower, "fix ") {
		return upperFirst(line)
	}
	if strings.Contains(lower, "return") && strings.Contains(lower, "diff") {
		return "Return unified diff only"
	}
	return upperFirst(line)
}

func aggressive(line string) string {
	line = strings.ReplaceAll(line, "the existing ", "existing ")
	line = strings.ReplaceAll(line, "source code repository", "repo")
	line = strings.ReplaceAll(line, "when ", "if ")
	line = strings.ReplaceAll(line, "issue causing ", "")
	return strings.Join(strings.Fields(line), " ")
}

func upperFirst(line string) string {
	if line == "" {
		return line
	}
	return strings.ToUpper(line[:1]) + line[1:]
}

func ensureSentence(line string) string {
	if line == "" {
		return line
	}
	if strings.HasSuffix(line, "?") && strings.HasPrefix(strings.ToLower(line), "fix ") {
		return strings.TrimSuffix(line, "?") + "."
	}
	last := line[len(line)-1]
	if last == '.' || last == ':' || last == ')' || last == '?' || last == '!' {
		return line
	}
	return line + "."
}
