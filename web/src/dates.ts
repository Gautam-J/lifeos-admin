import type { ListName } from './api'
import type { Todo } from './types'

// Dates are "YYYY-MM-DD" strings, read as UTC midnight so a weekday never
// depends on the device's zone. Instants are RFC 3339.
export { today as todayIST } from './actions'

const DAY_MS = 86_400_000
// Fixed English names: locales differ ("Sept" in en-GB); Things says "Sep".
export const WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
export const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
const MONTH_NAMES = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']
const utcDay = (d: string) => new Date(`${d}T00:00:00Z`)
const weekday = (d: string) => WEEKDAYS[utcDay(d).getUTCDay()]

export const addDays = (d: string, n: number): string => new Date(utcDay(d).getTime() + n * DAY_MS).toISOString().slice(0, 10)

// The heading of a day in Upcoming: "30 Tomorrow", "1 Tuesday".
export function dayHeading(d: string, today: string): { num: string; label: string } {
  return { num: String(utcDay(d).getUTCDate()), label: d === addDays(today, 1) ? 'Tomorrow' : weekday(d) }
}

// The 1st of the month k months after the month of d.
const monthStart = (d: string, k: number) => new Date(Date.UTC(Number(d.slice(0, 4)), Number(d.slice(5, 7)) - 1 + k, 1)).toISOString().slice(0, 10)

export type UpcomingGroup = { key: string; kind: 'day' | 'range' | 'month' | 'year' | 'later'; num?: string; label: string }

// The group of a date in Upcoming (decision 7): each of the next 7 days; the
// rest of the month of the 8th day ("December 7–31", none when that is a
// 1st); the 3 months after it; each year up to this year + 4; then Later.
export function upcomingGroup(d: string, today: string): UpcomingGroup {
  const first = addDays(today, 8)
  if (d < first) return { key: d, kind: 'day', ...dayHeading(d, today) }
  const month = d.slice(0, 7)
  const name = MONTH_NAMES[Number(d.slice(5, 7)) - 1]
  const ranged = !first.endsWith('-01')
  if (ranged && month === first.slice(0, 7)) {
    const from = Number(first.slice(8))
    const to = Number(addDays(monthStart(first, 1), -1).slice(8))
    return { key: month, kind: 'range', label: `${name} ${from}${from === to ? '' : `–${to}`}` }
  }
  if (d < monthStart(first, ranged ? 4 : 3)) return { key: month, kind: 'month', label: name }
  const year = d.slice(0, 4)
  return Number(year) <= Number(today.slice(0, 4)) + 4 ? { key: year, kind: 'year', label: year } : { key: 'later', kind: 'later', label: 'Later' }
}

// The badge of a row outside the day groups: "13/12", or the year in Later.
export function dateBadge(d: string, kind: UpcomingGroup['kind']): string | null {
  if (kind === 'day') return null
  return kind === 'later' ? d.slice(0, 4) : `${d.slice(8)}/${d.slice(5, 7)}`
}

// "Today", "Tomorrow", a weekday within the next week, else "1 Dec".
export function shortDate(d: string, today: string): string {
  if (d === today) return 'Today'
  if (d === addDays(today, 1)) return 'Tomorrow'
  if (d > today && d < addDays(today, 7)) return weekday(d).slice(0, 3)
  const day = utcDay(d)
  return `${day.getUTCDate()} ${MONTHS[day.getUTCMonth()]}`
}

// "Tue, 1 Dec" this year, "1 Jan 2036" in another (the card's dates).
export function longDate(d: string, today: string): string {
  const day = utcDay(d)
  const date = `${day.getUTCDate()} ${MONTHS[day.getUTCMonth()]}`
  return d.slice(0, 4) === today.slice(0, 4) ? `${weekday(d).slice(0, 3)}, ${date}` : `${date} ${day.getUTCFullYear()}`
}

// A deadline as the row ("2d left") and the card ("2 days left") say it; late from its day on.
export function deadlineText(due: string, today: string): { short: string; long: string; late: boolean } {
  const n = Math.round((utcDay(due).getTime() - utcDay(today).getTime()) / DAY_MS)
  if (n === 0) return { short: 'today', long: 'today', late: true }
  const word = n > 0 ? 'left' : 'ago'
  const abs = Math.abs(n)
  return { short: `${abs}d ${word}`, long: `${abs} ${abs === 1 ? 'day' : 'days'} ${word}`, late: n < 0 }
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

// The When chip of a to-do card: "Today" (also when overdue), "Tomorrow", "Tue", "12 Dec", "1 Jan 2036", "Someday" or nothing.
export function whenText(t: Todo, today: string): string | null {
  if (dueToday(t, today)) return 'Today'
  if (t.list === 'someday') return 'Someday'
  if (!t.start_on) return null
  if (t.start_on <= today) return 'Today'
  return t.start_on >= addDays(today, 7) && t.start_on.slice(0, 4) !== today.slice(0, 4) ? longDate(t.start_on, today) : shortDate(t.start_on, today)
}

// The list that shows a to-do (the Lists rules of the spec); a to-do in both Today and Inbox is named Today.
export function listOf(t: Todo, today: string): ListName {
  if (t.trashed) return 'trash'
  if (t.status !== 'open') return 'logbook'
  if ((t.start_on && t.start_on <= today) || dueToday(t, today)) return 'today'
  if (t.list !== 'anytime') return t.list
  return t.start_on || (t.due_on && t.due_on > today) ? 'upcoming' : 'anytime'
}

// A deadline on or before today puts the to-do in Today until a When is picked
// under that deadline (due_handled, migration 00008's list_today).
export function dueToday(t: Todo, today: string): boolean {
  return !!t.due_on && t.due_on <= today && t.due_handled !== t.due_on
}

// New in Today (the yellow dot): its day is today, by When or by a deadline,
// and the person has not seen it today (spec 2026-12-01 today-new).
export function isNew(t: Todo, today: string): boolean {
  return listOf(t, today) === 'today' && (t.start_on === today || (t.due_on === today && dueToday(t, today))) && !(t.seen_on && t.seen_on >= today)
}
