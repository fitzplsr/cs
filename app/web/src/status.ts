export function statusClass(status: string): string {
  switch (status) {
    case 'active':
    case 'in_progress':
      return 'status status-active'
    case 'available':
    case 'check_passed':
    case 'accepted':
      return 'status status-ok'
    case 'check_failed':
    case 'failed':
    case 'redo':
      return 'status status-bad'
    case 'mentor_review':
    case 'submitted':
    case 'needs_changes':
      return 'status status-warn'
    default:
      return 'status'
  }
}
