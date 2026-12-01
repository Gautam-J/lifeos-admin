import { describe, expect, it } from 'vitest'
import type { Todo } from './types'
import { addDays, dateBadge, dayHeading, deadlineText, gridDays, isNew, listOf, longDate, shortDate, timeOfDay, todayIST, upcomingGroup, whenText } from './dates'

describe('dates', () => {
  it('todayIST is the date in Asia/Kolkata', () => {
    expect(todayIST(new Date('2026-11-29T19:00:00Z'))).toBe('2026-11-30') // 00:30 IST
    expect(todayIST(new Date('2026-11-29T18:29:59Z'))).toBe('2026-11-29')
  })

  it('addDays crosses months and years', () => {
    expect(addDays('2026-11-30', 1)).toBe('2026-12-01')
    expect(addDays('2026-12-31', 1)).toBe('2027-01-01')
    expect(addDays('2026-03-01', -1)).toBe('2026-02-28')
  })

  it('dayHeading', () => {
    expect(dayHeading('2026-11-30', '2026-11-29')).toEqual({ num: '30', label: 'Tomorrow' })
    expect(dayHeading('2026-12-01', '2026-11-29')).toEqual({ num: '1', label: 'Tuesday' })
    expect(dayHeading('2026-12-06', '2026-11-29')).toEqual({ num: '6', label: 'Sunday' })
    expect(dayHeading('2026-09-05', '2026-09-01')).toEqual({ num: '5', label: 'Saturday' })
  })

  it('upcomingGroup: 7 days, the rest of that month, 3 months, years up to this one + 4, then Later', () => {
    const g = (d: string, today = '2026-11-29') => upcomingGroup(d, today)
    expect(g('2026-11-30')).toEqual({ key: '2026-11-30', kind: 'day', num: '30', label: 'Tomorrow' })
    expect(g('2026-12-06')).toEqual({ key: '2026-12-06', kind: 'day', num: '6', label: 'Sunday' })
    expect(g('2026-12-07')).toEqual({ key: '2026-12', kind: 'range', label: 'December 7–31' })
    expect(g('2026-12-31')).toEqual({ key: '2026-12', kind: 'range', label: 'December 7–31' })
    expect(g('2027-01-01')).toEqual({ key: '2027-01', kind: 'month', label: 'January' })
    expect(g('2027-03-31')).toEqual({ key: '2027-03', kind: 'month', label: 'March' })
    expect(g('2027-04-01')).toEqual({ key: '2027', kind: 'year', label: '2027' })
    expect(g('2027-12-31')).toEqual({ key: '2027', kind: 'year', label: '2027' })
    expect(g('2030-01-31')).toEqual({ key: '2030', kind: 'year', label: '2030' })
    expect(g('2031-01-01')).toEqual({ key: 'later', kind: 'later', label: 'Later' })
    // today + 8 is a 1st: no rest-of-month group, the 3 months start there.
    expect(g('2026-12-01', '2026-11-23')).toEqual({ key: '2026-12', kind: 'month', label: 'December' })
    expect(g('2027-02-28', '2026-11-23')).toEqual({ key: '2027-02', kind: 'month', label: 'February' })
    expect(g('2027-03-01', '2026-11-23')).toEqual({ key: '2027', kind: 'year', label: '2027' })
    // today + 8 is the last day of its month: one day, no "31–31".
    expect(g('2026-12-31', '2026-12-23')).toEqual({ key: '2026-12', kind: 'range', label: 'December 31' })
    // Across a year end.
    expect(g('2027-01-02', '2026-12-25')).toEqual({ key: '2027-01', kind: 'range', label: 'January 2–31' })
    expect(g('2027-04-30', '2026-12-25')).toEqual({ key: '2027-04', kind: 'month', label: 'April' })
    expect(g('2027-05-01', '2026-12-25')).toEqual({ key: '2027', kind: 'year', label: '2027' })
  })

  it('dateBadge: none in a day group, the year in Later, else dd/mm', () => {
    expect(dateBadge('2026-11-30', 'day')).toBeNull()
    expect(dateBadge('2026-12-13', 'range')).toBe('13/12')
    expect(dateBadge('2027-01-01', 'month')).toBe('01/01')
    expect(dateBadge('2028-03-03', 'year')).toBe('03/03')
    expect(dateBadge('2034-01-01', 'later')).toBe('2034')
  })

  it('shortDate', () => {
    expect(shortDate('2026-11-29', '2026-11-29')).toBe('Today')
    expect(shortDate('2026-11-30', '2026-11-29')).toBe('Tomorrow')
    expect(shortDate('2026-12-01', '2026-11-29')).toBe('Tue')
    expect(shortDate('2026-12-05', '2026-11-29')).toBe('Sat')
    expect(shortDate('2026-12-06', '2026-11-29')).toBe('6 Dec')
    expect(shortDate('2026-11-28', '2026-11-29')).toBe('28 Nov') // past, e.g. an overdue deadline
    expect(shortDate('2026-09-06', '2026-11-29')).toBe('6 Sep') // not en-GB's "Sept"
    expect(shortDate('2026-12-01', '2026-11-20')).toBe('1 Dec')
    expect(shortDate('2027-12-31', '2026-11-29')).toBe('31 Dec')
  })

  it('deadlineText counts the days left or past', () => {
    expect(deadlineText('2026-12-01', '2026-11-29')).toEqual({ short: '2d left', long: '2 days left', late: false })
    expect(deadlineText('2026-11-30', '2026-11-29')).toEqual({ short: '1d left', long: '1 day left', late: false })
    expect(deadlineText('2026-11-29', '2026-11-29')).toEqual({ short: 'today', long: 'today', late: true })
    expect(deadlineText('2026-11-28', '2026-11-29')).toEqual({ short: '1d ago', long: '1 day ago', late: true })
    expect(deadlineText('2026-11-19', '2026-11-29')).toEqual({ short: '10d ago', long: '10 days ago', late: true })
    expect(deadlineText('2027-01-01', '2026-12-31')).toEqual({ short: '1d left', long: '1 day left', late: false })
  })

  it('longDate has the weekday this year and the year in another', () => {
    expect(longDate('2026-12-01', '2026-11-29')).toBe('Tue, 1 Dec')
    expect(longDate('2036-01-01', '2026-11-29')).toBe('1 Jan 2036')
    expect(longDate('2025-12-31', '2026-01-01')).toBe('31 Dec 2025')
  })

  it('timeOfDay is the time in IST', () => {
    expect(timeOfDay('2026-11-29T23:30:00Z')).toBe('05:00')
    expect(timeOfDay('2026-11-29T18:30:00Z')).toBe('00:00')
  })

  it('gridDays: 4 weeks from the Sunday of this week; each next page starts 3 weeks on, so the cells under the arrows show on the next or last page', () => {
    const p0 = gridDays('2026-11-29', 0) // a Sunday
    expect([p0.length, p0[0], p0[27]]).toEqual([28, '2026-11-29', '2026-12-26'])
    expect(gridDays('2026-12-02', 0)[0]).toBe('2026-11-29') // a Wednesday
    const p1 = gridDays('2026-11-29', 1)
    expect([p1[0], p1[6], p1[27]]).toEqual(['2026-12-20', '2026-12-26', '2027-01-16'])
    expect(gridDays('2026-11-29', 2)[6]).toBe('2027-01-16')
  })

  it('whenText is the label of the When chip', () => {
    const t = (extra: Partial<Todo>) => ({ list: 'anytime', start_on: null, ...extra }) as Todo
    expect(whenText(t({}), '2026-11-29')).toBeNull()
    expect(whenText(t({ start_on: '2026-11-29' }), '2026-11-29')).toBe('Today')
    expect(whenText(t({ start_on: '2026-11-20' }), '2026-11-29')).toBe('Today') // overdue shows in Today
    expect(whenText(t({ start_on: '2026-11-30' }), '2026-11-29')).toBe('Tomorrow')
    expect(whenText(t({ start_on: '2026-12-12' }), '2026-11-29')).toBe('12 Dec')
    expect(whenText(t({ start_on: '2036-01-01' }), '2026-11-29')).toBe('1 Jan 2036') // another year
    expect(whenText(t({ start_on: '2027-01-02' }), '2026-12-31')).toBe('Sat') // within the week: still the weekday
    expect(whenText(t({ list: 'someday' }), '2026-11-29')).toBe('Someday')
    // A deadline on or before today shows as When = Today until a When is picked under it.
    expect(whenText(t({ due_on: '2026-11-28' }), '2026-11-29')).toBe('Today')
    expect(whenText(t({ due_on: '2026-11-28', start_on: '2026-12-12' }), '2026-11-29')).toBe('Today')
    expect(whenText(t({ due_on: '2026-11-28', due_handled: '2026-11-28', start_on: '2026-12-12' }), '2026-11-29')).toBe('12 Dec')
    expect(whenText(t({ due_on: '2026-11-28', due_handled: '2026-11-28' }), '2026-11-29')).toBeNull()
  })

  it('isNew marks a to-do whose day is today until it is seen today', () => {
    const t = (extra: Partial<Todo>) => ({ list: 'anytime', status: 'open', trashed: false, start_on: null, due_on: null, ...extra }) as Todo
    const d = '2026-12-01'
    expect(isNew(t({ start_on: d }), d)).toBe(true) // from Upcoming, never seen
    expect(isNew(t({ start_on: d, seen_on: '2026-11-30' }), d)).toBe(true) // scheduled yesterday for today
    expect(isNew(t({ start_on: d, seen_on: d }), d)).toBe(false) // OK, opened, or set to Today today
    expect(isNew(t({ start_on: '2026-11-30' }), d)).toBe(false) // a leftover from yesterday
    expect(isNew(t({ due_on: d }), d)).toBe(true) // a deadline due today pulls it in
    expect(isNew(t({ due_on: d, seen_on: d }), d)).toBe(false)
    expect(isNew(t({ due_on: '2026-11-30' }), d)).toBe(false) // an overdue deadline from yesterday
    expect(isNew(t({ due_on: d, due_handled: d, start_on: '2026-12-05' }), d)).toBe(false) // not in Today
    expect(isNew(t({ start_on: d, status: 'done' }), d)).toBe(false)
  })

  it('listOf names the list that shows a to-do', () => {
    const t = (extra: Partial<Todo>) => ({ list: 'anytime', status: 'open', trashed: false, start_on: null, due_on: null, ...extra }) as Todo
    const today = '2026-11-29'
    expect(listOf(t({ trashed: true, status: 'done' }), today)).toBe('trash')
    expect(listOf(t({ status: 'canceled' }), today)).toBe('logbook')
    expect(listOf(t({ list: 'inbox', due_on: today }), today)).toBe('today')
    expect(listOf(t({ start_on: '2026-11-01' }), today)).toBe('today')
    expect(listOf(t({ list: 'inbox' }), today)).toBe('inbox')
    expect(listOf(t({ list: 'someday' }), today)).toBe('someday')
    expect(listOf(t({ start_on: '2026-11-30' }), today)).toBe('upcoming')
    expect(listOf(t({ due_on: '2026-12-30' }), today)).toBe('upcoming')
    expect(listOf(t({}), today)).toBe('anytime')
    // A When picked under the deadline ends its pull into Today.
    expect(listOf(t({ due_on: '2026-11-20', due_handled: '2026-11-20', start_on: '2026-12-05' }), today)).toBe('upcoming')
    expect(listOf(t({ due_on: '2026-11-20', due_handled: '2026-11-20' }), today)).toBe('anytime')
    expect(listOf(t({ due_on: today, due_handled: '2026-11-20' }), today)).toBe('today') // a new deadline pulls again
  })
})
