import { describe, expect, it } from 'vitest'
import { addDays, dayHeading, shortDate, timeOfDay, todayIST } from './dates'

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

  it('timeOfDay is the time in IST', () => {
    expect(timeOfDay('2026-11-29T23:30:00Z')).toBe('05:00')
    expect(timeOfDay('2026-11-29T18:30:00Z')).toBe('00:00')
  })
})
