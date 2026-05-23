package artifacts

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	gitpkg "github.com/300Ech/codepatch/internal/git"
)

func ResolveRepoRoot() (string, error) {
	return gitpkg.NewRunner().Root()
}

func AIGeneratedDir(root string) string {
	return filepath.Join(root, ".codepatch", "ai-generated")
}

func IsCodepatchPath(path string) bool {
	path = filepath.ToSlash(strings.TrimSpace(path))
	path = strings.TrimPrefix(path, "./")
	return path == ".codepatch" || strings.HasPrefix(path, ".codepatch/")
}

func OnlyCodepatchPaths(paths []string) bool {
	if len(paths) == 0 {
		return false
	}
	for _, path := range paths {
		if !IsCodepatchPath(path) {
			return false
		}
	}
	return true
}

func LatestPatch(root string) (string, bool, error) {
	return latestMatching(root, "*.patch")
}

func LatestConfirmedFiles(root string) (string, bool, error) {
	return latestMatching(root, "*-confirmed-files.txt")
}

func IsAIGeneratedPatch(root, path string) (string, bool, error) {
	if strings.TrimSpace(path) == "" {
		return "", false, nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false, err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return "", false, err
	}
	rel = filepath.ToSlash(rel)
	if strings.HasPrefix(rel, "../") || rel == ".." {
		return abs, false, nil
	}
	return abs, strings.HasPrefix(rel, ".codepatch/ai-generated/") && filepath.Ext(rel) == ".patch", nil
}

func latestMatching(root, pattern string) (string, bool, error) {
	matches, err := filepath.Glob(filepath.Join(AIGeneratedDir(root), pattern))
	if err != nil {
		return "", false, err
	}
	type candidate struct {
		path string
		info os.FileInfo
	}
	var candidates []candidate
	for _, path := range matches {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if info.IsDir() {
			continue
		}
		candidates = append(candidates, candidate{path: path, info: info})
	}
	if len(candidates) == 0 {
		return "", false, nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		left := candidates[i]
		right := candidates[j]
		if left.info.ModTime().Equal(right.info.ModTime()) {
			return left.path > right.path
		}
		return left.info.ModTime().After(right.info.ModTime())
	})
	return candidates[0].path, true, nil
}
