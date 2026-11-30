import { expect, it } from 'vitest'
import { colorVar, findIcons, ICON_COLORS, ICONS } from './icons'

const names = ICONS.map((i) => i.name)

it('has about 120 unique, well-formed names', () => {
  expect(new Set(names).size).toBe(names.length)
  for (const n of names) expect(n).toMatch(/^[a-z0-9-]+$/)
  expect(ICONS.length).toBeGreaterThanOrEqual(100)
  expect(ICONS.length).toBeLessThanOrEqual(140)
})

it('has every icon the emoji migration maps to', () => {
  const mapped = ['hourglass', 'crown', 'popcorn', 'guitar', 'motorbike', 'house', 'user', 'heart-pulse', 'wallet', 'code', 'cpu', 'trending-up', 'book-open', 'circle', 'graduation-cap']
  for (const n of mapped) expect(names).toContain(n)
})

it('finds icons by name or word', () => {
  expect(findIcons('money').map((i) => i.name)).toContain('wallet')
  expect(findIcons('MONEY').map((i) => i.name)).toContain('wallet')
  expect(findIcons('')).toEqual(ICONS)
})

it('maps each colour to its palette token, grey to grey1', () => {
  expect(ICON_COLORS).toEqual(['red', 'orange', 'yellow', 'green', 'aqua', 'blue', 'purple', 'grey'])
  expect(colorVar('purple')).toBe('var(--color-purple)')
  expect(colorVar('grey')).toBe('var(--color-grey1)')
})
