import { useMutation, useQueryClient, type QueryClient, type QueryKey } from '@tanstack/react-query'
import { createContext, useContext, useReducer, useState } from 'react'
import { applyAction } from './actions'
import { act, type AreaPage, type ProjectPage } from './api'
import { showToast } from './components/Toast'
import { showUndo } from './components/UndoBar'
import type { Action, Todo } from './types'

// The rows a screen keeps after a tick: Things leaves a ticked row in place,
// struck through, until the list is left, though the refetched list no
// longer holds it. index is its place among the rows shown.
export type Kept = Map<number, { todo: Todo; index: number }>
export type Keep = { shown: Todo[]; kept: Kept; set(id: number, k: { todo: Todo; index: number } | undefined): void }
const KeepContext = createContext<Keep | null>(null)
export const KeepProvider = KeepContext.Provider

// rows with the kept to-dos that rows lacks put back at their places.
export function withKept(rows: Todo[], kept: Kept): Todo[] {
  const out = [...rows]
  const ids = new Set(rows.map((t) => t.id))
  for (const k of [...kept.values()].filter((k) => !ids.has(k.todo.id)).sort((a, b) => a.index - b.index)) out.splice(k.index, 0, k.todo)
  return out
}

// A screen's rows, with its kept rows; trash: the Trash screen. The screen
// passes keep to its rows with KeepProvider.
export function useKeep(rows: Todo[] | undefined, trash = false): [Todo[] | undefined, Keep] {
  const [, render] = useReducer((n: number) => n + 1, 0)
  const [keep] = useState<Keep>(() => {
    const kept: Kept = new Map()
    const set = (id: number, k: { todo: Todo; index: number } | undefined) => {
      if (k) kept.set(id, k)
      else kept.delete(id)
      render()
    }
    return { shown: [], kept, set }
  })
  // A trashed (or, in Trash, restored) to-do leaves at once, before the refetch.
  const shown =
    rows &&
    withKept(
      rows.filter((t) => t.trashed === trash),
      keep.kept,
    ).filter((t) => t.trashed === trash)
  keep.shown = shown ?? []
  return [shown, keep]
}

const swapIn = (todos: Todo[], next: Todo) => (todos.some((t) => t.id === next.id) ? todos.map((t) => (t.id === next.id ? next : t)) : todos)

// data with the to-do replaced by next; data itself when it does not hold it.
function swap(key: QueryKey, data: unknown, next: Todo): unknown {
  switch (key[0]) {
    case 'list':
      return swapIn(data as Todo[], next)
    case 'project': {
      const p = data as ProjectPage
      const todos = swapIn(p.todos, next)
      return todos === p.todos ? p : { ...p, todos }
    }
    case 'area': {
      const a = data as AreaPage
      const todos = swapIn(a.todos, next)
      const projects = a.projects.map((p) => swap(['project'], p, next) as ProjectPage)
      return todos === a.todos && projects.every((p, i) => p === a.projects[i]) ? a : { ...a, todos, projects }
    }
    default: // 'todo'
      return (data as { todo: Todo }).todo.id === next.id ? { ...(data as object), todo: next } : data
  }
}

const holdsTodos = { predicate: (q: { queryKey: QueryKey }) => ['list', 'area', 'project', 'todo'].includes(q.queryKey[0] as string) }
const STATUS_ACTIONS = ['complete', 'cancel', 'reopen']

// The mutation of useAct, apart so it can be tested without React.
export const actOptions = (qc: QueryClient, keep: Keep | null) => ({
  mutationFn: ({ todo, action }: { todo: Todo; action: Action }) => act(todo.id, action),
  onMutate: async ({ todo, action }: { todo: Todo; action: Action }) => {
    await qc.cancelQueries(holdsTodos)
    const next = applyAction(todo, action, new Date())
    const snapshot = qc.getQueriesData(holdsTodos).filter(([key, data]) => data !== undefined && swap(key, data, next) !== data)
    for (const [key, data] of snapshot) qc.setQueryData(key, swap(key, data, next))
    const kept = keep?.kept.get(todo.id)
    const index = kept?.index ?? keep?.shown.findIndex((t) => t.id === todo.id) ?? -1
    if (kept || (STATUS_ACTIONS.includes(action.type) && index >= 0)) keep!.set(todo.id, { todo: next, index })
    if (action.type === 'trash') showUndo(next)
    return { snapshot, kept }
  },
  onError: (
    _e: unknown,
    { todo, action }: { todo: Todo; action: Action },
    ctx?: { snapshot: [QueryKey, unknown][]; kept?: { todo: Todo; index: number } },
  ) => {
    for (const [key, data] of ctx?.snapshot ?? []) qc.setQueryData(key, data)
    if (ctx) keep?.set(todo.id, ctx.kept) // no ctx: onMutate threw before it changed anything
    if (action.type === 'trash') showUndo(null)
    showToast("Couldn't save. Try again.")
  },
  onSettled: (_d: unknown, _e: unknown, { todo }: { todo: Todo; action: Action }) => {
    for (const queryKey of [['list'], ['sidebar'], ['area'], ['project'], ['todo', todo.id]]) qc.invalidateQueries({ queryKey })
  },
})

// act(todo, action) changes every screen at once, then asks the server; when
// the server refuses, the screens go back and a toast says so.
export function useAct(): (todo: Todo, action: Action) => void {
  const qc = useQueryClient()
  const { mutate } = useMutation(actOptions(qc, useContext(KeepContext)))
  return (todo, action) => mutate({ todo, action })
}
