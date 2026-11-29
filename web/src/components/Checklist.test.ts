import { MutationObserver, QueryClient } from '@tanstack/react-query'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { addChecklistItem, ApiError, deleteChecklistItem, setChecklistItem, type ChecklistItem } from '../api'
import type { Todo } from '../types'
import { checklistOptions, type Op } from './Checklist'
import { showToast } from './Toast'

vi.mock('../api', async (orig) => ({
  ...(await orig<typeof import('../api')>()),
  addChecklistItem: vi.fn(),
  setChecklistItem: vi.fn(),
  deleteChecklistItem: vi.fn(),
}))
vi.mock('./Toast', () => ({ showToast: vi.fn() }))

const todo = { id: 7, title: 'Stretch', checklist_total: 2 } as Todo
const item = (id: number, extra: Partial<ChecklistItem> = {}): ChecklistItem => ({ id, todo_id: 7, title: `Item ${id}`, done: false, sort_order: id, ...extra })
// A request that answers only when the test says so.
function pending<T>(fn: (...a: never[]) => Promise<T>) {
  const answer = {} as { resolve(v: T): void; reject(e: unknown): void }
  vi.mocked(fn).mockReturnValueOnce(new Promise<T>((resolve, reject) => Object.assign(answer, { resolve, reject })))
  return answer
}

describe('checklist', () => {
  let qc: QueryClient
  beforeEach(() => {
    vi.clearAllMocks()
    qc = new QueryClient()
  })
  const run = (op: Op) => new MutationObserver(qc, checklistOptions(qc, todo)).mutate(op).catch(() => {})
  const items = () => qc.getQueryData<{ checklist: ChecklistItem[] }>(['todo', 7])?.checklist.map(({ id, title, done }) => ({ id, title, done }))
  const seed = (...list: ChecklistItem[]) => qc.setQueryData(['todo', 7], { todo, checklist: list })

  it('an answer does not overwrite a newer pending change to the same item', async () => {
    seed(item(1))
    const tick = pending(setChecklistItem)
    const rename = pending(setChecklistItem)
    const a = run({ type: 'set', item: item(1), patch: { done: true } })
    await vi.waitFor(() => expect(items()).toEqual([{ id: 1, title: 'Item 1', done: true }]))
    const b = run({ type: 'set', item: item(1), patch: { title: 'Hamstrings' } })
    await vi.waitFor(() => expect(setChecklistItem).toHaveBeenCalledTimes(2))
    tick.resolve(item(1, { done: true })) // the server's item, without the rename
    await a
    expect(items()).toEqual([{ id: 1, title: 'Hamstrings', done: true }])
    rename.resolve(item(1, { done: true, title: 'Hamstrings' }))
    await b
    expect(items()).toEqual([{ id: 1, title: 'Hamstrings', done: true }])
  })

  it('a refused change goes back alone and leaves a later pending change', async () => {
    seed(item(1))
    const rename = pending(setChecklistItem)
    const tick = pending(setChecklistItem)
    const a = run({ type: 'set', item: item(1), patch: { title: 'Hamstrings' } })
    const b = run({ type: 'set', item: item(1), patch: { done: true } })
    await vi.waitFor(() => expect(setChecklistItem).toHaveBeenCalledTimes(2))
    expect(items()).toEqual([{ id: 1, title: 'Hamstrings', done: true }])
    rename.reject(new ApiError(500, 'boom'))
    await a
    expect(items()).toEqual([{ id: 1, title: 'Item 1', done: true }])
    expect(showToast).toHaveBeenCalledWith("Couldn't save. Try again.")
    tick.reject(new ApiError(500, 'boom'))
    await b
    expect(items()).toEqual([{ id: 1, title: 'Item 1', done: false }])
  })

  it('shows an item added before the checklist has loaded at once', async () => {
    const add = pending(addChecklistItem)
    const done = run({ type: 'add', item: item(-1, { title: 'Calves' }) })
    await vi.waitFor(() => expect(items()).toEqual([{ id: -1, title: 'Calves', done: false }]))
    add.resolve(item(9, { title: 'Calves' }))
    await done
    expect(items()).toEqual([{ id: 9, title: 'Calves', done: false }])
  })

  it('takes a refused add away and puts a refused delete back in its place', async () => {
    seed(item(1), item(2))
    vi.mocked(addChecklistItem).mockRejectedValueOnce(new ApiError(0, 'network error'))
    await run({ type: 'add', item: item(-1, { title: 'Calves' }) })
    expect(items()?.map((i) => i.id)).toEqual([1, 2])
    vi.mocked(deleteChecklistItem).mockRejectedValueOnce(new ApiError(500, 'boom'))
    await run({ type: 'delete', item: item(1) })
    expect(items()?.map((i) => i.id)).toEqual([1, 2])
    expect(showToast).toHaveBeenCalledTimes(2)
  })
})
