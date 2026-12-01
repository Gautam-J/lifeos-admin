// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, type ReactNode } from 'react'
import { createRoot } from 'react-dom/client'
import { MemoryRouter } from 'react-router'
import { expect, it, vi } from 'vitest'
import { act as postAct, getList, getMatrix } from '../api'
import type { Todo } from '../types'
import Matrix from './Matrix'
import Sort from './Sort'

vi.mock('../api', async (orig) => ({
  ...(await orig<typeof import('../api')>()),
  getMatrix: vi.fn(),
  getList: vi.fn(),
  getSidebar: vi.fn(() => new Promise(() => {})),
  act: vi.fn(async (id: number, a: object) => {
    const t = { ...server.get(id)!, ...a, type: undefined }
    server.set(id, t)
    return t
  }),
}))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })
const server = new Map<number, Todo>() // the to-dos as the mocked server has them

function mount(node: ReactNode) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const el = document.body.appendChild(document.createElement('div'))
  act(() =>
    createRoot(el).render(
      <QueryClientProvider client={qc}>
        <MemoryRouter>{node}</MemoryRouter>
      </QueryClientProvider>,
    ),
  )
  return el
}
const day = 86_400_000

it('shows the four tiles in matrix order with counts and age', async () => {
  vi.mocked(getMatrix).mockResolvedValue({
    tiles: {
      do_first: { count: 2, oldest: new Date(Date.now() - 9 * day - 1000).toISOString() },
      schedule: { count: 0, oldest: null },
      delegate: { count: 1, oldest: new Date().toISOString() },
      delete: { count: 0, oldest: null },
    },
    unsorted: 7,
  })
  const el = mount(<Matrix />)
  await vi.waitFor(() => expect(el.querySelector('[data-unsorted]')?.textContent).toBe('Unsorted 7'))
  const tiles = [...el.querySelectorAll('[data-tile]')].map((t) => t.textContent)
  expect(tiles).toEqual(['Do First2oldest 9 d', 'Schedule0', 'Delegate1oldest 0 d', 'Delete0'])
  expect(el.querySelector('a[href="/matrix/sort"]')).not.toBeNull()
})

const todo = (id: number, o: Partial<Todo> = {}) =>
  ({ id, title: `t${id}`, notes: '', list: 'anytime', status: 'open', trashed: false, checklist_total: 0, created_at: new Date().toISOString(), ...o }) as Todo
const click = (el: HTMLElement, name: string) => act(() => [...el.querySelectorAll<HTMLElement>('button')].find((b) => b.textContent?.trim() === name)!.click())
const title = (el: HTMLElement) => el.querySelector('[data-todo]')?.textContent ?? el.querySelector('ul')?.textContent

it('saves each tap at once, stays on the to-do, and moves on only with Next', async () => {
  server.clear()
  for (const t of [todo(1, { urgent: true, important: null }), todo(2, { list: 'inbox' }), todo(3), todo(4, { start_on: '2026-12-01' })]) server.set(t.id, t)
  vi.mocked(getList).mockImplementation(async () => [...server.values()].filter((t) => t.urgent == null || t.important == null))
  const el = mount(<Sort />)
  await vi.waitFor(() => expect(el.querySelector('[data-counter]')?.textContent).toBe('0 sorted · 3 left')) // t4 has a When date
  expect(title(el)).toContain('t1')
  click(el, 'Urgent') // chosen: nothing happens
  expect(postAct).not.toHaveBeenCalled()
  click(el, 'Not important')
  await vi.waitFor(() => expect(postAct).toHaveBeenCalledWith(1, { type: 'flags', important: false }))
  await vi.waitFor(() => expect(el.querySelector('[data-result]')?.textContent).toContain('Delegate'))
  await new Promise((r) => setTimeout(r, 50))
  expect(title(el)).toContain('t1') // no auto-advance
  expect(el.querySelector('[data-counter]')?.textContent).toBe('1 sorted · 2 left')
  click(el, 'Next')
  expect(title(el)).toContain('t2')
  click(el, 'Important') // saved at once, half-sorted
  await vi.waitFor(() => expect(postAct).toHaveBeenLastCalledWith(2, { type: 'flags', important: true }))
  click(el, 'Next')
  expect(title(el)).toContain('t3')
  click(el, 'Next')
  expect(el.textContent).toContain('Only passed to-dos left')
})

it('keeps the to-do whose card is open until the card closes', async () => {
  server.clear()
  for (const t of [todo(5), todo(6)]) server.set(t.id, t)
  vi.mocked(getList).mockImplementation(async () => [...server.values()].filter((t) => t.urgent == null || t.important == null))
  const el = mount(<Sort />)
  await vi.waitFor(() => expect(title(el)).toContain('t5'))
  act(() => el.querySelector<HTMLElement>('ul li button:not([role=checkbox])')!.click())
  await vi.waitFor(() => expect(el.querySelector('section[aria-label="To-do: t5"]')).not.toBeNull())
  act(() => el.querySelector<HTMLElement>('section button[aria-label="Urgent / Important"]')!.click())
  const sheet = (name: string) => act(() => [...document.querySelectorAll<HTMLElement>('[role=dialog] button')].find((b) => b.textContent?.trim() === name)!.click())
  sheet('Urgent')
  sheet('Important')
  sheet('Done')
  await vi.waitFor(() => expect(postAct).toHaveBeenCalledWith(5, { type: 'flags', urgent: true, important: true }))
  await new Promise((r) => setTimeout(r, 50))
  expect(el.querySelector('section[aria-label="To-do: t5"]')).not.toBeNull()
})
