import { CheckCircle2, FileText, GitPullRequest, Play } from 'lucide-react'
import type { ModuleView, TaskView } from '../types'

export function ActionPane({
  busy,
  error,
  message,
  task,
  module,
  onStart,
  onCheck,
  onReport,
  onSubmit
}: {
  busy: boolean
  error: string
  message: string
  task?: TaskView
  module?: ModuleView
  onStart: () => void
  onCheck: () => void
  onReport: () => void
  onSubmit: () => void
}) {
  return (
    <aside className="action-pane">
      <h2>Действия</h2>
      <button disabled={!task || busy} onClick={onStart} type="button">
        <Play aria-hidden="true" size={16} />
        Начать задачу
      </button>
      <button disabled={!task || busy} onClick={onCheck} type="button">
        <CheckCircle2 aria-hidden="true" size={16} />
        Запустить проверку
      </button>
      <button disabled={!module || busy} onClick={onReport} type="button">
        <FileText aria-hidden="true" size={16} />
        Сформировать отчет
      </button>
      <button disabled={!task || busy} onClick={onSubmit} type="button">
        <GitPullRequest aria-hidden="true" size={16} />
        Подготовить PR
      </button>
      {message && <p className="action-message">{message}</p>}
      {error && <p className="action-error">{error}</p>}
      <div className="latest-check">
        <strong>Последний результат проверки</strong>
        <span>{task?.last_check_run || 'Проверок пока нет'}</span>
      </div>
      <div className="latest-check">
        <strong>Контекст</strong>
        <span>{module ? `${module.id}: ${module.status_label}` : 'Модуль не выбран'}</span>
      </div>
    </aside>
  )
}
