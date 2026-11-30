import { MutationObserver, QueryClient } from '@tanstack/react-query'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { act, ApiError } from './api'
import { showToast } from './components/Toast'
import { hideUndo, showUndo } from './components/UndoBar'
import type { Action, Todo } from './types'
import { actOptions, newKeep, refetchWhenIdle, withKept, type Keep } from './useAct'

vi.mock('./api', async (orig) => ({ ...(await orig<typeof import('./api')>()), act: vi.fn() }))
vi.mock('./components/Toast', () => ({ showToast: vi.fn() }))
vi.mock('./components/UndoBar', () => ({ showUndo: vi.fn(), hideUndo: vi.fn() }))

const todo = (id: number, extra: Partial<Todo> = {}): Todo => ({
  id,
  title: `To-do ${id}`,
  notes: '',
  list: 'anytime',
  status: 'open',
  area_id: null,
  project_id: null,
  start_on: '2026-11-29',
  due_on: null,
  remind_at: null,
  done_at: null,
  trashed: false,
  sort_order: id,
  today_order: null,
  checklist_total: 0,
  created_at: '2026-11-01T00:00:00Z',
  ...extra,
})

// A request that answers only when the test says so.
function pending() {
  const answer = {} as { resolve(t: Todo): void; reject(e: unknown): void }
  vi.mocked(act).mockReturnValueOnce(new Promise<Todo>((resolve, reject) => Object.assign(answer, { resolve, reject })))
  return answer
}

