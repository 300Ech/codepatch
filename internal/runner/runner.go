package runner

import (
	"bytes"
	"fmt"
	"os/exec"
)

type Result struct {
	Output   string
	ExitCode int
}

func Run(command string, dir string) (string, error) {
	result, err := RunWithResult(command, dir)
	if err != nil {
		return result.Output, err
	}
	return result.Output, nil
}

func RunWithResult(command string, dir string) (Result, error) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		return Result{Output: out.String(), ExitCode: exitCode(err)}, fmt.Errorf("command failed: %s", command)
	}
	return Result{Output: out.String(), ExitCode: 0}, nil
}

func exitCode(err error) int {
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return 1
}
