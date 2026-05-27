package checks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"cs-progress-tracker/app/internal/course"
)

func runCommandCheck(root string, runID string, check course.Check) CheckResult {
	timeout := time.Duration(check.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result := CheckResult{ID: check.ID, Status: StatusPassed}
	if check.Kind != "command" {
		result.Status = StatusFailed
		result.ExitCode = 127
		return result
	}
	if !allowedCommand(check.Command) {
		result.Status = StatusFailed
		result.ExitCode = 126
		return result
	}
	cmd := exec.CommandContext(ctx, "bash", "-lc", check.Command)
	cmd.Dir = filepath.Join(root, check.CWD)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	result.ExitCode = exitCode(err)
	if err != nil || ctx.Err() != nil {
		result.Status = StatusFailed
	}
	if stdout.Len() > 0 || result.Status == StatusFailed {
		result.StdoutPath = writeLog(root, runID, check.ID, "stdout", stdout.String())
	}
	if stderr.Len() > 0 || result.Status == StatusFailed {
		result.StderrPath = writeLog(root, runID, check.ID, "stderr", stderr.String())
	}
	return result
}

func allowedCommand(command string) bool {
	trimmed := strings.TrimSpace(command)
	allowedPrefixes := []string{"bash ", "go test ", "go vet ", "python3 ", "pytest ", "npm ", "docker compose "}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return false
}

func writeLog(root string, runID string, checkID string, stream string, content string) string {
	rel := filepath.Join("progress", "check-runs", "logs", fmt.Sprintf("%s-%s-%s.txt", runID, checkID, stream))
	path := filepath.Join(root, rel)
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	_ = os.WriteFile(path, []byte(content), 0o644)
	return rel
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return 1
}
