package gitops

import (
	"strings"
	"testing"
)

func TestBranchNameForTask(t *testing.T) {
	got := BranchName("task/", "W01-T01", "Directory analyzer bash script")
	want := "task/W01-T01-directory-analyzer-bash-script"
	if got != want {
		t.Fatalf("BranchName = %q, want %q", got, want)
	}
}

func TestManualPRCommands(t *testing.T) {
	got := ManualPRCommands("task/W01-T01-directory-analyzer-bash-script", "main", "W01-T01")
	for _, want := range []string{
		"git push -u origin task/W01-T01-directory-analyzer-bash-script",
		"gh pr create --base main --head task/W01-T01-directory-analyzer-bash-script --title W01-T01",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("ManualPRCommands = %q, want %q", got, want)
		}
	}
}