describe('useAct', () => {
  let qc: QueryClient
  beforeEach(() => {
    vi.clearAllMocks()
    qc = new QueryClient()
  })
  const run = (t: Todo, type: 'complete' | 'reopen' | 'trash', keep: Keep | null = null) =>
    new MutationObserver(qc, actOptions(qc, keep)).mutate({ todo: t, action: { type } }).catch(() => {})
  const status = (key: unknown[], id = 1) => (qc.getQueryData<Todo[]>(key) ?? []).find((t) => t.id === id)?.status

  it('ticks at once and rolls back with a message when the server refuses', async () => {
    qc.setQueryData(['list', 'today'], [todo(1), todo(2)])
    const refuse = pending()

    const done = run(todo(1), 'complete')
    await vi.waitFor(() => expect(status(['list', 'today'])).toBe('done'))
    expect(showToast).not.toHaveBeenCalled()

    refuse.reject(new ApiError(500, 'boom'))
    await done
    expect(status(['list', 'today'])).toBe('open')
    expect(status(['list', 'today'], 2)).toBe('open')
    expect(showToast).toHaveBeenCalledWith("Couldn't save. Try again.")
  })

  it('changes every cached screen that holds the to-do, and only the to-do', async () => {
    const t = todo(5, { area_id: 5, project_id: 5 })
    qc.setQueryData(['list', 'upcoming'], [t])
    qc.setQueryData(['area', 5], { area: { id: 5, name: 'A', icon: null, icon_color: null, projects: [] }, todos: [t], projects: [{ project: { id: 5 }, todos: [t] }] })
    qc.setQueryData(['project', 5], { project: { id: 5, name: 'P', area_id: 5, status: 'active' }, todos: [t] })
    qc.setQueryData(['todo', 5], { todo: t, checklist: [] })
    const untouched = [todo(6)]
    qc.setQueryData(['list', 'inbox'], untouched)
    const refuse = pending()

    const done = run(t, 'complete')
    await vi.waitFor(() => expect(status(['list', 'upcoming'], 5)).toBe('done'))
    const area = qc.getQueryData<{ area: { id: number }; todos: Todo[]; projects: { project: { id: number }; todos: Todo[] }[] }>(['area', 5])!
    expect([area.todos[0].status, area.projects[0].todos[0].status, area.area.id, area.projects[0].project.id]).toEqual(['done', 'done', 5, 5])
    expect(qc.getQueryData<{ todos: Todo[] }>(['project', 5])!.todos[0].status).toBe('done')
    expect(qc.getQueryData<{ todo: Todo }>(['todo', 5])!.todo.status).toBe('done')
    expect(qc.getQueryData(['list', 'inbox'])).toBe(untouched)

    refuse.reject(new ApiError(0, 'network error'))
    await done
    expect(qc.getQueryData<{ todo: Todo }>(['todo', 5])!.todo.status).toBe('open')
    expect(qc.getQueryData<{ todos: Todo[] }>(['area', 5])!.todos[0].status).toBe('open')
  })

  it('keeps a ticked row on its screen after the refetch drops it, and rolls the screen back too', async () => {
    const kept = new Map()
    const keep: Keep = { ...newKeep(() => {}), shown: [todo(1), todo(2)], kept, set: (id, k) => (k ? kept.set(id, k) : kept.delete(id)) }
    vi.mocked(act).mockResolvedValueOnce(todo(2, { status: 'done' }))
    await run(todo(2), 'complete', keep)
    expect(withKept([todo(1)], kept).map((t) => [t.id, t.status])).toEqual([
      [1, 'open'],
      [2, 'done'],
    ])

    const refuse = pending()
    const done = run(kept.get(2).todo, 'reopen', keep)
    await vi.waitFor(() => expect(kept.get(2).todo.status).toBe('open'))
    refuse.reject(new ApiError(500, 'boom'))
    await done
    expect(kept.get(2).todo.status).toBe('done')
  })
  it('offers Undo after a trash, and takes it back when the trash fails', async () => {
    const refuse = pending()
    const done = run(todo(1), 'trash')
    await vi.waitFor(() => expect(showUndo).toHaveBeenCalledWith(expect.objectContaining({ id: 1, trashed: true })))
    refuse.reject(new ApiError(500, 'boom'))
    await done
    expect(hideUndo).toHaveBeenCalledWith(1) // the bar hides only if it is still this to-do's
  })

  it('rolls overlapping refused actions back to the state before both, in either order', async () => {
    for (const order of [
      [0, 1],
      [1, 0],
    ]) {
      qc.setQueryData(['list', 'today'], [todo(1)])
      const answers = [pending(), pending()]
      const tick = run(todo(1), 'complete')
      await vi.waitFor(() => expect(status(['list', 'today'])).toBe('done'))
      const untick = run(qc.getQueryData<Todo[]>(['list', 'today'])![0], 'reopen')
      await vi.waitFor(() => expect(status(['list', 'today'])).toBe('open'))
      for (const i of order) {
        answers[i].reject(new ApiError(0, 'network error'))
        await [tick, untick][i]
      }
      expect(status(['list', 'today'])).toBe('open')
    }
  })

  it('a refused tick leaves another pending tick alone', async () => {
    qc.setQueryData(['list', 'today'], [todo(1), todo(2)])
    const [a, b] = [pending(), pending()]
    const tickA = run(todo(1), 'complete')
    await vi.waitFor(() => expect(status(['list', 'today'], 1)).toBe('done'))
    const tickB = run(todo(2), 'complete')
    await vi.waitFor(() => expect(status(['list', 'today'], 2)).toBe('done'))
    a.reject(new ApiError(500, 'boom'))
    await tickA
    expect([status(['list', 'today'], 1), status(['list', 'today'], 2)]).toEqual(['open', 'done'])
    b.resolve(todo(2, { status: 'done' }))
    await tickB
  })

  it('starts each action from the latest cached copy, so a second action in one handler keeps the first', async () => {
    const t = todo(1)
    qc.setQueryData(['list', 'today'], [t])
    const [a, b] = [pending(), pending()]
    const send = (action: Action) => new MutationObserver(qc, actOptions(qc, null)).mutate({ todo: t, action }).catch(() => {})
    const title = send({ type: 'title', value: 'New title' })
    const notes = send({ type: 'notes', value: 'New notes' }) // same render-time t, as a handler sends it
    await vi.waitFor(() => expect(act).toHaveBeenCalledTimes(2))
    const row = qc.getQueryData<Todo[]>(['list', 'today'])![0]
    expect([row.title, row.notes]).toEqual(['New title', 'New notes'])
    a.resolve({ ...t, title: 'New title' })
    b.resolve({ ...t, title: 'New title', notes: 'New notes' })
    await Promise.all([title, notes])
  })

  it('refetches only when the last pending action settles', async () => {
    qc.setQueryData(['list', 'today'], [todo(1), todo(2)])
    const invalidate = vi.spyOn(qc, 'invalidateQueries')
    const [a, b] = [pending(), pending()]
    const tickA = run(todo(1), 'complete')
    const tickB = run(todo(2), 'complete')
    await vi.waitFor(() => expect(act).toHaveBeenCalledTimes(2))
    a.resolve(todo(1, { status: 'done' }))
    await tickA
    expect(invalidate).not.toHaveBeenCalled() // a refetch now would untick B on screen
    expect(status(['list', 'today'], 2)).toBe('done')
    b.resolve(todo(2, { status: 'done' }))
    await tickB
    expect(invalidate).toHaveBeenCalled()
  })

  it('refetches when two actions settle together, and every open card with them', async () => {
    qc.setQueryData(['list', 'today'], [todo(1), todo(2)])
    const invalidate = vi.spyOn(qc, 'invalidateQueries')
    const [a, b] = [pending(), pending()]
    const ticks = [run(todo(1), 'complete'), run(todo(2), 'complete')]
    await vi.waitFor(() => expect(act).toHaveBeenCalledTimes(2))
    a.resolve(todo(1, { status: 'done' }))
    b.resolve(todo(2, { status: 'done' }))
    await Promise.all(ticks)
    await vi.waitFor(() => expect(invalidate).toHaveBeenCalledWith({ queryKey: ['list'] }))
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['todo'] })
  })

  it('waits for a pending mutation that is not an action (a new to-do) before it refetches', async () => {
    qc.setQueryData(['list', 'today'], [todo(1)])
    const invalidate = vi.spyOn(qc, 'invalidateQueries')
    let create = () => {}
    const other = new MutationObserver(qc, {
      mutationFn: () => new Promise<void>((resolve) => (create = resolve)),
      onSettled: () => refetchWhenIdle(qc),
    }).mutate()
    vi.mocked(act).mockResolvedValueOnce(todo(1, { status: 'done' }))
    await run(todo(1), 'complete')
    expect(invalidate).not.toHaveBeenCalled()
    create()
    await other
    expect(invalidate).toHaveBeenCalledWith({ queryKey: ['list'] })
  })
})

