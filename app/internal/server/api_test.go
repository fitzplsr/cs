package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/learner"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestDashboardAPIReturnsRussianSummary(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}
	if body["title"] != "Панель курса" {
		t.Fatalf("title = %#v", body["title"])
	}
	for _, field := range []string{"active_tasks", "failed_tasks", "pending_review"} {
		if _, ok := body[field].([]any); !ok {
			t.Fatalf("%s should be an array, got %#v", field, body[field])
		}
	}
	if !strings.Contains(rec.Body.String(), "W01-T01") {
		t.Fatalf("body missing task id: %s", rec.Body.String())
	}
}

func TestTaskStartAPIStartsTask(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	moduleState := state.Modules["W01"]
	moduleState.Status = progress.ModuleActive
	state.Modules["W01"] = moduleState
	if err := progress.Save(root, state); err != nil {
		t.Fatalf("progress.Save returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/tasks/W01-T01/start", nil)
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"status":"in_progress"`) {
		t.Fatalf("body missing in_progress: %s", rec.Body.String())
	}
}

func TestTaskSubmitAPIRequiresPassedChecks(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/tasks/W01-T01/submit", nil)
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Проверки задачи еще не пройдены") {
		t.Fatalf("body missing checks message: %s", rec.Body.String())
	}
}

func TestTaskCommentAPIWritesRussianComment(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	moduleState := state.Modules["W01"]
	moduleState.Status = progress.ModuleActive
	state.Modules["W01"] = moduleState
	if err := progress.Save(root, state); err != nil {
		t.Fatalf("progress.Save returned error: %v", err)
	}
	if _, err := learner.StartTask(root, manifest, state, "W01-T01"); err != nil {
		t.Fatalf("StartTask returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/tasks/W01-T01/comments", strings.NewReader(`{"text":"Нужно повторить git diff --cached"}`))
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Комментарий добавлен") {
		t.Fatalf("body missing russian confirmation: %s", rec.Body.String())
	}
}

func TestLearningLinesAPIReturnsRelatedTopics(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	if err := os.WriteFile(filepath.Join(root, "course", "learning-lines.yml"), []byte(`lines:
  - id: git-workflow
    title: "Git и инженерный workflow"
    nodes:
      - id: git-basics
        title: "Working tree, index, commit"
        module_id: W01
        task_ids: [W01-T01]
      - id: ci-review
        title: "CI и PR review"
        module_id: W19
        task_ids: [W19-T01]
`), 0o644); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/learning-lines?task_id=W01-T01", nil)
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Git") {
		t.Fatalf("body missing learning line: %s", rec.Body.String())
	}
}

func TestCourseSyncAPIRequiresConfirmation(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	req := httptest.NewRequest(http.MethodPost, "/api/git/course-sync", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Нужно подтвердить синхронизацию курса") {
		t.Fatalf("body missing confirmation message: %s", rec.Body.String())
	}
}

func TestCourseSyncPreviewAPIReportsBranch(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	runServerGit(t, root, "config", "user.email", "test@example.local")
	runServerGit(t, root, "config", "user.name", "Test User")
	runServerGit(t, root, "add", ".")
	runServerGit(t, root, "commit", "-m", "baseline")

	req := httptest.NewRequest(http.MethodGet, "/api/git/course-sync", nil)
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Предпросмотр синхронизации курса готов") {
		t.Fatalf("body missing preview message: %s", rec.Body.String())
	}
}

func runServerGit(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}
