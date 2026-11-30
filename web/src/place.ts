import type { Sidebar } from './api'
import type { Todo } from './types'

// The line under a row: its project's name, else its area's, else nothing.
export function placeOf(t: Todo, sb: Sidebar | undefined): string | null {
  if (!sb) return null
  const projects = [...sb.areas.flatMap((a) => a.projects), ...sb.projects, ...sb.other_projects]
  return projects.find((p) => p.id === t.project_id)?.name ?? sb.areas.find((a) => a.id === t.area_id)?.name ?? null
}
