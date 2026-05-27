import { useEffect, useMemo, useState } from 'react'
import { loadDashboard } from './api'
import { statusClass } from './status'
import type { DashboardView, ModuleView, TaskView } from './types'
import './styles.css'

export default function App() {
  const [dashboard, setDashboard] = useState<DashboardView | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [selectedModuleID, setSelectedModuleID] = useState<string>('')
  const [selectedTaskID, setSelectedTaskID] = useState<string>('')

  useEffect(() => {
    loadDashboard()
      .then((data) => {
        setDashboard(data)
        const current = data.modules.find((module) => module.id === data.current_module) || data.modules[0]
        setSelectedModuleID(current?.id || '')
        setSelectedTaskID(current?.tasks[0]?.id || '')
      })
      .catch((err: Error) => setError(err.message || 'Не удалось загрузить панель'))
  }, [])

  const selectedModule = useMemo(
    () => dashboard?.modules.find((module) => module.id === selectedModuleID) || dashboard?.modules[0],
    [dashboard, selectedModuleID]
  )
  const selectedTask = useMemo(
    () => selectedModule?.tasks.find((task) => task.id === selectedTaskID) || selectedModule?.tasks[0],
    [selectedModule, selectedTaskID]
  )

  if (error) {
    return (
      <main className="app-shell">
        <section className="empty-state">
          <h1>Не удалось загрузить панель</h1>
          <p>{error}</p>
        </section>
      </main>
    )
  }

  if (!dashboard) {
    return (
      <main className="app-shell">
        <section className="empty-state">Загружаем курс...</section>
      </main>
    )
  }

  return (
    <main className="app-shell">
      <TopNav />
      <section className="workbench">
        <ModuleRail
          modules={dashboard.modules}
          selectedModuleID={selectedModule?.id || ''}
          onSelect={(module) => {
            setSelectedModuleID(module.id)
            setSelectedTaskID(module.tasks[0]?.id || '')
          }}
        />
        <DashboardPane dashboard={dashboard} module={selectedModule} task={selectedTask} onSelectTask={setSelectedTaskID} />
        <ActionPane task={selectedTask} module={selectedModule} />
      </section>
    </main>
  )
}

function TopNav() {
  return (
    <header className="top-nav">
      <div>
        <strong>CS Tracker</strong>
        <span>Локальная учебная платформа</span>
      </div>
      <nav aria-label="Основная навигация">
        <a href="#panel">Панель</a>
        <a href="#modules">Модули</a>
        <a href="#reports">Отчеты</a>
        <a href="#reviews">Ревью</a>
      </nav>
    </header>
  )
}

function ModuleRail({
  modules,
  selectedModuleID,
  onSelect
}: {
  modules: ModuleView[]
  selectedModuleID: string
  onSelect: (module: ModuleView) => void
}) {
  return (
    <aside className="module-rail" id="modules">
      <h2>Список модулей</h2>
      <div className="module-list">
        {modules.map((module) => (
          <button
            className={module.id === selectedModuleID ? 'module-button selected' : 'module-button'}
            key={module.id}
            onClick={() => onSelect(module)}
            type="button"
          >
            <span>{module.id}</span>
            <strong>{module.title}</strong>
            <em className={statusClass(module.status)}>{module.status_label}</em>
          </button>
        ))}
      </div>
    </aside>
  )
}

function DashboardPane({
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
      {task && (
        <section className="task-detail">
          <p className="eyebrow">Выбранная задача</p>
          <h2>
            {task.id} {task.title}
          </h2>
          <p>Workspace: {task.workspace}</p>
          <p>Попытки: {task.attempts}</p>
        </section>
      )}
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

function ActionPane({ task, module }: { task?: TaskView; module?: ModuleView }) {
  return (
    <aside className="action-pane">
      <h2>Действия</h2>
      <button type="button">Начать задачу</button>
      <button type="button">Запустить проверку</button>
      <button type="button">Сформировать отчет</button>
      <button type="button">Подготовить PR</button>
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
