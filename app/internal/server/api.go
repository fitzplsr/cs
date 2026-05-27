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
	"cs-progress-tracker/app/internal/gitops"
	"cs-progress-tracker/app/internal/learner"
	"cs-progress-tracker/app/internal/progress"
	"cs-progress-tracker/app/internal/vault"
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
	mux.HandleFunc("/api/learning-lines", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Метод не поддерживается")
			return
		}
		taskID := r.URL.Query().Get("task_id")
		lines, err := course.LoadLearningLines(root)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"related": lines.RelatedToTask(taskID)})
	})
	mux.HandleFunc("/api/git/course-sync", func(w http.ResponseWriter, r *http.Request) {
		handleCourseSyncAPI(root, w, r)
	})
	mux.HandleFunc("/api/lessons/", func(w http.ResponseWriter, r *http.Request) {
		handleLessonAPI(root, w, r)
	})
	mux.HandleFunc("/api/quizzes/", func(w http.ResponseWriter, r *http.Request) {
		handleQuizAPI(root, w, r)
	})
	mux.HandleFunc("/api/tasks/", func(w http.ResponseWriter, r *http.Request) {
		handleTaskAPI(root, w, r)
	})
	mux.HandleFunc("/api/modules/", func(w http.ResponseWriter, r *http.Request) {
		handleModuleAPI(root, w, r)
	})
	return mux
}

func handleLessonAPI(root string, w http.ResponseWriter, r *http.Request) {
	lessonID, action, err := parseActionPath(r.URL.Path, "/api/lessons/")
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Метод не поддерживается")
		return
	}
	if action != "" {
		writeError(w, http.StatusNotFound, "not_found", "API endpoint не найден")
		return
	}
	manifest, _, err := loadCourseState(root)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
		return
	}
	lesson, module, ok := manifest.LessonByID(lessonID)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf("Урок %s не найден", lessonID))
		return
	}
	content, err := course.LoadLessonContent(root, lesson)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, LessonContentView{
		ID:       lesson.ID,
		ModuleID: module.ID,
		Title:    lesson.Title,
		Content:  content,
	})
}

func handleQuizAPI(root string, w http.ResponseWriter, r *http.Request) {
	quizID, action, err := parseActionPath(r.URL.Path, "/api/quizzes/")
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	manifest, _, err := loadCourseState(root)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
		return
	}
	ref, module, ok := manifest.QuizRefByID(quizID)
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", fmt.Sprintf("Тест %s не найден", quizID))
		return
	}
	quiz, err := course.LoadQuiz(root, ref)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "load_failed", err.Error())
		return
	}
	if quiz.ModuleID == "" {
		quiz.ModuleID = module.ID
	}
	switch {
	case r.Method == http.MethodGet && action == "":
		writeJSON(w, http.StatusOK, course.PublicQuiz(quiz))
	case r.Method == http.MethodPost && action == "submit":
		var submission course.QuizSubmission
		if err := decodeJSON(r, &submission); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		if submission.Answers == nil {
			submission.Answers = map[string]string{}
		}
		result := course.EvaluateQuiz(quiz, submission)
		if _, err := course.SaveQuizResult(root, result); err != nil {
			writeError(w, http.StatusInternalServerError, "save_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, result)
	default:
		writeError(w, http.StatusNotFound, "not_found", "API endpoint не найден")
	}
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
	case r.Method == http.MethodPost && action == "submit":
		handleTaskSubmit(root, manifest, state, task, w)
	case r.Method == http.MethodPost && action == "comments":
		var input struct {
			Text string `json:"text"`
		}
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		path, err := vault.AppendTaskComment(root, task, input.Text)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "comment_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Комментарий добавлен", "path": path})
	case r.Method == http.MethodPost && action == "sources":
		var input vault.SourceInput
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		path, err := vault.AppendTaskSource(root, task, input)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "source_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Источник добавлен", "path": path})
	case r.Method == http.MethodPost && action == "weak-topics":
		var input struct {
			Title string `json:"title"`
			Topic string `json:"topic"`
		}
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		topic := input.Topic
		if strings.TrimSpace(topic) == "" {
			topic = "weak-topic"
		}
		conceptPath, err := vault.CreateConceptNote(root, input.Title, topic)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "weak_topic_failed", err.Error())
			return
		}
		taskPath, err := vault.AppendTaskRelatedTopic(root, task, input.Title)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "weak_topic_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Слабая тема добавлена", "concept_path": conceptPath, "task_path": taskPath})
	default:
		writeError(w, http.StatusNotFound, "not_found", "API endpoint не найден")
	}
}

