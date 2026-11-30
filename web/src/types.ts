// Dates are "YYYY-MM-DD"; instants are RFC 3339 strings (compare them with Date.parse).
export type Todo = {
  id: number
  title: string
  notes: string
  list: 'inbox' | 'anytime' | 'someday'
  status: 'open' | 'done' | 'canceled'
  area_id: number | null
  project_id: number | null
  start_on: string | null
  due_on: string | null
  remind_at: string | null
  done_at: string | null
  trashed: boolean
  sort_order: number | null
  today_order: number | null
  checklist_total: number
  created_at: string
}

export type Action =
  | { type: 'title'; value: string }
  | { type: 'notes'; value: string }
  | { type: 'when'; kind: 'today' | 'date' | 'someday' | 'clear'; date?: string | null }
  | { type: 'remind'; time?: string | null }
  | { type: 'deadline'; date?: string | null }
  | { type: 'move'; to: 'inbox' | 'none' | 'area' | 'project'; id?: number }
  | { type: 'complete' | 'cancel' | 'reopen' | 'trash' | 'restore' }

export type Target = {
  kind: 'inbox' | 'today' | 'anytime' | 'someday' | 'area' | 'project'
  id?: number
}
