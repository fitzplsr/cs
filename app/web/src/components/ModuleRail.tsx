import { statusClass } from '../status'
import type { ModuleView } from '../types'

export function ModuleRail({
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
