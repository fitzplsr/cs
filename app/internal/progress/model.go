package progress

const (
	ModuleLocked       = "locked"
	ModuleAvailable    = "available"
	ModuleActive       = "active"
	ModuleSubmitted    = "submitted"
	ModuleNeedsChanges = "needs_changes"
	ModuleAccepted     = "accepted"
	ModuleFailed       = "failed"
	ModuleRedo         = "redo"

	TaskTodo         = "todo"
	TaskInProgress   = "in_progress"
	TaskBlocked      = "blocked"
	TaskCheckFailed  = "check_failed"
	TaskCheckPassed  = "check_passed"
	TaskSubmitted    = "submitted"
	TaskMentorReview = "mentor_review"
	TaskAccepted     = "accepted"
	TaskRedo         = "redo"
)

type State struct {
	CourseID      string                 `yaml:"course_id"`
	Student       Student                `yaml:"student"`
	CurrentModule string                 `yaml:"current_module"`
	Modules       map[string]ModuleState `yaml:"modules"`
}

type Student struct {
	Name   string `yaml:"name"`
	GitHub string `yaml:"github"`
}

type ModuleState struct {
	Status      string               `yaml:"status"`
	StartedAt   *string              `yaml:"started_at"`
	CompletedAt *string              `yaml:"completed_at"`
	Score       *int                 `yaml:"score"`
	Tasks       map[string]TaskState `yaml:"tasks"`
}

type TaskState struct {
	Status       string  `yaml:"status"`
	Attempts     int     `yaml:"attempts"`
	LastCheckRun string  `yaml:"last_check_run"`
	MentorStatus string  `yaml:"mentor_status"`
	PRURL        *string `yaml:"pr_url"`
}
