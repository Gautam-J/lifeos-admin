import type { Sidebar } from './api'
import type { Todo } from './types'

// The line under a row: its project, else its area, else nothing.
export type Place = { kind: 'area' | 'project'; name: string; icon?: string | null; icon_color?: string | null }
export function placeOf(t: Todo, sb: Sidebar | undefined): Place | null {
  if (!sb) return null
  const projects = [...sb.areas.flatMap((a) => a.projects), ...sb.projects, ...sb.other_projects]
  const p = projects.find((p) => p.id === t.project_id)
  if (p) return { kind: 'project', name: p.name, icon: p.icon, icon_color: p.icon_color }
  const a = sb.areas.find((a) => a.id === t.area_id)
  return a ? { kind: 'area', name: a.name, icon: a.icon, icon_color: a.icon_color } : null
}

export type PlaceGroup = { key: string; kind: 'none' | 'area' | 'project'; id?: number; name?: string; icon?: string | null; icon_color?: string | null; todos: Todo[] }

// Anytime and Someday as in Things: the unlinked to-dos first, then each area
// in Home's order with its own to-dos and then its projects', then projects
// without an area, then any other project (done, canceled or unknown) in
// first-seen order. Rows keep their order inside a group; empty groups go.
export function groupByPlace(rows: Todo[], sb: Sidebar | undefined): PlaceGroup[] {
  const groups = new Map<string, PlaceGroup>()
  const add = (key: string, g: Omit<PlaceGroup, 'key' | 'todos'>) => groups.get(key) ?? groups.set(key, { key, ...g, todos: [] }).get(key)!
  add('none', { kind: 'none' })
  for (const a of sb?.areas ?? []) {
    add(`a:${a.id}`, { kind: 'area', id: a.id, name: a.name, icon: a.icon, icon_color: a.icon_color })
    for (const p of a.projects) add(`p:${p.id}`, { kind: 'project', id: p.id, name: p.name, icon: p.icon, icon_color: p.icon_color })
  }
  for (const p of sb?.projects ?? []) add(`p:${p.id}`, { kind: 'project', id: p.id, name: p.name, icon: p.icon, icon_color: p.icon_color })
  for (const t of rows) {
    const other = t.project_id ? sb?.other_projects.find((p) => p.id === t.project_id) : undefined
    const g = t.project_id
      ? add(`p:${t.project_id}`, { kind: 'project', id: t.project_id, name: other?.name ?? 'Project', icon: other?.icon, icon_color: other?.icon_color })
      : t.area_id
        ? add(`a:${t.area_id}`, { kind: 'area', id: t.area_id, name: 'Area' }) // an area Home no longer lists
        : add('none', { kind: 'none' })
    g.todos.push(t)
  }
  return [...groups.values()].filter((g) => g.todos.length > 0)
}

// The Complete Project confirm: the server also completes the project's repeat templates, which its page does not list.
export function completeMessage(open: number, repeating: number): string {
  const n = (k: number, what: string) => `${k} ${what}${k === 1 ? '' : 's'}`
  const left = [open && n(open, 'open to-do'), repeating && n(repeating, 'repeating to-do')].filter(Boolean)
  return `Complete the project${left.length ? ` and its ${left.join(' and ')}` : ''}?`
}
