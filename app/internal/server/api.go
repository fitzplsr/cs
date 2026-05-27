package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"cs-progress-tracker/app/internal/checks"
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/learner"
	"cs-progress-tracker/app/internal/progress"
)

type apiError struct {
	Error apiErrorBody `json:"error"`
}

type apiErrorBody struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}

func newAPIHandler(root string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/dashboard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Метод не поддерживается")
			return
		}
		manifest, state, err := loadCourseState(root)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, buildDashboardView(manifest, state))
	})
	mux.HandleFunc("/api/modules", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Метод не поддерживается")
			return
		}
		manifest, state, err := loadCourseState(root)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
			return
		}
		var modules []ModuleView
		for _, module := range manifest.Modules {
			modules = append(modules, buildModuleView(module, state.Modules[module.ID]))
		}
		writeJSON(w, http.StatusOK, modules)
	})
	mux.HandleFunc("/api/tasks/", func(w http.ResponseWriter, r *http.Request) {
		handleTaskAPI(root, w, r)
	})
	mux.HandleFunc("/api/modules/", func(w http.ResponseWriter, r *http.Request) {
		handleModuleAPI(root, w, r)
	})
	return mux
}

func handleTaskAPI(root string, w http.ResponseWriter, r *http.Request) {
	taskID, action, err := parseActionPath(r.URL.Path, "/api/tasks/")
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	manifest, state, err := loadCourseState(root)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
		return
	}
	task, ok := manifest.TaskByID(taskID)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf("Задача %s не найдена", taskID))
		return
	}
	switch {
	case r.Method == http.MethodGet && action == "":
		writeJSON(w, http.StatusOK, buildTaskView(task, state.Modules[task.ModuleID].Tasks[task.ID]))
	case r.Method == http.MethodPost && action == "start":
		if _, err := learner.StartTask(root, manifest, state, task.ID); err != nil {
			writeError(w, http.StatusConflict, "invalid_state", err.Error())
			return
		}
		state, _ = progress.Load(root)
		writeJSON(w, http.StatusOK, buildTaskView(task, state.Modules[task.ModuleID].Tasks[task.ID]))
	case r.Method == http.MethodPost && action == "check":
		result, err := learner.RunTaskCheck(root, manifest, state, task.ID, checks.Options{Now: time.Now, AssumeYes: true})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "check_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, result)
	default:
		writeError(w, http.StatusNotFound, "not_found", "API endpoint не найден")
	}
}

func handleModuleAPI(root string, w http.ResponseWriter, r *http.Request) {
	moduleID, action, err := parseActionPath(r.URL.Path, "/api/modules/")
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	manifest, state, err := loadCourseState(root)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
		return
	}
	module, ok := manifest.ModuleByID(moduleID)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf("Модуль %s не найден", moduleID))
		return
	}
	switch {
	case r.Method == http.MethodPost && action == "report":
		result, err := learner.GenerateWeekReport(root, manifest, state, module.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "report_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, result)
	default:
		writeError(w, http.StatusNotFound, "not_found", "API endpoint не найден")
	}
}

func loadCourseState(root string) (*course.Manifest, *progress.State, error) {
	manifest, err := course.Load(root)
	if err != nil {
		return nil, nil, err
	}
	state, _, err := progress.LoadOrInit(root, manifest, time.Now())
	if err != nil {
		return nil, nil, err
	}
	return manifest, state, nil
}

func parseActionPath(path string, prefix string) (string, string, error) {
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" || rest == path {
		return "", "", fmt.Errorf("API endpoint не найден")
	}
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return "", "", fmt.Errorf("API endpoint не найден")
	}
	id, err := url.PathUnescape(parts[0])
	if err != nil {
		return "", "", err
	}
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	return id, action, nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code string, message string) {
	writeJSON(w, status, apiError{Error: apiErrorBody{Message: message, Code: code}})
}
