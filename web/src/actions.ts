import { quadrantOf } from './quadrants'
import type { Action, Todo } from './types'

const IST_OFFSET_MS = 5.5 * 3600 * 1000 // Asia/Kolkata has no daylight saving

// The date of now in Asia/Kolkata, as "YYYY-MM-DD".
export const today = (now: Date): string => new Date(now.getTime() + IST_OFFSET_MS).toISOString().slice(0, 10)

function dateArg(d: string | null | undefined): string {
  if (typeof d !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(d) || new Date(`${d}T00:00:00Z`).toISOString().slice(0, 10) !== d) {
    throw new Error(`invalid date ${String(d)}`)
  }
  return d
}

// Returns a new to-do; throws on an invalid action. It reads no clock: now is the only time input.
// A new start_on clears today_order; a new start_on or due_on means the
// person picked the day, so saw it (the Go twin does the same).
export function applyAction(t: Todo, a: Action, now: Date): Todo {
  const r = apply(t, a, now)
  const seen = r.start_on === t.start_on && r.due_on === t.due_on ? r : { ...r, seen_on: today(now) }
  return r.start_on === t.start_on ? seen : { ...seen, today_order: null }
}

function apply(t: Todo, a: Action, now: Date): Todo {
  switch (a.type) {
    case 'title': {
      // Same set as the Go twin: JS white space (incl. U+FEFF) and U+0085.
      const title = typeof a.value === 'string' ? a.value.replace(/^[\s\u0085]+|[\s\u0085]+$/g, '') : ''
      if (title === '') throw new Error('invalid title')
      return { ...t, title }
    }
    case 'notes':
      if (typeof a.value !== 'string') throw new Error('invalid notes')
      return { ...t, notes: a.value }
    case 'when': {
      const r = when(t, a, now)
      // A picked When ends the deadline's pull into Today (the Go twin does the same).
      return r.due_on && r.due_on <= today(now) ? { ...r, due_handled: r.due_on } : r
    }
    case 'remind': {
      if (a.time == null) return { ...t, remind_at: null }
      if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(a.time)) throw new Error(`invalid time ${a.time}`)
      const t0 = today(now)
      const day = t.start_on && t.start_on > t0 ? t.start_on : t0 // an overdue to-do's reminder goes on today
      const at = new Date(`${day}T${a.time}:00+05:30`).toISOString()
      return { ...t, remind_at: at, start_on: day, list: 'anytime' }
    }
    case 'deadline': {
      const due = a.date == null ? null : dateArg(a.date)
      return due === t.due_on ? t : { ...t, due_on: due, ...(t.due_handled != null && { due_handled: null }) } // a new deadline is not handled yet
    }
    case 'move':
      switch (a.to) {
        case 'inbox':
          return { ...t, area_id: null, project_id: null, list: 'inbox', start_on: null, remind_at: null }
        case 'none':
          return { ...t, area_id: null, project_id: null }
        case 'area':
        case 'project': {
          if (!(typeof a.id === 'number' && a.id > 0)) throw new Error(`move to ${a.to} needs an id`)
          return {
            ...t,
            area_id: a.to === 'area' ? a.id : null,
            project_id: a.to === 'project' ? a.id : null,
            list: t.list === 'inbox' ? 'anytime' : t.list,
          }
        }
        default:
          throw new Error('invalid move target')
      }
    case 'complete':
    case 'cancel': {
      const status = a.type === 'complete' ? 'done' : 'canceled'
      // Already so: keep the original done_at.
      return t.status === status && t.done_at !== null ? t : { ...t, status, done_at: now.toISOString() }
    }
    case 'reopen':
      return { ...t, status: 'open', done_at: null }
    case 'flags': {
      if (!('urgent' in a) && !('important' in a)) throw new Error('flags needs urgent or important')
      const r = { ...t, ...('urgent' in a && { urgent: a.urgent ?? null }), ...('important' in a && { important: a.important ?? null }) }
      const quadrant = quadrantOf(r.urgent, r.important)
      return { ...r, quadrant, list: quadrant && r.list === 'inbox' ? 'anytime' : r.list } // a sorted to-do leaves the Inbox
    }
    case 'seen':
      return { ...t, seen_on: today(now) }
    case 'trash':
      return { ...t, trashed: true }
    case 'restore':
      return { ...t, trashed: false }
    default:
      throw new Error('invalid action type')
  }
}


function when(t: Todo, a: Extract<Action, { type: 'when' }>, now: Date): Todo {
  switch (a.kind) {
    case 'today':
    case 'date': {
      let day = a.kind === 'today' ? today(now) : dateArg(a.date)
      if (t.remind_at && day < today(now)) day = today(now) // a reminder cannot sit on a past day
      // Ruling R25: the reminder moves with the day, at its time of day in IST.
      const time = t.remind_at && new Date(Date.parse(t.remind_at) + IST_OFFSET_MS).toISOString().slice(11, 23)
      return { ...t, start_on: day, list: 'anytime', remind_at: time ? new Date(`${day}T${time}+05:30`).toISOString() : t.remind_at }
    }
    case 'someday':
      return { ...t, list: 'someday', start_on: null, remind_at: null }
    case 'clear':
      return { ...t, start_on: null, remind_at: null }
    default:
      throw new Error('invalid when kind')
  }
}
