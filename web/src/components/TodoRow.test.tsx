// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { act as apiAct } from '../api'
import { todayIST } from '../dates'
import type { Todo } from '../types'
import { TodoRow } from './TodoRow'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), act: vi.fn(() => new Promise(() => {})) }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

const today = todayIST(new Date())
let el: HTMLElement
let root: Root
beforeEach(() => {
  vi.clearAllMocks()
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const row = (o: Partial<Todo>, path = '/today', onOpen = () => {}) => {
  const t = { id: 1, title: 'x', notes: '', list: 'anytime', status: 'open', trashed: false, checklist_total: 0, start_on: today, due_on: null, ...o } as Todo
  act(() =>
    root.render(
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter key={path} initialEntries={[path]}>
          <TodoRow todo={t} hidePlace onOpen={onOpen} />
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  )
  return el.querySelector('[data-new]')
}

it('dots a new to-do in Today only', () => {
  expect(row({})?.textContent).toBe('New: ')
  expect(row({ seen_on: today })).toBeNull()
  expect(row({}, '/anytime')).toBeNull()
})

it('opening a new to-do marks it seen; opening a seen one sends nothing', async () => {
  const onOpen = vi.fn()
  row({}, '/today', onOpen)
  act(() => el.querySelector<HTMLElement>('[data-todo]')!.click())
  expect(onOpen).toHaveBeenCalled()
  await vi.waitFor(() => expect(apiAct).toHaveBeenCalledWith(1, { type: 'seen' }))
  vi.clearAllMocks()
  row({ seen_on: today }, '/today', onOpen)
  act(() => el.querySelector<HTMLElement>('[data-todo]')!.click())
  await new Promise((r) => setTimeout(r, 50))
  expect(apiAct).not.toHaveBeenCalled()
})
