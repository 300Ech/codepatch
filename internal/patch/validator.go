package patch

import (
	"bufio"
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
)

type ValidationOptions struct {
	MaxPatchSizeKB int
}

func Validate(data []byte, opts ValidationOptions) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}
	if opts.MaxPatchSizeKB > 0 && len(data) > opts.MaxPatchSizeKB*1024 {
		return fmt.Errorf("patch is larger than %d KB", opts.MaxPatchSizeKB)
	}
	if bytes.Contains(data, []byte("```")) {
		return fmt.Errorf("patch must not contain markdown code fences")
	}
	if !bytes.HasPrefix(trimmed, []byte("diff --git ")) {
		return fmt.Errorf("patch must start with diff --git")
	}

	scanner := bufio.NewScanner(bytes.NewReader(trimmed))
	inHunk := false
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "GIT binary patch") || strings.HasPrefix(line, "Binary files ") {
			return fmt.Errorf("binary patches are not supported")
		}
		if strings.HasPrefix(line, "diff --git ") {
			inHunk = false
			if err := validateDiffGitLine(line); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(line, "@@ ") {
			inHunk = true
			continue
		}
		if inHunk {
			if line == `\ No newline at end of file` || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
				continue
			}
			return fmt.Errorf("patch contains non-diff content: %s", line)
		}
		if isAllowedMetadataLine(line) {
			if strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") {
				if err := validateFileMarkerLine(line); err != nil {
					return err
				}
			}
			continue
		}
		return fmt.Errorf("patch contains non-diff content: %s", line)
	}
	return scanner.Err()
}

func isAllowedMetadataLine(line string) bool {
	prefixes := []string{
		"index ",
		"new file mode ",
		"deleted file mode ",
		"old mode ",
		"new mode ",
		"similarity index ",
		"dissimilarity index ",
		"rename from ",
		"rename to ",
		"copy from ",
		"copy to ",
		"--- ",
		"+++ ",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

func validateDiffGitLine(line string) error {
	fields := strings.Fields(line)
	if len(fields) != 4 {
		return fmt.Errorf("invalid diff header: %s", line)
	}
	for _, raw := range fields[2:] {
		if !strings.HasPrefix(raw, "a/") && !strings.HasPrefix(raw, "b/") {
			return fmt.Errorf("diff path must use a/ and b/ prefixes: %s", raw)
		}
		path := strings.TrimPrefix(strings.TrimPrefix(raw, "a/"), "b/")
		if err := ValidateRelativeRepoPath(path); err != nil {
			return err
		}
	}
	return nil
}

func validateFileMarkerLine(line string) error {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return fmt.Errorf("invalid file marker: %s", line)
	}
	raw := fields[1]
	if raw == "/dev/null" {
		return nil
	}
	if !strings.HasPrefix(raw, "a/") && !strings.HasPrefix(raw, "b/") {
		return fmt.Errorf("file marker path must use a/ or b/ prefix: %s", raw)
	}
	path := strings.TrimPrefix(strings.TrimPrefix(raw, "a/"), "b/")
	return ValidateRelativeRepoPath(path)
}

func ValidateRelativeRepoPath(path string) error {
	if path == "" {
		return fmt.Errorf("empty paths are not allowed")
	}
	if filepath.IsAbs(path) || strings.HasPrefix(path, "/") {
		return fmt.Errorf("absolute paths are not allowed: %s", path)
	}
	clean := filepath.Clean(path)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || strings.Contains(path, "../") {
		return fmt.Errorf("paths containing ../ are not allowed: %s", path)
	}
	return nil
}
