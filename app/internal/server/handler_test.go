package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cs-progress-tracker/app/internal/testkit"
)

func TestDashboardHandlerServesReactShell(t *testing.T) {
	root := testkit.NewCourseRepo(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	NewHandler(root).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{`id="root"`, "/assets/"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body missing %q:\n%s", want, body)
		}
	}
}
