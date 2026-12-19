import type { Action, Quadrant, RepeatActionType, RepeatInput, Target, Todo } from './types'

// The shapes of internal/web/api.go.
export type Project = { id: number; name: string; area_id: number | null; status: string; icon: string | null; icon_color: string | null }
export type Area = { id: number; name: string; icon: string | null; icon_color: string | null; projects: Project[] }
export type Sidebar = { areas: Area[]; projects: Project[]; other_projects: Project[]; today: number; inbox: number; unsorted?: number; done_today?: number }
export type Matrix = { tiles: Record<Quadrant, { count: number; oldest: string | null }>; unsorted: number }
export type ProjectPage = { project: Project; todos: Todo[]; repeating?: number } // repeating: the project page only
export type AreaPage = { area: Area; todos: Todo[]; projects: ProjectPage[] }
export type ChecklistItem = { id: number; todo_id: number; title: string; done: boolean; sort_order: number }
export type ListName = 'inbox' | 'today' | 'upcoming' | 'anytime' | 'someday' | 'logbook' | 'trash' | 'repeating'
// A list the server has besides the screens of ListName: the Sort queue and the four quadrants.
export type ListKey = ListName | 'sort' | Quadrant

// status 0: the request did not reach the server.
export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

// A request gives up after 15 s (also while it reads the answer): a hung
// one would hold the refetches, which wait for every pending mutation.
async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const abort = new AbortController()
  const timer = setTimeout(() => abort.abort(), 15_000)
  try {
    let res: Response
    try {
      res = await fetch(path, {
        method,
        headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
        body: body === undefined ? undefined : JSON.stringify(body),
        signal: abort.signal,
      })
    } catch {
      throw new ApiError(0, abort.signal.aborted ? 'timed out' : 'network error')
    }
    if (!res.ok) {
      const data = await res.json().catch(() => null) // Access answers in plain text
      throw new ApiError(res.status, data?.error ?? (res.statusText || `HTTP ${res.status}`))
    }
    if (res.status === 204) return undefined as T
    try {
      return await res.json()
    } catch {
      if (abort.signal.aborted) throw new ApiError(0, 'timed out')
      throw new ApiError(res.status, 'the answer is not JSON') // e.g. a login page after a redirect
    }
  } finally {
    clearTimeout(timer)
  }
}

const q = encodeURIComponent

export const getSidebar = () => call<Sidebar>('GET', '/api/sidebar')
export const getMatrix = () => call<Matrix>('GET', '/api/matrix')
export const getList = async (name: ListKey, offset = 0) =>
  (await call<{ todos: Todo[] }>('GET', `/api/lists/${name}${offset ? `?offset=${offset}` : ''}`)).todos
export const getArea = (id: number) => call<AreaPage>('GET', `/api/areas/${id}`)
export const getProject = (id: number) => call<ProjectPage>('GET', `/api/projects/${id}`)
export const getTodo = (id: number) => call<{ todo: Todo; checklist: ChecklistItem[] }>('GET', `/api/todos/${id}`)
export const search = async (text: string) => (await call<{ todos: Todo[] }>('GET', `/api/search?q=${q(text)}`)).todos
export const createTodo = async (title: string, notes: string, target: Target) =>
  (await call<{ todo: Todo }>('POST', '/api/todos', { title, notes, target })).todo
export const act = async (id: number, action: Action) => (await call<{ todo: Todo }>('POST', `/api/todos/${id}/actions`, action)).todo
export const setRepeat = async (id: number, input: RepeatInput) =>
  (await call<{ todo: Todo }>('PUT', `/api/todos/${id}/repeat`, input)).todo
export const repeatAction = async (id: number, type: RepeatActionType) =>
  (await call<{ todo: Todo }>('POST', `/api/todos/${id}/repeat/actions`, { type })).todo
export const bulk = async (ids: number[], action: Action) =>
  (await call<{ todos: Todo[] }>('POST', '/api/todos/bulk', { ids, action })).todos
export const addChecklistItem = async (todoId: number, title: string) =>
  (await call<{ item: ChecklistItem }>('POST', `/api/todos/${todoId}/checklist`, { title })).item
export const setChecklistItem = async (id: number, patch: { title?: string; done?: boolean }) =>
  (await call<{ item: ChecklistItem }>('PATCH', `/api/checklist/${id}`, patch)).item
export const deleteChecklistItem = (id: number) => call<void>('DELETE', `/api/checklist/${id}`)
export type ReorderKind = 'todos' | 'today' | 'checklist' | 'areas' | 'projects'
export const reorder = (kind: ReorderKind, ids: number[]) => call<void>('POST', '/api/reorder', { kind, ids })
export type PlaceAction =
  | { type: 'rename'; value: string }
  | { type: 'move'; area_id: number | null }
  | { type: 'complete' | 'trash' }
  | { type: 'icon'; icon: string | null; color: string | null }
export const createArea = async (name: string) => (await call<{ area: Area }>('POST', '/api/areas', { name })).area
export const actArea = async (id: number, action: PlaceAction) =>
  (await call<{ area: Area }>('POST', `/api/areas/${id}/actions`, action)).area
export const createProject = async (name: string, areaId: number | null) =>
  (await call<{ project: Project }>('POST', '/api/projects', { name, area_id: areaId })).project
export const actProject = async (id: number, action: PlaceAction) =>
  (await call<{ project: Project }>('POST', `/api/projects/${id}/actions`, action)).project

// The habit tracker (internal/habits). Days are IST dates, "YYYY-MM-DD".
export type HabitStatus = 'done' | 'skipped'
export type Habit = {
  id: number
  name: string
  active: boolean // false: archived
  created_at: string
  today: HabitStatus | null
  streak: number
  best: number
  total: number
  last_done: string | null
  recent: (HabitStatus | '')[] // the last 7 days, oldest first
}
export type HabitDay = { on: string; status: HabitStatus }
export type HabitsOverview = { today: string; habits: Habit[] }
export type HabitDetail = { today: string; habit: Habit; days: HabitDay[] } // days: newest first
export type HabitAction = { type: 'rename'; value: string } | { type: 'archive' | 'restore' }
export const getHabits = () => call<HabitsOverview>('GET', '/api/habits')
export const getHabit = (id: number) => call<HabitDetail>('GET', `/api/habits/${id}`)
export const createHabit = async (name: string) => (await call<{ habit: Habit }>('POST', '/api/habits', { name })).habit
export const actHabit = async (id: number, action: HabitAction) =>
  (await call<{ habit: Habit }>('POST', `/api/habits/${id}/actions`, action)).habit
// status null clears the day.
export const setHabitDay = async (id: number, day: string, status: HabitStatus | null) =>
  (await (status ? call<{ habit: Habit }>('PUT', `/api/habits/${id}/days/${day}`, { status }) : call<{ habit: Habit }>('DELETE', `/api/habits/${id}/days/${day}`))).habit
