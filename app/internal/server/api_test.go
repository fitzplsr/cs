package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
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
