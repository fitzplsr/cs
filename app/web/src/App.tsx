import { useEffect, useMemo, useState } from 'react'
import { generateReport, loadDashboard, runTaskCheck, startTask, submitTask } from './api'
import type { DashboardView, ModuleView, TaskView } from './types'
import { ActionPane } from './components/ActionPane'
import { CourseSyncPanel } from './components/CourseSyncPanel'
import { DashboardPane } from './components/DashboardPane'
import { ModuleRail } from './components/ModuleRail'
import { TopNav } from './components/TopNav'
import './styles.css'

export default function App() {
  const [dashboard, setDashboard] = useState<DashboardView | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [selectedModuleID, setSelectedModuleID] = useState<string>('')
  const [selectedTaskID, setSelectedTaskID] = useState<string>('')
  const [syncOpen, setSyncOpen] = useState(false)
  const [actionMessage, setActionMessage] = useState<string>('')
  const [actionError, setActionError] = useState<string>('')
  const [actionBusy, setActionBusy] = useState(false)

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

  async function refreshDashboard() {
    const data = await loadDashboard()
    setDashboard(data)
    return data
  }

  async function runAction(label: string, action: () => Promise<unknown>) {
    setActionBusy(true)
    setActionError('')
    setActionMessage('')
    try {
      await action()
      await refreshDashboard()
      setActionMessage(label)
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'Не удалось выполнить действие')
    } finally {
      setActionBusy(false)
    }
  }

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
      <TopNav onOpenSync={() => setSyncOpen(true)} />
      {syncOpen && <CourseSyncPanel onClose={() => setSyncOpen(false)} />}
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
        <ActionPane
          busy={actionBusy}
          error={actionError}
          message={actionMessage}
          module={selectedModule}
          onCheck={() => selectedTask && runAction('Проверка завершена', () => runTaskCheck(selectedTask.id))}
          onReport={() => selectedModule && runAction('Отчет сформирован', () => generateReport(selectedModule.id))}
          onStart={() => selectedTask && runAction('Задача начата', () => startTask(selectedTask.id))}
          onSubmit={() => selectedTask && runAction('Подготовка PR завершена', () => submitTask(selectedTask.id))}
          task={selectedTask}
        />
      </section>
    </main>
  )
}
