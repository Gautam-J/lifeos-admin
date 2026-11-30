import { MutationObserver, QueryClient } from '@tanstack/react-query'
import { beforeEach, expect, it, vi } from 'vitest'
import { ApiError, bulk } from './api'
import { showToast } from './components/Toast'
import { hideUndo, showUndo } from './components/UndoBar'
import type { Action, Todo } from './types'
import { actManyOptions } from './useAct'

vi.mock('./api', async (orig) => ({ ...(await orig<typeof import('./api')>()), bulk: vi.fn() }))
vi.mock('./components/Toast', () => ({ showToast: vi.fn() }))
vi.mock('./components/UndoBar', () => ({ showUndo: vi.fn(), hideUndo: vi.fn() }))

const todo = (id: number): Todo => ({
  id,
  title: `To-do ${id}`,
  notes: '',
  list: 'inbox',
  status: 'open',
  area_id: null,
  project_id: null,
  start_on: null,
  due_on: null,
  remind_at: null,
  done_at: null,
  trashed: false,
  sort_order: id,
  today_order: null,
  checklist_total: 0,
  created_at: '2026-11-01T00:00:00Z',
})

// A bulk request that answers only when the test says so.
function pending() {
  const answer = {} as { resolve(t: Todo[]): void; reject(e: unknown): void }
  vi.mocked(bulk).mockReturnValueOnce(new Promise<Todo[]>((resolve, reject) => Object.assign(answer, { resolve, reject })))
  return answer
}

let qc: QueryClient
beforeEach(() => {
  vi.clearAllMocks()
  qc = new QueryClient()
})
const rows = [todo(1), todo(2), todo(3)]
const run = (action: Action) => new MutationObserver(qc, actManyOptions(qc, null)).mutate({ todos: rows, action }).catch(() => {})
const statuses = () => qc.getQueryData<Todo[]>(['list', 'inbox'])!.map((t) => t.status)

it('ticks every row at once in one request, and rolls all back with one toast when refused', async () => {
  qc.setQueryData(['list', 'inbox'], rows)
  const refuse = pending()
  const done = run({ type: 'complete' })
  await vi.waitFor(() => expect(statuses()).toEqual(['done', 'done', 'done']))
  expect(bulk).toHaveBeenCalledTimes(1)
  expect(bulk).toHaveBeenCalledWith([1, 2, 3], { type: 'complete' })

  refuse.reject(new ApiError(500, 'boom'))
  await done
  expect(statuses()).toEqual(['open', 'open', 'open'])
  expect(showToast).toHaveBeenCalledTimes(1)
})

it('offers one Undo for the whole trash, and takes it back when refused', async () => {
  qc.setQueryData(['list', 'inbox'], rows)
  const refuse = pending()
  const done = run({ type: 'trash' })
  await vi.waitFor(() => expect(showUndo).toHaveBeenCalledWith([expect.objectContaining({ id: 1, trashed: true }), expect.anything(), expect.anything()]))
  refuse.reject(new ApiError(500, 'boom'))
  await done
  expect(hideUndo).toHaveBeenCalledWith(1)
  expect(qc.getQueryData<Todo[]>(['list', 'inbox'])!.every((t) => !t.trashed)).toBe(true)
})
