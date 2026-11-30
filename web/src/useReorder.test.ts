import { MutationObserver, QueryClient } from '@tanstack/react-query'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, reorder } from './api'
import { showToast } from './components/Toast'
import { reorderOptions } from './useReorder'

vi.mock('./api', async (orig) => ({ ...(await orig<typeof import('./api')>()), reorder: vi.fn() }))
vi.mock('./components/Toast', () => ({ showToast: vi.fn() }))

// A request that answers only when the test says so.
function pending() {
  const answer = {} as { resolve(): void; reject(e: unknown): void }
  vi.mocked(reorder).mockReturnValueOnce(new Promise<void>((resolve, reject) => Object.assign(answer, { resolve, reject })))
  return answer
}
const [A, B, C, X] = [1, 2, 3, 9].map((id) => ({ id, title: `Row ${id}` }))

describe('useReorder', () => {
  let qc: QueryClient
  beforeEach(() => {
    vi.clearAllMocks()
    qc = new QueryClient()
  })
  const run = (kind: Parameters<typeof reorderOptions>[1], key: unknown[], ids: number[]) =>
    new MutationObserver(qc, reorderOptions(qc, kind, key)).mutate(ids).catch(() => {})
  const ids = (rows?: { id: number }[]) => rows?.map((r) => r.id)

  it('shows the new order at once and puts the old one back with a message when the server refuses', async () => {
    qc.setQueryData(['list', 'inbox'], [A, B, C])
    const refuse = pending()

    const done = run('todos', ['list', 'inbox'], [C.id, A.id, B.id])
    await vi.waitFor(() => expect(ids(qc.getQueryData(['list', 'inbox']))).toEqual([3, 1, 2]))
    expect(reorder).toHaveBeenCalledWith('todos', [3, 1, 2])
    expect(showToast).not.toHaveBeenCalled()

    refuse.reject(new ApiError(500, 'boom'))
    await done
    expect(ids(qc.getQueryData(['list', 'inbox']))).toEqual([1, 2, 3])
    expect(showToast).toHaveBeenCalledWith("Couldn't save the order.")
  })

  it('moves only the rows of one group; the others keep their places', async () => {
    qc.setQueryData(['list', 'anytime'], [A, X, B, C])
    pending().resolve()
    await run('todos', ['list', 'anytime'], [C.id, A.id])
    expect(ids(qc.getQueryData(['list', 'anytime']))).toEqual([3, 9, 2, 1])
  })

  it('reorders a project section of an area page', async () => {
    qc.setQueryData(['area', 5], { area: { id: 5 }, todos: [X], projects: [{ project: { id: 1 }, todos: [A, B] }] })
    pending().resolve()
    await run('todos', ['area', 5], [B.id, A.id])
    const page = qc.getQueryData<{ todos: { id: number }[]; projects: { todos: { id: number }[] }[] }>(['area', 5])!
    expect([ids(page.todos), ids(page.projects[0].todos)]).toEqual([[9], [2, 1]])
  })

  it('reorders checklist items, and sends no id of an item not saved yet', async () => {
    qc.setQueryData(['todo', 7], { todo: { id: 7 }, checklist: [A, B, { id: -1 }] })
    pending().resolve()
    await run('checklist', ['todo', 7], [B.id, -1, A.id])
    expect(ids(qc.getQueryData<{ checklist: { id: number }[] }>(['todo', 7])!.checklist)).toEqual([2, -1, 1])
    expect(reorder).toHaveBeenCalledWith('checklist', [2, 1])
  })

  it('reorders areas in the sidebar cache', async () => {
    const area = (id: number, projects: { id: number }[] = []) => ({ id, name: `Area ${id}`, icon: null, icon_color: null, projects })
    qc.setQueryData(['sidebar'], { areas: [area(1, [A]), area(2)], projects: [B], other_projects: [], today: 0, inbox: 0 })
    pending().resolve()
    await run('areas', ['sidebar'], [2, 1])
    const sb = qc.getQueryData<{ areas: { id: number; projects: { id: number }[] }[]; projects: { id: number }[] }>(['sidebar'])!
    expect([ids(sb.areas), ids(sb.areas[1].projects), ids(sb.projects)]).toEqual([[2, 1], [1], [2]])
    expect(reorder).toHaveBeenCalledWith('areas', [2, 1])
  })

  it('reorders the projects of one area in the sidebar cache', async () => {
    qc.setQueryData(['sidebar'], { areas: [{ id: 1, name: 'A', icon: null, icon_color: null, projects: [A, B] }], projects: [C, X], other_projects: [], today: 0, inbox: 0 })
    pending().resolve()
    await run('projects', ['sidebar'], [B.id, A.id])
    const sb = qc.getQueryData<{ areas: { projects: { id: number }[] }[]; projects: { id: number }[] }>(['sidebar'])!
    expect([ids(sb.areas[0].projects), ids(sb.projects)]).toEqual([[2, 1], [3, 9]])
  })
})
