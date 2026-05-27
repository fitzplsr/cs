import { useState } from 'react'
import { addTaskComment, addTaskSource } from '../api'
import type { TaskView } from '../types'

const tabs = ['Обзор', 'Заметки', 'Комментарии', 'Источники', 'Связанные темы'] as const
type TaskTab = (typeof tabs)[number]

export function TaskDetail({ task }: { task: TaskView }) {
  const [activeTab, setActiveTab] = useState<TaskTab>('Обзор')
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  return (
    <section className="task-detail">
      <p className="eyebrow">Выбранная задача</p>
      <h2>
        {task.id} {task.title}
      </h2>
      <div className="tabs" role="tablist" aria-label="Контекст задачи">
        {tabs.map((tab) => (
          <button
            aria-selected={activeTab === tab}
            className={activeTab === tab ? 'tab active' : 'tab'}
            key={tab}
            onClick={() => setActiveTab(tab)}
            role="tab"
            type="button"
          >
            {tab}
          </button>
        ))}
      </div>
      <div className="tab-panel">{renderTab(activeTab, task, setMessage, setError)}</div>
      {message && <p className="action-message">{message}</p>}
      {error && <p className="action-error">{error}</p>}
    </section>
  )
}

function renderTab(
  tab: TaskTab,
  task: TaskView,
  setMessage: (message: string) => void,
  setError: (message: string) => void
) {
  switch (tab) {
    case 'Комментарии':
      return <CommentForm task={task} setError={setError} setMessage={setMessage} />
    case 'Источники':
      return <SourceForm task={task} setError={setError} setMessage={setMessage} />
    case 'Связанные темы':
      return (
        <div className="learning-line">
          <strong>Линия темы</strong>
          <p>Связанные темы будут показаны как «Раньше», «Сейчас» и «Позже».</p>
          <button type="button">Пометить как слабую тему</button>
        </div>
      )
    case 'Заметки':
      return (
        <div>
          <p>Заметка задачи хранится в Obsidian vault и остается читаемой без приложения.</p>
          <code>vault/02_Tasks/{task.id} {task.title}.md</code>
        </div>
      )
    default:
      return (
        <div>
          <p>Workspace: {task.workspace}</p>
          <p>Попытки: {task.attempts}</p>
          {task.instructions && <p>{task.instructions}</p>}
        </div>
      )
  }
}

function CommentForm({
  task,
  setMessage,
  setError
}: {
  task: TaskView
  setMessage: (message: string) => void
  setError: (message: string) => void
}) {
  const [text, setText] = useState('')
  return (
    <form className="context-form">
      <label>
        Комментарий к выполнению
        <textarea onChange={(event) => setText(event.target.value)} placeholder="Новый комментарий к задаче" rows={4} value={text} />
      </label>
      <button
        onClick={async () => {
          try {
            const result = await addTaskComment(task.id, text)
            setMessage(result.message || 'Комментарий добавлен')
            setError('')
            setText('')
          } catch (err) {
            setError(err instanceof Error ? err.message : 'Не удалось добавить комментарий')
          }
        }}
        type="button"
      >
        Добавить комментарий
      </button>
    </form>
  )
}

function SourceForm({
  task,
  setMessage,
  setError
}: {
  task: TaskView
  setMessage: (message: string) => void
  setError: (message: string) => void
}) {
  const [title, setTitle] = useState('')
  const [url, setURL] = useState('')
  const [note, setNote] = useState('')
  return (
    <form className="context-form">
      <label>
        Название источника
        <input onChange={(event) => setTitle(event.target.value)} placeholder="Например: Pro Git" value={title} />
      </label>
      <label>
        URL или путь
        <input onChange={(event) => setURL(event.target.value)} placeholder="https://..." value={url} />
      </label>
      <label>
        Комментарий
        <input onChange={(event) => setNote(event.target.value)} placeholder="Зачем нужен этот источник" value={note} />
      </label>
      <button
        onClick={async () => {
          try {
            const result = await addTaskSource(task.id, title, url, note)
            setMessage(result.message || 'Источник добавлен')
            setError('')
            setTitle('')
            setURL('')
            setNote('')
          } catch (err) {
            setError(err instanceof Error ? err.message : 'Не удалось добавить источник')
          }
        }}
        type="button"
      >
        Добавить источник
      </button>
    </form>
  )
}
