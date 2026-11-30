import { useMutation, useQueryClient, type QueryClient, type QueryKey } from '@tanstack/react-query'
import { reorder, type AreaPage, type ChecklistItem, type ProjectPage, type ReorderKind, type Sidebar } from './api'
import { showToast } from './components/Toast'
import type { Todo } from './types'
import { refetchWhenIdle } from './useAct'

type Row = { id: number }

// rows with the rows of ids put in the places those rows hold, in the order
// of ids; the other rows keep their places.
function refill<T extends Row>(rows: T[], ids: number[]): T[] {
  const byId = new Map(rows.map((r) => [r.id, r]))
  const moved = ids.flatMap((id) => byId.get(id) ?? [])
  let n = 0
  return rows.map((r) => (ids.includes(r.id) ? moved[n++] : r))
}

// data with f applied to each list of it that rows of kind can be in.
function edit(kind: ReorderKind, key: QueryKey, data: unknown, f: <T extends Row>(rows: T[]) => T[]): unknown {
  if (kind === 'checklist') {
    const d = data as { todo: Todo; checklist: ChecklistItem[] }
    return { ...d, checklist: f(d.checklist) }
  }
  if (kind === 'areas') return { ...(data as Sidebar), areas: f((data as Sidebar).areas) }
  if (kind === 'projects') {
    const s = data as Sidebar
    return { ...s, areas: s.areas.map((a) => ({ ...a, projects: f(a.projects) })), projects: f(s.projects) }
  }
  switch (key[0]) {
    case 'list':
      return f(data as Todo[])
    case 'project':
      return { ...(data as ProjectPage), todos: f((data as ProjectPage).todos) }
    case 'area': {
      const a = data as AreaPage
      return { ...a, todos: f(a.todos), projects: a.projects.map((p) => ({ ...p, todos: f(p.todos) })) }
    }
  }
  return data
}

// The mutation of useReorder, apart so it can be tested without React. A
// row not saved yet (negative id) moves on the screen but is not sent.
export const reorderOptions = (qc: QueryClient, kind: ReorderKind, key: QueryKey) => ({
  mutationFn: (ids: number[]) => reorder(kind, ids.filter((id) => id > 0)),
  onMutate: async (ids: number[]) => {
    await qc.cancelQueries({ queryKey: key })
    const data = qc.getQueryData(key)
    if (data === undefined) return []
    const old: number[] = []
    edit(kind, key, data, (rows) => {
      old.push(...rows.filter((r) => ids.includes(r.id)).map((r) => r.id))
      return rows
    })
    qc.setQueryData(key, edit(kind, key, data, (rows) => refill(rows, ids)))
    return old
  },
  // The old order goes back over the rows as they are now, so a change made
  // to them meanwhile (a tick) stays.
  onError: (_e: unknown, _ids: number[], old?: number[]) => {
    const data = qc.getQueryData(key)
    if (old?.length && data !== undefined) qc.setQueryData(key, edit(kind, key, data, (rows) => refill(rows, old)))
    showToast("Couldn't save the order.")
  },
  onSettled: () => refetchWhenIdle(qc),
})

// reorder(ids) shows the rows of ids in that order at once, in the data of
// key, and saves it; when the server refuses, the old order comes back and a
// toast says so. Like every mutation, it holds the refetches until it settles.
export function useReorder(kind: ReorderKind, key: QueryKey): (ids: number[]) => void {
  const qc = useQueryClient()
  const { mutate } = useMutation(reorderOptions(qc, kind, key))
  return (ids) => mutate(ids)
}
