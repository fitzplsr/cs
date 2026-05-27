export type DashboardView = {
  title: string
  current_module: string
  modules: ModuleView[]
  active_tasks: TaskView[]
  failed_tasks: TaskView[]
  pending_review: TaskView[]
}

export type ModuleView = {
  id: string
  title: string
  week: number
  status: string
  status_label: string
  goals: string[]
  prerequisites: string[]
  resources: ResourceView[]
  tasks: TaskView[]
  estimated_hours?: number
}

export type ResourceView = {
  title: string
  type: string
  lang: string
  url: string
}

export type TaskView = {
  id: string
  title: string
  module_id: string
  module_title: string
  status: string
  status_label: string
  difficulty: string
  workspace: string
  instructions?: string
  evidence?: string[]
  checks?: CheckView[]
  last_check_run?: string
  attempts: number
}

export type CheckView = {
  id: string
  kind: string
  cwd: string
  command: string
}

export type ActionMessage = {
  message?: string
  path?: string
  concept_path?: string
  task_path?: string
}

export type CourseSyncPreview = {
  current_branch: string
  upstream_branch: string
  changed_files: string[]
  message: string
}

export type RelatedLearningLine = {
  line: {
    id: string
    title: string
  }
  previous: LearningLineNode[]
  current: LearningLineNode
  future: LearningLineNode[]
}

export type LearningLineNode = {
  id: string
  title: string
  module_id: string
  task_ids: string[]
}
