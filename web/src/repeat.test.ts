import { describe, expect, it } from 'vitest'
import { defaultRepeat, repeatText, withUnit } from './repeat'
import type { RepeatRule, Todo } from './types'

describe('repeatText', () => {
  it('says each rule as the card does', () => {
    expect(repeatText({ unit: 'day', every: 1 })).toBe('every day')
    expect(repeatText({ unit: 'day', every: 3 })).toBe('every 3 days')
    expect(repeatText({ unit: 'week', every: 1, weekdays: [0] })).toBe('every week on Sunday')
    expect(repeatText({ unit: 'week', every: 2, weekdays: [0] })).toBe('every 2 weeks on Sunday')
    expect(repeatText({ unit: 'week', every: 1, weekdays: [0, 2, 4] })).toBe('every week on Sunday, Tuesday and Thursday')
    expect(repeatText({ unit: 'month', every: 1, month_day: 1 })).toBe('every month on the 1st day')
    expect(repeatText({ unit: 'month', every: 1, month_day: -1 })).toBe('every month on the last day')
    expect(repeatText({ unit: 'month', every: 3, nth: 1, weekdays: [0] })).toBe('every 3 months on the 1st Sunday')
    expect(repeatText({ unit: 'month', every: 1, nth: -1, weekdays: [5] })).toBe('every month on the last Friday')
    expect(repeatText({ unit: 'year', every: 1, month: 1, month_day: 1 })).toBe('every year on 1 Jan')
  })

  it('says the ordinals of the month days', () => {
    expect(repeatText({ unit: 'month', every: 1, month_day: 2 })).toBe('every month on the 2nd day')
    expect(repeatText({ unit: 'month', every: 1, month_day: 13 })).toBe('every month on the 13th day')
    expect(repeatText({ unit: 'month', every: 1, month_day: 23 })).toBe('every month on the 23rd day')
  })
})

const todo = (t: Partial<Todo>): Todo => ({
  id: 1, title: 't', notes: '', list: 'inbox', status: 'open', area_id: null, project_id: null, start_on: null, due_on: null,
  remind_at: null, done_at: null, trashed: false, sort_order: null, today_order: null, checklist_total: 0, created_at: '', ...t,
})

describe('defaultRepeat', () => {
  it('a to-do without a date: weekly on the weekday of today, from today', () => {
    expect(defaultRepeat(todo({}), '2026-11-30')).toEqual({ rule: { unit: 'week', every: 1, weekdays: [1] }, next_on: '2026-11-30', remind_time: null })
  })

  it('a to-do with a date and a reminder: its weekday, its date, its time', () => {
    const t = todo({ start_on: '2026-12-02', remind_at: '2026-12-02T03:30:00Z' })
    expect(defaultRepeat(t, '2026-11-30')).toEqual({ rule: { unit: 'week', every: 1, weekdays: [3] }, next_on: '2026-12-02', remind_time: '09:00' })
  })

  it('a template: its own rule', () => {
    const t = todo({ repeat: { unit: 'month', every: 3, nth: 1, weekdays: [0], next_on: '2026-12-06', remind_time: '11:00', paused: false, next_dates: [] } })
    expect(defaultRepeat(t, '2026-11-30')).toEqual({ rule: { unit: 'month', every: 3, nth: 1, weekdays: [0] }, next_on: '2026-12-06', remind_time: '11:00' })
  })
})

describe('withUnit', () => {
  it('gives the new unit the day of next', () => {
    const r: RepeatRule = { unit: 'week', every: 2, weekdays: [0] }
    expect(withUnit(r, 'day', '2026-12-09')).toEqual({ unit: 'day', every: 2 })
    expect(withUnit(r, 'week', '2026-12-09')).toEqual({ unit: 'week', every: 2, weekdays: [3] })
    expect(withUnit(r, 'month', '2026-12-09')).toEqual({ unit: 'month', every: 2, month_day: 9 })
    expect(withUnit(r, 'year', '2026-12-09')).toEqual({ unit: 'year', every: 2, month: 12, month_day: 9 })
  })
})
