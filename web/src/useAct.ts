import { useMutation, useQueryClient, type QueryClient, type QueryKey } from '@tanstack/react-query'
import { createContext, useContext, useLayoutEffect, useReducer, useState } from 'react'
import { applyAction } from './actions'
import { act, bulk, type AreaPage, type ProjectPage } from './api'
import { showToast } from './components/Toast'
import { hideUndo, showUndo } from './components/UndoBar'
import type { Action, Todo } from './types'

// The rows a screen keeps after a tick: Things leaves a ticked row in place,
// struck through, until the list is left, though the refetched list no
// longer holds it. index is its place among the rows shown.
export type Kept = Map<number, { todo: Todo; index: number }>
// open: the to-do whose card is open on the screen, one at a time; opened:
// its row as it was when the card opened (Upcoming keeps the card under
// that day until it closes).
export type Keep = {
  shown: Todo[]
  kept: Kept
  set(id: number, k: { todo: Todo; index: number } | undefined): void
  open: number | null
  opened: Todo | null
  setOpen(id: number | null): void
}
const KeepContext = createContext<Keep | null>(null)
export const KeepProvider = KeepContext.Provider
export const useScreenKeep = () => useContext(KeepContext)

// A screen's store of kept rows; render redraws the screen.
export function newKeep(render: () => void): Keep {
  const kept: Kept = new Map()
  const keep: Keep = {
    shown: [],
    kept,
    set(id, k) {
      if (k) kept.set(id, k)
      else kept.delete(id)
      render()
    },
    open: null,
    opened: null,
    // The open card's row stays while the card is open, also when a change
    // (a When, a Move, a refetch) takes it off the list; on close it goes,
    // unless it is ticked, as a row ticked in the list stays.
    setOpen(id) {
      const was = keep.open !== null && kept.get(keep.open)
      if (was && was.todo.status === 'open') kept.delete(keep.open!)
      const index = keep.shown.findIndex((t) => t.id === id)
      if (id !== null && index >= 0 && !kept.has(id)) kept.set(id, { todo: keep.shown[index], index })
      keep.open = id
      keep.opened = index >= 0 ? keep.shown[index] : null
      render()
    },
  }
  return keep
}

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
  const [keep] = useState(() => newKeep(render))
  // A trashed (or, in Trash, restored) to-do leaves at once, before the refetch.
  const shown =
    rows &&
    withKept(
      rows.filter((t) => t.trashed === trash),
      keep.kept,
    ).filter((t) => t.trashed === trash)
  // onMutate reads where each row is shown; it is set after the render, not during it.
  useLayoutEffect(() => {
    keep.shown = shown ?? []
  })
  return [shown, keep]
}

// todos with the to-do of id replaced by f(it); todos itself when nothing changed.
function swapIn(todos: Todo[], id: number, f: (t: Todo) => Todo): Todo[] {
  const out = todos.map((t) => (t.id === id ? f(t) : t))
  return out.some((t, i) => t !== todos[i]) ? out : todos
}

// The same for the data of any query that holds to-dos.
function swap(key: QueryKey, data: unknown, id: number, f: (t: Todo) => Todo): unknown {
  switch (key[0]) {
    case 'list':
    case 'search':
      return swapIn(data as Todo[], id, f)
    case 'project': {
      const p = data as ProjectPage
      const todos = swapIn(p.todos, id, f)
      return todos === p.todos ? p : { ...p, todos }
    }
    case 'area': {
      const a = data as AreaPage
      const todos = swapIn(a.todos, id, f)
      const projects = a.projects.map((p) => swap(['project'], p, id, f) as ProjectPage)
      return todos === a.todos && projects.every((p, i) => p === a.projects[i]) ? a : { ...a, todos, projects }
    }
    default: {
      const d = data as { todo: Todo } // 'todo'
      const t = d.todo.id === id ? f(d.todo) : d.todo
      return t === d.todo ? d : { ...d, todo: t }
    }
  }
}

// Rollback is per to-do and per place that shows it. Each write of an action
// is a version with its own number v, which survives the copies the cache
// makes (structural sharing), and remembers the version it replaced there. A
// refused action puts that one back, skipping versions of actions refused
// before it, and only where its own version still shows: where a later action
// has written since, that action's rollback or the refetch settles it.
// undefined: the screen did not keep the row before.
type Version = Todo & { v?: number }
let versions = 0
const replaced = new Map<number, Version | undefined>()
const refused = new Set<number>()
function version(next: Todo, old: Version | undefined): Version {
  const mine = { ...next, v: ++versions }
  replaced.set(mine.v, old)
  return mine
}
function before(v: number): Version | undefined {
  let t = replaced.get(v)
  while (t?.v && refused.has(t.v)) t = replaced.get(t.v)
  return t
}

const holdsTodos = { predicate: (q: { queryKey: QueryKey }) => ['list', 'area', 'project', 'todo', 'search'].includes(q.queryKey[0] as string) }

// The to-do as last written to the cache (by an action or a refetch): a
// second action sent from the same handler, with the same render-time
// to-do, starts from the first one's result. A row only kept on its screen
// starts from the kept copy.
function latest(qc: QueryClient, keep: Keep | null, todo: Todo): Todo {
  let found = keep?.kept.get(todo.id)?.todo ?? todo
  let at = -1
  for (const q of qc.getQueryCache().findAll(holdsTodos)) {
    if (q.state.data === undefined || q.state.dataUpdatedAt <= at) continue
    swap(q.queryKey, q.state.data, todo.id, (t) => { // a lookup: f returns t, so nothing changes
      found = t
      at = q.state.dataUpdatedAt
      return t
    })
  }
  return found
}
const STATUS_ACTIONS = ['complete', 'cancel', 'reopen']
type Vars = { todo: Todo; action: Action }
type Wrote = { cache: { key: QueryKey; v: number }[]; kept?: number }

