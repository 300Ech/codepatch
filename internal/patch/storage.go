package patch

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func Store(root string, data []byte, now time.Time) (string, error) {
	dir := filepath.Join(root, ".codepatch", "patches")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, now.Format("20060102-150405")+".patch")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write patch copy: %w", err)
	}
	return path, nil
}
