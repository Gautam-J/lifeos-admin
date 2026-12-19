import { expect, it } from 'vitest'
import type { Habit } from './api'
import { monthGrid, monthsBack, nextFromBox, nextFromDay, streakText, withDay } from './habits'

it('the box ticks today or clears it; a calendar day goes round', () => {
  expect(nextFromBox(null)).toBe('done')
  expect(nextFromBox('done')).toBe(null)
  expect(nextFromBox('skipped')).toBe(null)
  expect(nextFromDay(null)).toBe('done')
  expect(nextFromDay('done')).toBe('skipped')
  expect(nextFromDay('skipped')).toBe(null)
})

it('lays a month out in weeks from Monday', () => {
  // 1 Dec 2026 is a Tuesday; 31 Dec a Thursday.
  const weeks = monthGrid('2026-12')
  expect(weeks).toHaveLength(5)
  expect(weeks[0]).toEqual([null, '2026-12-01', '2026-12-02', '2026-12-03', '2026-12-04', '2026-12-05', '2026-12-06'])
  expect(weeks[4]).toEqual(['2026-12-28', '2026-12-29', '2026-12-30', '2026-12-31', null, null, null])
  // February 2027 starts on a Monday and fills four weeks.
  expect(monthGrid('2027-02')).toHaveLength(4)
})

it('lists the months back to the first, newest first', () => {
  expect(monthsBack('2026-10-15', '2027-01-03')).toEqual(['2027-01', '2026-12', '2026-11', '2026-10'])
  expect(monthsBack('2026-12-19', '2026-12-19')).toEqual(['2026-12'])
  expect(monthsBack('2020-01-01', '2026-12-19', 3)).toEqual(['2026-12', '2026-11', '2026-10'])
})

it('shows a logged day at once', () => {
  const h: Habit = {
    id: 1, name: 'Read', active: true, created_at: '2026-12-01T00:00:00Z', today: null,
    streak: 0, best: 0, total: 0, last_done: null, recent: ['', '', '', '', '', '', ''],
  }
  const done = withDay(h, '2026-12-19', 'done', '2026-12-19')
  expect(done.today).toBe('done')
  expect(done.recent.at(-1)).toBe('done')
  const yesterday = withDay(done, '2026-12-18', 'skipped', '2026-12-19')
  expect(yesterday.today).toBe('done')
  expect(yesterday.recent.slice(-2)).toEqual(['skipped', 'done'])
  expect(withDay(yesterday, '2026-12-19', null, '2026-12-19').today).toBe(null)
  expect(streakText(1)).toBe('1 day')
  expect(streakText(4)).toBe('4 days')
})
