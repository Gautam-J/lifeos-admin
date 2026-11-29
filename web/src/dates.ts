// Dates are "YYYY-MM-DD" strings, read as UTC midnight so a weekday never
// depends on the device's zone. Instants are RFC 3339.
export { today as todayIST } from './actions'

const DAY_MS = 86_400_000
const utcDay = (d: string) => new Date(`${d}T00:00:00Z`)
const fmt = (d: string, o: Intl.DateTimeFormatOptions) => utcDay(d).toLocaleDateString('en-GB', { timeZone: 'UTC', ...o })

export const addDays = (d: string, n: number): string => new Date(utcDay(d).getTime() + n * DAY_MS).toISOString().slice(0, 10)

// The heading of a day in Upcoming: "30 Tomorrow", "1 Tuesday".
export function dayHeading(d: string, today: string): { num: string; label: string } {
  return { num: String(utcDay(d).getUTCDate()), label: d === addDays(today, 1) ? 'Tomorrow' : fmt(d, { weekday: 'long' }) }
}

// "Today", "Tomorrow", a weekday within the next week, else "1 Dec".
export function shortDate(d: string, today: string): string {
  if (d === today) return 'Today'
  if (d === addDays(today, 1)) return 'Tomorrow'
  if (d > today && d < addDays(today, 7)) return fmt(d, { weekday: 'short' })
  return fmt(d, { day: 'numeric', month: 'short' })
}

// "05:00": the time of an instant in IST.
export const timeOfDay = (iso: string): string =>
  new Date(iso).toLocaleTimeString('en-GB', { timeZone: 'Asia/Kolkata', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })
