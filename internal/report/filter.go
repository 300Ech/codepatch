package report

import (
	"regexp"
	"strings"
)

type FilterResult struct {
	Lines     []string
	Locations []string
	Truncated bool
}

var relevantPatterns = []*regexp.Regexp{
	regexp.MustCompile(`^e:\s+.+\.kt:\(\d+,\s*\d+\):`),
	regexp.MustCompile(`.+\.kt:\d+:\d+:.+`),
	regexp.MustCompile(`.+\.java:\d+:\s+error:.+`),
	regexp.MustCompile(`.+\.xml:\d+:.+`),
	regexp.MustCompile(`(?i)android resource linking failed`),
	regexp.MustCompile(`(?i)\berror:\s+resource .+`),
	regexp.MustCompile(`^> Task .+ FAILED$`),
	regexp.MustCompile(`(?i)^execution failed for task .+`),
	regexp.MustCompile(`(?i)^failure: build failed`),
	regexp.MustCompile(`(?i)^what went wrong:`),
	regexp.MustCompile(`(?i)^> .+detekt.+`),
	regexp.MustCompile(`.+ - \[.+\] at .+\.kt:\d+:\d+`),
	regexp.MustCompile(`.+Test > .+ FAILED$`),
	regexp.MustCompile(`(?i)there were failing tests`),
	regexp.MustCompile(`(?i)^tests run: .*failures?: [1-9]`),
	regexp.MustCompile(`^\s*(java\.lang\.AssertionError|org\.junit\..+|kotlin\..+Exception|.+Exception):`),
	regexp.MustCompile(`^\s*(Expected|expected): .+`),
	regexp.MustCompile(`^\s*(Actual|actual|but was): .+`),
}

var locationPatterns = []*regexp.Regexp{
	regexp.MustCompile(`([A-Za-z0-9_./-]+\.(?:kt|java|xml|gradle|kts)):\(?(\d+)(?:,\s*\d+)?\)?`),
	regexp.MustCompile(`at ([A-Za-z0-9_./-]+\.kt):(\d+):\d+`),
}

func FilterLog(raw string, maxLines int) FilterResult {
	if maxLines <= 0 {
		maxLines = 120
	}
	lines := strings.Split(raw, "\n")
	result := FilterResult{
		Lines:     make([]string, 0, maxLines),
		Locations: []string{},
	}
	seenLines := map[string]bool{}
	seenLocations := map[string]bool{}

	for _, line := range lines {
		clean := strings.TrimRight(line, "\r")
		if clean == "" || isNoise(clean) || !isRelevant(clean) {
			continue
		}
		normalized := strings.TrimSpace(clean)
		if seenLines[normalized] {
			continue
		}
		seenLines[normalized] = true

		for _, location := range extractLocations(clean) {
			if !seenLocations[location] {
				seenLocations[location] = true
				result.Locations = append(result.Locations, location)
			}
		}

		if len(result.Lines) >= maxLines {
			result.Truncated = true
			break
		}
		result.Lines = append(result.Lines, clean)
	}

	if len(result.Lines) == 0 {
		result.Lines = fallbackLines(lines, maxLines)
	}
	return result
}

func isRelevant(line string) bool {
	trimmed := strings.TrimSpace(line)
	for _, pattern := range relevantPatterns {
		if pattern.MatchString(trimmed) {
			return true
		}
	}
	return false
}

func isNoise(line string) bool {
	trimmed := strings.TrimSpace(line)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(trimmed, "Downloading ") ||
		strings.HasPrefix(trimmed, "Downloaded ") ||
		strings.Contains(lower, "gradle daemon") ||
		strings.Contains(lower, "starting a gradle daemon") ||
		strings.Contains(lower, "daemon will be stopped") ||
		strings.HasPrefix(trimmed, "> Task ") && !strings.HasSuffix(trimmed, " FAILED") ||
		strings.Contains(lower, "deprecated gradle features were used") ||
		strings.Contains(lower, "build cache") {
		return true
	}
	return false
}

func extractLocations(line string) []string {
	var locations []string
	for _, pattern := range locationPatterns {
		for _, match := range pattern.FindAllStringSubmatch(line, -1) {
			if len(match) >= 3 {
				locations = append(locations, match[1]+":"+match[2])
			}
		}
	}
	return locations
}

func fallbackLines(lines []string, maxLines int) []string {
	out := make([]string, 0, maxLines)
	for _, line := range lines {
		clean := strings.TrimSpace(line)
		if clean == "" || isNoise(clean) {
			continue
		}
		out = append(out, line)
		if len(out) >= maxLines {
			break
		}
	}
	if len(out) == 0 {
		return []string{"No relevant compiler, lint, or test errors could be extracted from the raw log."}
	}
	return out
}
