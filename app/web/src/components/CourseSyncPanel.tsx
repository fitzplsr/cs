import { useState } from 'react'
import { applyCourseSync, previewCourseSync } from '../api'
import type { CourseSyncPreview } from '../types'

export function CourseSyncPanel({ onClose }: { onClose: () => void }) {
  const [preview, setPreview] = useState<CourseSyncPreview | null>(null)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  return (
    <section className="sync-panel" aria-label="Синхронизация курса">
      <div>
        <p className="eyebrow">Git workflow</p>
        <h2>Предпросмотр синхронизации</h2>
        <p>Перед применением будет показано, какие файлы курса и приложения изменятся в student branch.</p>
        {preview && (
          <div className="sync-preview">
            <p>
              Ветка: {preview.current_branch}; upstream: {preview.upstream_branch}
            </p>
            <ul>
              {preview.changed_files.length === 0 ? <li>Нет изменений для синхронизации</li> : preview.changed_files.map((file) => <li key={file}>{file}</li>)}
            </ul>
          </div>
        )}
        {message && <p className="action-message">{message}</p>}
        {error && <p className="action-error">{error}</p>}
      </div>
      <div className="sync-actions">
        <button
          onClick={async () => {
            try {
              const result = await previewCourseSync()
              setPreview(result)
              setMessage(result.message)
              setError('')
            } catch (err) {
              setError(err instanceof Error ? err.message : 'Не удалось получить предпросмотр')
            }
          }}
          type="button"
        >
          Показать предпросмотр
        </button>
        <button
          onClick={async () => {
            try {
              const result = await applyCourseSync()
              setPreview(result)
              setMessage(result.message)
              setError('')
            } catch (err) {
              setError(err instanceof Error ? err.message : 'Не удалось синхронизировать курс')
            }
          }}
          type="button"
        >
          Применить sync
        </button>
        <button onClick={onClose} type="button">Закрыть</button>
      </div>
    </section>
  )
}
