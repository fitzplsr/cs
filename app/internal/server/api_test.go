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

func TestDashboardAPIIncludesModuleLessonsAndQuizzes(t *testing.T) {
	root := newServerLessonQuizRepo(t)

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var dashboard DashboardView
	if err := json.Unmarshal(rec.Body.Bytes(), &dashboard); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}
	if len(dashboard.Modules) != 1 {
		t.Fatalf("modules len = %d, want 1", len(dashboard.Modules))
	}
	module := dashboard.Modules[0]
	if len(module.Lessons) != 1 || module.Lessons[0].ID != "W01-L01" {
		t.Fatalf("lessons = %#v", module.Lessons)
	}
	if len(module.Quizzes) != 1 || module.Quizzes[0].ID != "W01-Q01" {
		t.Fatalf("quizzes = %#v", module.Quizzes)
	}
}

func TestLessonAPIReturnsLessonContent(t *testing.T) {
	root := newServerLessonQuizRepo(t)

	req := httptest.NewRequest(http.MethodGet, "/api/lessons/W01-L01", nil)
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var lesson LessonContentView
	if err := json.Unmarshal(rec.Body.Bytes(), &lesson); err != nil {
		t.Fatalf("json.Unmarshal returned error: %v", err)
	}
	if lesson.ID != "W01-L01" || lesson.ModuleID != "W01" || !strings.Contains(lesson.Content, "Основной материал W01") {
		t.Fatalf("lesson = %#v", lesson)
	}
}

func TestQuizAPIHidesAnswersAndStoresSubmission(t *testing.T) {
	root := newServerLessonQuizRepo(t)

	req := httptest.NewRequest(http.MethodGet, "/api/quizzes/W01-Q01", nil)
	rec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"answer"`) {
		t.Fatalf("quiz response leaks answers: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Что попадает в commit") {
		t.Fatalf("quiz response missing prompt: %s", rec.Body.String())
	}

	submitReq := httptest.NewRequest(http.MethodPost, "/api/quizzes/W01-Q01/submit", strings.NewReader(`{"answers":{"q1":"b","q2":"a"}}`))
	submitRec := httptest.NewRecorder()
	NewHandler(root).ServeHTTP(submitRec, submitReq)

	if submitRec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", submitRec.Code, submitRec.Body.String())
	}
	if !strings.Contains(submitRec.Body.String(), `"score":2`) || !strings.Contains(submitRec.Body.String(), "Тест пройден") {
		t.Fatalf("quiz result body = %s", submitRec.Body.String())
	}
	data, err := os.ReadFile(filepath.Join(root, "progress", "quizzes", "W01-Q01.json"))
	if err != nil {
		t.Fatalf("quiz result was not stored: %v", err)
	}
	if !strings.Contains(string(data), `"quiz_id": "W01-Q01"`) {
		t.Fatalf("stored quiz result = %s", data)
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

func newServerLessonQuizRepo(t *testing.T) string {
	t.Helper()
	root := testkit.NewCourseRepo(t)
	mkdirServer(t, filepath.Join(root, "course", "lessons", "W01"))
	mkdirServer(t, filepath.Join(root, "course", "quizzes"))
	writeServerFile(t, filepath.Join(root, "course", "course.yml"), `course_id: cs-foundation-20w
version: 1
student:
  name: "Student"
  github: "student"
settings:
  weekly_hours: 20
  default_branch: main
  progress_branch_prefix: task/
modules:
  - id: W01
    title: "Linux, терминал, Git"
    week: 1
    status: available
    estimated_hours: 20
    goals:
      - "Работать с терминалом"
    prerequisites: []
    lessons:
      - id: W01-L01
        title: "Терминал и файлы"
        path: "lessons/W01/01-terminal-and-files.md"
        estimated_minutes: 35
    quizzes:
      - id: W01-Q01
        title: "Проверка теории W01"
        path: "quizzes/W01-linux-git.yml"
        passing_score: 2
    resources: []
    tasks: []
`)
	writeServerFile(t, filepath.Join(root, "course", "lessons", "W01", "01-terminal-and-files.md"), "# Терминал и файлы\n\nОсновной материал W01.\n")
	writeServerFile(t, filepath.Join(root, "course", "quizzes", "W01-linux-git.yml"), `id: W01-Q01
module_id: W01
title: "Проверка теории W01"
passing_score: 2
questions:
  - id: q1
    prompt: "Что попадает в commit?"
    type: single_choice
    options:
      - id: a
        text: "Все файлы рабочей директории"
      - id: b
        text: "Снимок index"
    answer: b
    explanation: "Commit фиксирует подготовленный index."
  - id: q2
    prompt: "Что показывает git status?"
    type: single_choice
    options:
      - id: a
        text: "Состояние working tree и index"
      - id: b
        text: "Только историю коммитов"
    answer: a
    explanation: "git status показывает changes в working tree и index."
`)
	return root
}

func mkdirServer(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q) returned error: %v", path, err)
	}
}

func writeServerFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) returned error: %v", path, err)
	}
}
