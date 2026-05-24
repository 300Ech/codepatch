package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type Runner struct{}

func NewRunner() Runner {
	return Runner{}
}

func (Runner) Root() (string, error) {
	out, err := runGit("", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("current directory is not inside a git repository")
	}
	return strings.TrimSpace(out), nil
}

func (Runner) RootAt(dir string) (string, error) {
	out, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("%s is not inside a git repository", dir)
	}
	return strings.TrimSpace(out), nil
}

func (Runner) Branch(root string) (string, error) {
	out, err := runGit(root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func (Runner) IsClean(root string) (bool, error) {
	out, err := runGit(root, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "", nil
}

func (Runner) StatusPorcelain(root string) (string, error) {
	return runGit(root, "status", "--porcelain")
}

func (Runner) CreateBranch(root, name string) error {
	_, err := runGit(root, "switch", "-c", name)
	return err
}

func (Runner) ApplyCheck(root, patchPath string) (string, error) {
	return runGit(root, "apply", "--check", patchPath)
}

func (Runner) Apply3Way(root, patchPath string) (string, error) {
	return runGit(root, "apply", "--3way", patchPath)
}

func (Runner) DiffNameOnly(root string) (string, error) {
	return runGit(root, "diff", "--name-only", "HEAD")
}

func (Runner) DiffStat(root string) (string, error) {
	return runGit(root, "diff", "--stat", "HEAD")
}

func (Runner) Diff(root string) (string, error) {
	return runGit(root, "diff", "HEAD")
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("%s", strings.TrimSpace(out.String()))
	}
	return out.String(), nil
}
