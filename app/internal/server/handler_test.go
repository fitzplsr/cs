package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/testkit"
)

func TestDashboardHandlerShowsModulesAndTasks(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	manifest, err := course.Load(root)
	if err != nil {
		t.Fatalf("course.Load returned error: %v", err)
	}
	if _, _, err := progress.LoadOrInit(root, manifest, time.Now()); err != nil {
		t.Fatalf("LoadOrInit returned error: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{"CS Course Dashboard", "W01", "W01-T01", "Directory analyzer bash script"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
}