describe('withKept', () => {
  it('puts the kept rows back where they were, and a present row wins', () => {
    const kept = new Map([
      [1, { todo: todo(1, { status: 'done' }), index: 0 }],
      [3, { todo: todo(3, { status: 'done' }), index: 2 }],
      [4, { todo: todo(4, { status: 'done' }), index: 9 }],
    ])
    expect(withKept([todo(2), todo(3)], kept).map((t) => [t.id, t.status])).toEqual([
      [1, 'done'],
      [2, 'open'],
      [3, 'open'],
      [4, 'done'],
    ])
  })
})

describe('the open card', () => {
  const ids = (keep: Keep, rows: Todo[]) => withKept(rows, keep.kept).map((t) => t.id)

  it('keeps its row while open, also when a change takes it off the list, and lets it go on close', () => {
    const keep = newKeep(() => {})
    keep.shown = [todo(1), todo(2), todo(3)]
    keep.setOpen(2)
    expect([keep.open, keep.opened]).toEqual([2, todo(2)]) // opened: the row as it was, for Upcoming's day
    expect(ids(keep, [todo(1), todo(3)])).toEqual([1, 2, 3]) // moved to tomorrow, refetched
    keep.setOpen(null)
    expect([keep.open, keep.opened]).toEqual([null, null])
    expect(ids(keep, [todo(1), todo(3)])).toEqual([1, 3])
  })

  it('leaves a ticked row kept on close, as a tick in the list does', () => {
    const keep = newKeep(() => {})
    keep.shown = [todo(1), todo(2)]
    keep.setOpen(1)
    keep.set(1, { todo: todo(1, { status: 'done' }), index: 0 }) // ticked in the card
    keep.setOpen(null)
    expect(ids(keep, [todo(2)])).toEqual([1, 2])
  })
})
