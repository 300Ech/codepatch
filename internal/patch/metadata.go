package patch

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Metadata struct {
	RepoRoot  string `json:"repo_root"`
	RepoName  string `json:"repo_name"`
	GitBranch string `json:"git_branch"`
	CreatedAt string `json:"created_at"`
}

func NewMetadata(repoRoot, gitBranch string, createdAt time.Time) Metadata {
	return Metadata{
		RepoRoot:  repoRoot,
		RepoName:  filepath.Base(repoRoot),
		GitBranch: gitBranch,
		CreatedAt: createdAt.UTC().Format(time.RFC3339),
	}
}

func MetadataPath(patchPath string) string {
	return patchPath + ".json"
}

func ReadMetadata(patchPath string) (Metadata, bool, error) {
	data, err := os.ReadFile(MetadataPath(patchPath))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Metadata{}, false, nil
		}
		return Metadata{}, false, err
	}
	var metadata Metadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return Metadata{}, false, fmt.Errorf("read patch metadata: %w", err)
	}
	return metadata, true, nil
}

func WriteMetadata(patchPath string, metadata Metadata) error {
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.WriteFile(MetadataPath(patchPath), data, 0o644); err != nil {
		return fmt.Errorf("write patch metadata: %w", err)
	}
	return nil
}
