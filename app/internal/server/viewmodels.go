package server

import (
	"cs-progress-tracker/app/internal/course"
	"cs-progress-tracker/app/internal/progress"
)

type DashboardView struct {
	Title         string       `json:"title"`
	CurrentModule string       `json:"current_module"`
	Modules       []ModuleView `json:"modules"`
	ActiveTasks   []TaskView   `json:"active_tasks"`
	FailedTasks   []TaskView   `json:"failed_tasks"`
	PendingReview []TaskView   `json:"pending_review"`
}

type ModuleView struct {
	ID             string         `json:"id"`
	Title          string         `json:"title"`
	Week           int            `json:"week"`
	Status         string         `json:"status"`
	StatusLabel    string         `json:"status_label"`
	Goals          []string       `json:"goals"`
	Prerequisites  []string       `json:"prerequisites"`
	Lessons        []LessonView   `json:"lessons"`
	Quizzes        []QuizView     `json:"quizzes"`
	Resources      []ResourceView `json:"resources"`
	Tasks          []TaskView     `json:"tasks"`
	EstimatedHours int            `json:"estimated_hours"`
}

type LessonView struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Path             string `json:"path"`
	EstimatedMinutes int    `json:"estimated_minutes"`
}

type LessonContentView struct {
	ID       string `json:"id"`
	ModuleID string `json:"module_id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}

type QuizView struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Path         string `json:"path"`
	PassingScore int    `json:"passing_score"`
}

type ResourceView struct {
	Title string `json:"title"`
	Type  string `json:"type"`
	Lang  string `json:"lang"`
	URL   string `json:"url"`
}

type TaskView struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	ModuleID     string      `json:"module_id"`
	ModuleTitle  string      `json:"module_title"`
	Status       string      `json:"status"`
	StatusLabel  string      `json:"status_label"`
	Difficulty   string      `json:"difficulty"`
	Workspace    string      `json:"workspace"`
	Instructions string      `json:"instructions,omitempty"`
	Evidence     []string    `json:"evidence,omitempty"`
	Checks       []CheckView `json:"checks,omitempty"`
	LastCheckRun string      `json:"last_check_run,omitempty"`
	Attempts     int         `json:"attempts"`
}

type CheckView struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	CWD     string `json:"cwd"`
	Command string `json:"command"`
}

func buildDashboardView(manifest *course.Manifest, state *progress.State) DashboardView {
	view := DashboardView{
		Title:         "Панель курса",
		CurrentModule: state.CurrentModule,
		Modules:       make([]ModuleView, 0, len(manifest.Modules)),
		ActiveTasks:   []TaskView{},
		FailedTasks:   []TaskView{},
		PendingReview: []TaskView{},
	}
	for _, module := range manifest.Modules {
		moduleView := buildModuleView(module, state.Modules[module.ID])
		view.Modules = append(view.Modules, moduleView)
		for _, task := range moduleView.Tasks {
			switch task.Status {
			case progress.TaskInProgress:
				view.ActiveTasks = append(view.ActiveTasks, task)
			case progress.TaskCheckFailed:
				view.FailedTasks = append(view.FailedTasks, task)
			case progress.TaskMentorReview:
				view.PendingReview = append(view.PendingReview, task)
			}
		}
	}
	return view
}

func buildModuleView(module course.Module, moduleState progress.ModuleState) ModuleView {
	view := ModuleView{
		ID:             module.ID,
		Title:          module.Title,
		Week:           module.Week,
		Status:         moduleState.Status,
		StatusLabel:    moduleStatusLabel(moduleState.Status),
		Goals:          module.Goals,
		Prerequisites:  module.Prerequisites,
		EstimatedHours: module.EstimatedHours,
	}
	for _, lesson := range module.Lessons {
		view.Lessons = append(view.Lessons, LessonView{
			ID:               lesson.ID,
			Title:            lesson.Title,
			Path:             lesson.Path,
			EstimatedMinutes: lesson.EstimatedMinutes,
		})
	}
	for _, quiz := range module.Quizzes {
		view.Quizzes = append(view.Quizzes, QuizView{
			ID:           quiz.ID,
			Title:        quiz.Title,
			Path:         quiz.Path,
			PassingScore: quiz.PassingScore,
		})
	}
	for _, resource := range module.Resources {
		view.Resources = append(view.Resources, ResourceView{
			Title: resource.Title,
			Type:  resource.Type,
			Lang:  resource.Lang,
			URL:   resource.URL,
		})
	}
	for _, task := range module.Tasks {
		view.Tasks = append(view.Tasks, buildTaskView(task, moduleState.Tasks[task.ID]))
	}
	return view
}

func buildTaskView(task course.Task, taskState progress.TaskState) TaskView {
	view := TaskView{
		ID:           task.ID,
		Title:        task.Title,
		ModuleID:     task.ModuleID,
		ModuleTitle:  task.ModuleTitle,
		Status:       taskState.Status,
		StatusLabel:  taskStatusLabel(taskState.Status),
		Difficulty:   task.Difficulty,
		Workspace:    task.Workspace,
		Instructions: task.Instructions,
		LastCheckRun: taskState.LastCheckRun,
		Attempts:     taskState.Attempts,
	}
	for _, evidence := range task.Evidence {
		view.Evidence = append(view.Evidence, evidence.Path)
	}
	for _, check := range task.Checks {
		view.Checks = append(view.Checks, CheckView{
			ID:      check.ID,
			Kind:    check.Kind,
			CWD:     check.CWD,
			Command: check.Command,
		})
	}
	return view
}

func moduleStatusLabel(status string) string {
	switch status {
	case progress.ModuleLocked:
		return "заблокирован"
	case progress.ModuleAvailable:
		return "доступен"
	case progress.ModuleActive:
		return "активен"
	case progress.ModuleSubmitted:
		return "отправлен"
	case progress.ModuleNeedsChanges:
		return "нужны правки"
	case progress.ModuleAccepted:
		return "принят"
	case progress.ModuleFailed:
		return "не зачтен"
	case progress.ModuleRedo:
		return "переделать"
	default:
		if status == "" {
			return "неизвестно"
		}
		return status
	}
}

func taskStatusLabel(status string) string {
	switch status {
	case progress.TaskTodo:
		return "к выполнению"
	case progress.TaskInProgress:
		return "в работе"
	case progress.TaskBlocked:
		return "заблокирована"
	case progress.TaskCheckFailed:
		return "проверка не прошла"
	case progress.TaskCheckPassed:
		return "проверка пройдена"
	case progress.TaskSubmitted:
		return "отправлена"
	case progress.TaskMentorReview:
		return "ожидает ревью"
	case progress.TaskAccepted:
		return "принята"
	case progress.TaskRedo:
		return "переделать"
	default:
		if status == "" {
			return "неизвестно"
		}
		return status
	}
}
