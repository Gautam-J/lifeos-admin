// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, it } from 'vitest'
import type { Todo } from '../types'
import { TodoCard } from './TodoCard'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

let el: HTMLElement
let root: Root
beforeEach(() => {
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const card = (o: Partial<Todo>) => {
  const t = { id: 1, title: 'x', notes: '', list: 'anytime', status: 'open', trashed: false, checklist_total: 0, ...o } as Todo
  act(() =>
    root.render(
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter>
          <TodoCard todo={t} onClose={() => {}} />
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  )
  const labels = [...el.querySelectorAll('button')].map((b) => b.getAttribute('aria-label') ?? '')
  return { pills: labels.filter((l) => l.endsWith(', change urgent and important')).map((l) => l.split(',')[0]), button: labels.includes('Urgent / Important') }
}

it('shows a pill for each yes flag and nothing for not or not set', () => {
  expect(card({ urgent: true, important: true })).toEqual({ pills: ['Urgent', 'Important'], button: false })
  expect(card({ urgent: false, important: true })).toEqual({ pills: ['Important'], button: false })
  expect(card({ urgent: false, important: false })).toEqual({ pills: [], button: true })
  expect(card({ urgent: null })).toEqual({ pills: [], button: true })
})
