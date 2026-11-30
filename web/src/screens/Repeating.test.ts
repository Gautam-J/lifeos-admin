import { describe, expect, it } from 'vitest'
import type { Repeat, Todo } from '../types'
import { repeatBadge } from './Repeating'

describe('repeatBadge', () => {
  const t = (repeat: Partial<Repeat> | null) => ({ repeat: repeat && { paused: false, ...repeat } }) as Todo
  const today = '2026-11-30' // a Monday
  it('names the next copy\'s day, or Paused', () => {
    expect(repeatBadge(t({ next_on: '2026-12-06' }), today)).toBe('Sun')
    expect(repeatBadge(t({ next_on: '2026-12-01' }), today)).toBe('Tomorrow')
    expect(repeatBadge(t({ next_on: '2027-01-01' }), today)).toBe('01/01')
    expect(repeatBadge(t({ next_on: '2026-12-06', paused: true }), today)).toBe('Paused')
    expect(repeatBadge(t(null), today)).toBeNull()
  })
})
