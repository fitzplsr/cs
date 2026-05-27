import { statusClass } from '../status'
import type { DashboardView, ModuleView, TaskView } from '../types'
import { LearningMaterials } from './LearningMaterials'
import { TaskDetail } from './TaskDetail'

export function DashboardPane({
  dashboard,
  module,
  task,
  onSelectTask
}: {
  dashboard: DashboardView
  module?: ModuleView
  task?: TaskView
  onSelectTask: (taskID: string) => void
}) {
  return (
    <section className="main-pane" id="panel">
      <div className="section-heading">
        <p>Текущая работа</p>
        <h1>{dashboard.title}</h1>
      </div>
      <div className="stats-grid">
        <Metric label="Текущий модуль" value={dashboard.current_module} />
        <Metric label="Активные задачи" value={String(dashboard.active_tasks.length)} />
        <Metric label="Ошибки проверок" value={String(dashboard.failed_tasks.length)} />
        <Metric label="Ожидают ревью" value={String(dashboard.pending_review.length)} />
      </div>
      {module && (
        <section className="module-summary">
          <p className="eyebrow">Неделя {module.week}</p>
          <h2>
            {module.id} {module.title}
          </h2>
          <p className={statusClass(module.status)}>{module.status_label}</p>
          <LearningMaterials module={module} />
          <div className="task-list">
            {module.tasks.map((item) => (
              <button key={item.id} onClick={() => onSelectTask(item.id)} type="button">
                <span>{item.id}</span>
                <strong>{item.title}</strong>
                <em className={statusClass(item.status)}>{item.status_label}</em>
              </button>
            ))}
          </div>
        </section>
      )}
      {task && <TaskDetail task={task} />}
    </section>
  )
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="metric">
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  )
}
