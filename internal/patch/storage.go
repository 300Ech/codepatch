package patch

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/300Ech/codepatch/internal/artifacts"
)

func Store(root string, data []byte, now time.Time, inputPath string) (string, error) {
	if stored, ok, err := artifacts.IsAIGeneratedPatch(root, inputPath); err != nil {
		return "", err
	} else if ok {
		return stored, nil
	}

	dir := artifacts.AIGeneratedDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, now.Format("20060102-150405")+"-applied.patch")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write patch copy: %w", err)
	}
	return path, nil
}
