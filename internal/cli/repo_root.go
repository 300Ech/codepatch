package cli

import "github.com/300Ech/codepatch/internal/artifacts"

func resolveRepoRoot() (string, error) {
	return artifacts.ResolveRepoRoot()
}