// Writes action's change of todo to every cached screen and the kept row,
// each write a version, and returns them and the changed to-do.
function write(qc: QueryClient, keep: Keep | null, todo: Todo, action: Action): { wrote: Wrote; next: Todo } {
  const next = applyAction(latest(qc, keep, todo), action, new Date())
  const wrote: Wrote = { cache: [] }
  for (const [key, data] of qc.getQueriesData(holdsTodos)) {
    if (data === undefined) continue
    const changed = swap(key, data, todo.id, (old) => {
      const mine = version(next, old)
      wrote.cache.push({ key, v: mine.v! })
      return mine
    })
    if (changed !== data) qc.setQueryData(key, changed)
  }
  const kept = keep?.kept.get(todo.id)
  const index = kept?.index ?? keep?.shown.findIndex((t) => t.id === todo.id) ?? -1
  if (kept || (STATUS_ACTIONS.includes(action.type) && index >= 0)) {
    const mine = version(next, kept?.todo)
    wrote.kept = mine.v
    keep!.set(todo.id, { todo: mine, index })
  }
  return { wrote, next }
}

// Puts back what write wrote for todo, where its versions still show.
function unwrite(qc: QueryClient, keep: Keep | null, todo: Todo, wrote?: Wrote) {
  const back = (t: Version, v: number) => (t.v === v ? before(v) : t)
  for (const { key, v } of wrote?.cache ?? []) {
    refused.add(v)
    const data = qc.getQueryData(key)
    const restored = data === undefined ? data : swap(key, data, todo.id, (t) => back(t, v)!)
    if (restored !== data) qc.setQueryData(key, restored)
  }
  const k = keep?.kept.get(todo.id)
  if (wrote?.kept) {
    refused.add(wrote.kept)
    const b = k && back(k.todo, wrote.kept)
    if (k && b !== k.todo) keep!.set(todo.id, b && { todo: b, index: k.index })
  }
}

// The mutation of useAct, apart so it can be tested without React.
export const actOptions = (qc: QueryClient, keep: Keep | null) => ({
  mutationFn: ({ todo, action }: Vars) => act(todo.id, action),
  onMutate: async ({ todo, action }: Vars): Promise<Wrote> => {
    await qc.cancelQueries(holdsTodos)
    const { wrote, next } = write(qc, keep, todo, action)
    if (action.type === 'trash') showUndo(next)
    return wrote
  },
  // No wrote: onMutate threw before it changed anything.
  onError: (_e: unknown, { todo, action }: Vars, wrote?: Wrote) => {
    unwrite(qc, keep, todo, wrote)
    if (action.type === 'trash') hideUndo(todo.id)
    showToast("Couldn't save. Try again.")
  },
  onSettled: () => refetchWhenIdle(qc),
})

type ManyVars = { todos: Todo[]; action: Action }

// The mutation of useActMany: the same per to-do, around one bulk request.
export const actManyOptions = (qc: QueryClient, keep: Keep | null) => ({
  mutationFn: ({ todos, action }: ManyVars) => bulk(todos.map((t) => t.id), action),
  onMutate: async ({ todos, action }: ManyVars): Promise<Wrote[]> => {
    await qc.cancelQueries(holdsTodos)
    const writes = todos.map((t) => write(qc, keep, t, action))
    if (action.type === 'trash') showUndo(writes.map((w) => w.next))
    return writes.map((w) => w.wrote)
  },
  onError: (_e: unknown, { todos, action }: ManyVars, wrote?: Wrote[]) => {
    todos.forEach((t, i) => unwrite(qc, keep, t, wrote?.[i]))
    if (action.type === 'trash') hideUndo(todos[0].id)
    showToast("Couldn't save. Try again.")
  },
  onSettled: () => refetchWhenIdle(qc),
})

// The screens refetch after a write, but only once no mutation is pending:
// a refetch now would show a pending action's row as the server has it.
// Every mutation (actions, new to-dos, checklist items) calls this in its
// onSettled, where it still counts itself as pending. When the last ones
// settle together, each sees the other still pending: the subscriber then
// refetches once the count reaches 0.
const owed = new WeakSet<QueryClient>()
const watched = new WeakSet<QueryClient>()
export function refetchWhenIdle(qc: QueryClient) {
  owed.add(qc)
  if (!watched.has(qc)) {
    watched.add(qc)
    qc.getMutationCache().subscribe(() => qc.isMutating() === 0 && owed.has(qc) && release(qc))
  }
  if (qc.isMutating() <= 1) release(qc)
}
function release(qc: QueryClient) {
  owed.delete(qc)
  replaced.clear() // nothing left to roll back
  refused.clear()
  for (const queryKey of [['list'], ['sidebar'], ['area'], ['project'], ['todo']]) qc.invalidateQueries({ queryKey })
}

// act(todo, action) changes every screen at once, then asks the server; when
// the server refuses, the screens go back and a toast says so.
export function useAct(): (todo: Todo, action: Action) => void {
  const qc = useQueryClient()
  const { mutate } = useMutation(actOptions(qc, useContext(KeepContext)))
  return (todo, action) => mutate({ todo, action })
}

// actMany(todos, action) does action to every one of todos at once, in one
// request: all of them change, or (refused) all go back.
export function useActMany(): (todos: Todo[], action: Action) => void {
  const qc = useQueryClient()
  const { mutate } = useMutation(actManyOptions(qc, useContext(KeepContext)))
  return (todos, action) => mutate({ todos, action })
}
