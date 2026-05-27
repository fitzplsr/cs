package checks

const (
	StatusPassed = "passed"
	StatusFailed = "failed"
	StatusManual = "manual"
)

type RunResult struct {
	CheckRunID string        `json:"check_run_id"`
	TaskID     string        `json:"task_id"`
	Status     string        `json:"status"`
	StartedAt  string        `json:"started_at"`
	FinishedAt string        `json:"finished_at"`
	DurationMS int64         `json:"duration_ms"`
	Checks     []CheckResult `json:"checks"`
}

type CheckResult struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	ExitCode   int    `json:"exit_code"`
	StdoutPath string `json:"stdout_path,omitempty"`
	StderrPath string `json:"stderr_path,omitempty"`
}
