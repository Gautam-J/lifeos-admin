import { addDays, MONTHS, timeOfDay, WEEKDAYS } from './dates'
import type { RepeatInput, RepeatRule, Todo } from './types'

// "1st", "2nd", "23rd", "13th"; -1 is "last".
export function ordinal(n: number): string {
  if (n === -1) return 'last'
  const teen = n % 100 >= 11 && n % 100 <= 13
  return n + (teen ? 'th' : ['th', 'st', 'nd', 'rd'][n % 10] ?? 'th')
}

const and = (xs: string[]) => (xs.length < 2 ? xs.join('') : `${xs.slice(0, -1).join(', ')} and ${xs.at(-1)}`)

// "week", "2 weeks".
export const everyText = (r: RepeatRule) => (r.every === 1 ? r.unit : `${r.every} ${r.unit}s`)

// The days of a rule: "Sunday and Tuesday", "the 1st day", "the last Friday", "1 Jan"; "" for a daily rule.
export function onText(r: RepeatRule): string {
  switch (r.unit) {
    case 'week':
      return and((r.weekdays ?? []).map((d) => WEEKDAYS[d]))
    case 'month':
      return r.nth != null ? `the ${ordinal(r.nth)} ${WEEKDAYS[r.weekdays![0]]}` : `the ${ordinal(r.month_day!)} day`
    case 'year':
      return `${r.month_day} ${MONTHS[r.month! - 1]}`
    default:
      return ''
  }
}

// A rule as the card says it: "every 2 weeks on Sunday", "every month on the last Friday".
export function repeatText(r: RepeatRule): string {
  return r.unit === 'day' ? `every ${everyText(r)}` : `every ${everyText(r)} on ${onText(r)}`
}

export const weekdayOf = (d: string) => new Date(`${d}T00:00:00Z`).getUTCDay()

// Whether d is one of the rule's days (every aside); a month day past the end is the last day.
function onDay(r: RepeatRule, d: string): boolean {
  const dom = Number(d.slice(8))
  const last = addDays(d, 1).slice(5, 7) !== d.slice(5, 7)
  const isDay = (md: number) => dom === md || ((md === -1 || md > dom) && last)
  switch (r.unit) {
    case 'week':
      return r.weekdays!.includes(weekdayOf(d))
    case 'month':
      if (r.month_day != null) return isDay(r.month_day)
      return weekdayOf(d) === r.weekdays![0] && (r.nth === -1 ? addDays(d, 7).slice(5, 7) !== d.slice(5, 7) : Math.ceil(dom / 7) === r.nth)
    case 'year':
      return Number(d.slice(5, 7)) === r.month && isDay(r.month_day!)
    default:
      return true
  }
}

// The first day of the rule on or after from, as if every were 1 (the server's First snaps its anchor so).
export function firstOn(r: RepeatRule, from: string): string {
  let d = from
  while (!onDay(r, d)) d = addDays(d, 1) // a valid rule has a day within a year
  return d
}

// The rule of unit, every as before, its day the one of next (as a new rule in Things starts).
export function withUnit(r: RepeatRule, unit: RepeatRule['unit'], next: string): RepeatRule {
  const day = Number(next.slice(8))
  switch (unit) {
    case 'week':
      return { unit, every: r.every, weekdays: [weekdayOf(next)] }
    case 'month':
      return { unit, every: r.every, month_day: day }
    case 'year':
      return { unit, every: r.every, month: Number(next.slice(5, 7)), month_day: day }
    default:
      return { unit, every: r.every }
  }
}

// What the Repeat sheet starts from: a template's own rule; for a plain
// to-do, weekly on the weekday of its date (else today's), from that date,
// at its reminder's time.
export function defaultRepeat(t: Todo, today: string): RepeatInput {
  if (t.repeat) {
    const { next_on, remind_time, paused: _p, next_dates: _d, ...rule } = t.repeat
    return { rule, next_on, remind_time }
  }
  const next = t.start_on ?? today
  return { rule: withUnit({ unit: 'week', every: 1 }, 'week', next), next_on: next, remind_time: t.remind_at && timeOfDay(t.remind_at) }
}
