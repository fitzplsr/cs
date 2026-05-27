import { RefreshCcw } from 'lucide-react'

export function TopNav({ onOpenSync }: { onOpenSync: () => void }) {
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
      <button className="sync-button" onClick={onOpenSync} type="button">
        <RefreshCcw aria-hidden="true" size={16} />
        Синхронизировать курс
      </button>
    </header>
  )
}