func handleTaskSubmit(root string, manifest *course.Manifest, state *progress.State, task course.Task, w http.ResponseWriter) {
	taskState := state.Modules[task.ModuleID].Tasks[task.ID]
	if taskState.Status != progress.TaskCheckPassed {
		writeError(w, http.StatusConflict, "invalid_state", "Проверки задачи еще не пройдены")
		return
	}
	client := gitops.Client{Root: root}
	if out, err := client.RunGit("add", "course", "workspace", "vault", "progress"); err != nil {
		writeError(w, http.StatusInternalServerError, "git_add_failed", fmt.Sprintf("git add failed: %v\n%s", err, out))
		return
	}
	if out, err := client.RunGit("commit", "-m", task.ID+" submission"); err != nil {
		writeError(w, http.StatusConflict, "git_commit_failed", fmt.Sprintf("Не удалось создать commit: %v\n%s", err, out))
		return
	}
	branchBytes, err := client.RunGit("branch", "--show-current")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "git_branch_failed", fmt.Sprintf("git branch failed: %v\n%s", err, branchBytes))
		return
	}
	branch := strings.TrimSpace(string(branchBytes))
	base := manifest.Settings.DefaultBranch
	if base == "" {
		base = "main"
	}
	manual := gitops.ManualPRCommands(branch, base, task.ID)
	if out, err := client.RunGit("push", "-u", "origin", branch); err != nil {
		writeJSON(w, http.StatusOK, map[string]string{"message": "Нужна ручная отправка PR", "manual_commands": manual, "details": string(out)})
		return
	}
	if client.HasGH() {
		out, err := client.RunGH("pr", "create", "--base", base, "--head", branch, "--title", task.ID, "--body", "Course task submission")
		if err != nil {
			writeError(w, http.StatusConflict, "gh_pr_failed", fmt.Sprintf("gh pr create failed: %v\n%s", err, out))
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "PR создан", "output": string(out)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "gh не найден. Выполни команды вручную", "manual_commands": manual})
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

func handleCourseSyncAPI(root string, w http.ResponseWriter, r *http.Request) {
	upstreamBranch := r.URL.Query().Get("upstream_branch")
	switch r.Method {
	case http.MethodGet:
		preview, err := gitops.PreviewCourseSync(root, upstreamBranch)
		if err != nil {
			writeError(w, http.StatusConflict, "sync_unavailable", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, preview)
	case http.MethodPost:
		var input struct {
			Confirm        bool   `json:"confirm"`
			UpstreamBranch string `json:"upstream_branch"`
		}
		if err := decodeJSON(r, &input); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		if !input.Confirm {
			writeError(w, http.StatusBadRequest, "confirmation_required", "Нужно подтвердить синхронизацию курса")
			return
		}
		if input.UpstreamBranch != "" {
			upstreamBranch = input.UpstreamBranch
		}
		preview, err := gitops.ApplyCourseSync(root, upstreamBranch)
		if err != nil {
			writeError(w, http.StatusConflict, "sync_failed", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, preview)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Метод не поддерживается")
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

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		return fmt.Errorf("некорректный JSON: %w", err)
	}
	return nil
}

func writeError(w http.ResponseWriter, status int, code string, message string) {
	writeJSON(w, status, apiError{Error: apiErrorBody{Message: message, Code: code}})
}
