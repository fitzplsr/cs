package course

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadLearningLinesMapsTaskToPreviousCurrentFuture(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "course"), 0o755); err != nil {
		t.Fatalf("MkdirAll returned error: %v", err)
	}
	data := []byte(`lines:
  - id: git-workflow
    title: "Git и инженерный workflow"
    nodes:
      - id: git-basics
        title: "Working tree, index, commit"
        module_id: W01
        task_ids: [W01-T02]
      - id: ci-review
        title: "CI и PR review"
        module_id: W19
        task_ids: [W19-T01]
`)
	if err := os.WriteFile(filepath.Join(root, "course", "learning-lines.yml"), data, 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	lines, err := LoadLearningLines(root)
	if err != nil {
		t.Fatalf("LoadLearningLines returned error: %v", err)
	}
	related := lines.RelatedToTask("W01-T02")

	if related == nil {
		t.Fatalf("related line is nil")
	}
	if related.Current.Title != "Working tree, index, commit" {
		t.Fatalf("current = %q", related.Current.Title)
	}
	if len(related.Future) != 1 || related.Future[0].ModuleID != "W19" {
		t.Fatalf("future = %#v, want W19 node", related.Future)
	}
}
