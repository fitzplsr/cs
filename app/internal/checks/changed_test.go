package checks

import (
	"testing"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/testkit"
)

func TestTasksForChangedPathsMatchesWorkspaceAndEvidence(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}

	tasks := TasksForChangedPaths(manifest, []string{
		"README.md",
		"workspace/linux/w01-dir-analyzer/analyze.sh",
		"vault/02_Tasks/W01-T01.md",
	})

	if len(tasks) != 1 {
		t.Fatalf("tasks len = %d, want 1", len(tasks))
	}
	if tasks[0].ID != "W01-T01" {
		t.Fatalf("task id = %q, want W01-T01", tasks[0].ID)
	}
}
