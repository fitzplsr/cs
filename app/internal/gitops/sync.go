package gitops

import (
	"fmt"
	"strings"
)

type CourseSyncPreview struct {
	CurrentBranch  string   `json:"current_branch"`
	UpstreamBranch string   `json:"upstream_branch"`
	ChangedFiles   []string `json:"changed_files"`
	Message        string   `json:"message"`
}

func PreviewCourseSync(root string, upstreamBranch string) (*CourseSyncPreview, error) {
	if upstreamBranch == "" {
		upstreamBranch = "main"
	}
	client := Client{Root: root}
	status, err := client.RunGit("status", "--short")
	if err != nil {
		return nil, fmt.Errorf("git status failed: %w\n%s", err, status)
	}
	if strings.TrimSpace(string(status)) != "" {
		return nil, fmt.Errorf("working tree is dirty; commit or stash changes before course sync")
	}
	branchBytes, err := client.RunGit("branch", "--show-current")
	if err != nil {
		return nil, fmt.Errorf("git branch failed: %w\n%s", err, branchBytes)
	}
	currentBranch := strings.TrimSpace(string(branchBytes))
	changedBytes, err := client.RunGit("diff", "--name-only", currentBranch+".."+upstreamBranch, "--", "app", "course", "scripts", ".github", "README.md")
	if err != nil {
		changedBytes = []byte{}
	}
	return &CourseSyncPreview{
		CurrentBranch:  currentBranch,
		UpstreamBranch: upstreamBranch,
		ChangedFiles:   splitLines(string(changedBytes)),
		Message:        "Предпросмотр синхронизации курса готов",
	}, nil
}

func ApplyCourseSync(root string, upstreamBranch string) (*CourseSyncPreview, error) {
	preview, err := PreviewCourseSync(root, upstreamBranch)
	if err != nil {
		return nil, err
	}
	client := Client{Root: root}
	out, err := client.RunGit("merge", "--no-edit", preview.UpstreamBranch)
	if err != nil {
		return preview, fmt.Errorf("git merge failed; resolve conflicts manually\n%s", out)
	}
	preview.Message = "Синхронизация курса применена"
	return preview, nil
}

func splitLines(raw string) []string {
	var result []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			result = append(result, line)
		}
	}
	return result
}
