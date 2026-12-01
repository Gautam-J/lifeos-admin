// @vitest-environment happy-dom
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it } from 'vitest'
import { QuadrantMark, quadrantOf } from './quadrants'
import type { Todo } from './types'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

let el: HTMLElement
let root: Root
beforeEach(() => {
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const mark = (o: Partial<Todo>) => {
  act(() => root.render(<QuadrantMark todo={{ id: 1, title: 'x', status: 'open', ...o } as Todo} />))
  return el
}

it('needs both flags', () => {
  expect([quadrantOf(true, true), quadrantOf(false, true), quadrantOf(true, false), quadrantOf(false, false)]).toEqual(['do_first', 'schedule', 'delegate', 'delete'])
  expect([quadrantOf(true, null), quadrantOf(undefined, false), quadrantOf(null, null)]).toEqual([null, null, null])
})

it('marks a sorted row and not a half-sorted one', () => {
  expect(mark({ urgent: true, important: true }).textContent).toBe('Do First: ')
  expect(mark({ urgent: true, important: true }).querySelector('svg')!.getAttribute('stroke')).toBe('var(--color-red)')
  expect(mark({ urgent: true, important: null }).textContent).toBe('')
})

it('greys the marker of a closed row', () => {
  expect(mark({ urgent: false, important: false, status: 'done' }).querySelector('svg')!.getAttribute('stroke')).toBe('var(--color-grey0)')
})
