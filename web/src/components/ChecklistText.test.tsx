// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it } from 'vitest'
import { todoQuery } from '../queries'
import type { Todo } from '../types'
import { Checklist } from './Checklist'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

let el: HTMLElement
let root: Root
beforeEach(() => {
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const long = 'dashboard metrics and visuals are important, with charts for every account ledger'

it('shows a long item in full: a text area that grows, Enter saves without a new line', () => {
  const todo = { id: 1, title: 'x', notes: '', list: 'anytime', status: 'open', trashed: false, checklist_total: 1 } as Todo
  const qc = new QueryClient()
  qc.setQueryData(todoQuery(1).queryKey, { todo, checklist: [{ id: 5, todo_id: 1, title: long, done: false, sort_order: 1 }] })
  act(() =>
    root.render(
      <QueryClientProvider client={qc}>
        <Checklist todo={todo} />
      </QueryClientProvider>,
    ),
  )
  const field = el.querySelector<HTMLElement>(`[aria-label="Rename ${long}"]`)!
  expect(field.tagName).toBe('TEXTAREA')
  expect(field.className).toContain('[field-sizing:content]')
  const enter = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
  act(() => void field.dispatchEvent(enter))
  expect(enter.defaultPrevented).toBe(true)
})
