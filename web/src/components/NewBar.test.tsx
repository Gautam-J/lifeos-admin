// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { bulk } from '../api'
import { todayIST } from '../dates'
import type { Todo } from '../types'
import { NewBar } from './NewBar'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), bulk: vi.fn(() => new Promise(() => {})) }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

const today = todayIST(new Date())
const todo = (id: number, extra: Partial<Todo>) => ({ id, title: `t${id}`, list: 'anytime', status: 'open', trashed: false, start_on: today, due_on: null, ...extra }) as Todo

let el: HTMLElement
let root: Root
beforeEach(() => {
  vi.clearAllMocks()
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const show = (todos: Todo[]) =>
  act(() =>
    root.render(
      <QueryClientProvider client={new QueryClient()}>
        <NewBar todos={todos} />
      </QueryClientProvider>,
    ),
  )

it('counts the new to-dos and OK marks them seen in one bulk call', async () => {
  show([todo(1, {}), todo(2, { seen_on: today }), todo(3, { start_on: '2000-01-01' }), todo(4, {})])
  expect(el.textContent).toBe('You have 2 new to-dosOK')
  act(() => el.querySelector('button')!.click())
  await vi.waitFor(() => expect(bulk).toHaveBeenCalledWith([1, 4], { type: 'seen' }))
})

it('says to-do for one and hides at none', () => {
  show([todo(1, {})])
  expect(el.textContent).toBe('You have 1 new to-doOK')
  show([todo(1, { seen_on: today })])
  expect(el.textContent).toBe('')
})
