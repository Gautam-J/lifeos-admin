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
  due_handled?: string | null // the due_on a When was picked under
  remind_at: string | null
  done_at: string | null
  trashed: boolean
  sort_order: number | null
  today_order: number | null
  repeat_of?: number | null
  repeat?: Repeat | null // templates only
  checklist_total: number
  created_at: string
  urgent?: boolean | null // null: not set, never "not urgent"
  important?: boolean | null
  quadrant?: Quadrant | null // generated from both flags; null: unsorted
  seen_on?: string | null // the day the person last saw it (migration 00014)
}

export type Quadrant = 'do_first' | 'schedule' | 'delegate' | 'delete'

// Weekdays: 0 = Sunday … 6. month_day -1 = the last day; nth -1 = the last weekday.
export type RepeatRule = {
  unit: 'day' | 'week' | 'month' | 'year'
  every: number
  weekdays?: number[]
  month_day?: number
  nth?: number
  month?: number
}

export type Repeat = RepeatRule & {
  next_on: string
  remind_time: string | null // "HH:MM" in IST
  paused: boolean
  next_dates: string[]
}

export type RepeatInput = { rule: RepeatRule; next_on: string; remind_time: string | null }
export type RepeatActionType = 'pause' | 'resume' | 'stop' | 'next_copy'

export type Action =
  | { type: 'title'; value: string }
  | { type: 'notes'; value: string }
  | { type: 'when'; kind: 'today' | 'date' | 'someday' | 'clear'; date?: string | null }
  | { type: 'remind'; time?: string | null }
  | { type: 'deadline'; date?: string | null }
  | { type: 'move'; to: 'inbox' | 'none' | 'area' | 'project'; id?: number }
  | { type: 'flags'; urgent?: boolean | null; important?: boolean | null } // an absent key keeps that flag
  | { type: 'seen' }
  | { type: 'complete' | 'cancel' | 'reopen' | 'trash' | 'restore' }

export type Target = {
  kind: 'inbox' | 'today' | 'anytime' | 'someday' | 'area' | 'project'
  id?: number
}
