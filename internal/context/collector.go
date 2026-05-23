package context

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/300Ech/codepatch/internal/config"
	"github.com/300Ech/codepatch/internal/patch"
)

type File struct {
	Path    string
	Content string
}

func Collect(root string, paths []string, cfg config.Config) ([]File, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("pass at least one file with --files")
	}
	if len(paths) > cfg.MaxFiles {
		return nil, fmt.Errorf("too many files: max is %d", cfg.MaxFiles)
	}

	files := make([]File, 0, len(paths))
	for _, requested := range paths {
		rel, err := normalize(root, requested)
		if err != nil {
			return nil, err
		}
		if ignored(rel, cfg.Ignore) {
			continue
		}
		if err := patch.ValidateRelativeRepoPath(rel); err != nil {
			return nil, err
		}
		full := filepath.Join(root, rel)
		info, err := os.Stat(full)
		if err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("file not found: %s", rel)
			}
			return nil, err
		}
		if info.IsDir() {
			return nil, fmt.Errorf("path is a directory: %s", rel)
		}
		if info.Size() > int64(cfg.MaxFileSizeKB)*1024 {
			continue
		}
		data, err := os.ReadFile(full)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: rel, Content: string(data)})
	}
	return files, nil
}

func normalize(root, requested string) (string, error) {
	if filepath.IsAbs(requested) {
		rel, err := filepath.Rel(root, requested)
		if err != nil {
			return "", err
		}
		return filepath.ToSlash(rel), nil
	}
	return filepath.ToSlash(filepath.Clean(requested)), nil
}

func ignored(path string, patterns []string) bool {
	for _, pattern := range patterns {
		p := strings.TrimSpace(filepath.ToSlash(pattern))
		if p == "" {
			continue
		}
		if strings.HasSuffix(p, "/") {
			if strings.HasPrefix(path, p) {
				return true
			}
			continue
		}
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}
