import type { ListName } from './api'
import type { Todo } from './types'

// Dates are "YYYY-MM-DD" strings, read as UTC midnight so a weekday never
// depends on the device's zone. Instants are RFC 3339.
export { today as todayIST } from './actions'

const DAY_MS = 86_400_000
// Fixed English names: locales differ ("Sept" in en-GB); Things says "Sep".
export const WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
export const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
const utcDay = (d: string) => new Date(`${d}T00:00:00Z`)
const weekday = (d: string) => WEEKDAYS[utcDay(d).getUTCDay()]

export const addDays = (d: string, n: number): string => new Date(utcDay(d).getTime() + n * DAY_MS).toISOString().slice(0, 10)

// The heading of a day in Upcoming: "30 Tomorrow", "1 Tuesday".
export function dayHeading(d: string, today: string): { num: string; label: string } {
  return { num: String(utcDay(d).getUTCDate()), label: d === addDays(today, 1) ? 'Tomorrow' : weekday(d) }
}

// "Today", "Tomorrow", a weekday within the next week, else "1 Dec".
export function shortDate(d: string, today: string): string {
  if (d === today) return 'Today'
  if (d === addDays(today, 1)) return 'Tomorrow'
  if (d > today && d < addDays(today, 7)) return weekday(d).slice(0, 3)
  const day = utcDay(d)
  return `${day.getUTCDate()} ${MONTHS[day.getUTCMonth()]}`
}

// "05:00": the time of an instant in IST.
export const timeOfDay = (iso: string): string =>
  new Date(iso).toLocaleTimeString('en-GB', { timeZone: 'Asia/Kolkata', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })

// The 28 days of a page of the When and Deadline calendars, from the Sunday
// of today's week. The last cell holds "›" and, after the first page, the
// first holds "‹", so a page starts 3 weeks after the one before it: the day
// under an arrow shows on the next or the last page.
export function gridDays(today: string, page: number): string[] {
  const start = addDays(today, 21 * page - utcDay(today).getUTCDay())
  return Array.from({ length: 28 }, (_, i) => addDays(start, i))
}

// The When chip of a to-do card: "Today" (also when overdue), "Tomorrow", "Tue", "12 Dec", "Someday" or nothing.
export function whenText(t: Todo, today: string): string | null {
  if (t.list === 'someday') return 'Someday'
  if (!t.start_on) return null
  return t.start_on <= today ? 'Today' : shortDate(t.start_on, today)
}

// The list that shows a to-do (the Lists rules of the spec); a to-do in both Today and Inbox is named Today.
export function listOf(t: Todo, today: string): ListName {
  if (t.trashed) return 'trash'
  if (t.status !== 'open') return 'logbook'
  if ((t.start_on && t.start_on <= today) || (t.due_on && t.due_on <= today)) return 'today'
  if (t.list !== 'anytime') return t.list
  return t.start_on || t.due_on ? 'upcoming' : 'anytime'
}
