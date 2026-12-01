import { useMutation, useQueryClient, type QueryClient, type QueryKey } from '@tanstack/react-query'
import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { today } from '../actions'
import { createTodo } from '../api'
import { useFocusOnMount } from '../keyboard'
import type { Target, Todo } from '../types'
import { refetchWhenIdle } from '../useAct'
import { ListIcon } from './ListIcon'
import { showToast } from './Toast'

let temps = 0

// Drafts the server refused, per target, oldest first, until a card takes
// them back; and how many new to-do cards of each target are open.
type Draft = { title: string; notes: string }
const failed = new Map<string, Draft[]>()
const cards = new Map<string, number>()
let version = 0
const listeners = new Set<() => void>()
const changed = () => {
  version++
  listeners.forEach((l) => l())
}
const subscribe = (l: () => void) => {
  listeners.add(l)
  return () => listeners.delete(l)
}
function take(k: string) {
  failed.get(k)?.shift()
  changed()
}

// The query whose screen shows new to-dos of target; the server puts them first (its trigger gives them the lowest sort_order).
const keyOf = (t: Target): QueryKey => (t.kind === 'area' || t.kind === 'project' ? [t.kind, t.id] : ['list', t.kind])
function edit(qc: QueryClient, key: QueryKey, f: (rows: Todo[]) => Todo[]) {
  qc.setQueryData<Todo[] | { todos: Todo[] }>(key, (d) => d && (Array.isArray(d) ? f(d) : { ...d, todos: f(d.todos) }))
}

// The to-do as the server will make it (the "+" rules of the spec), until it answers.
function draftTodo(title: string, notes: string, target: Target): Todo {
  const now = new Date()
  return {
    id: -++temps,
    title,
    notes,
    list: target.kind === 'inbox' ? 'inbox' : target.kind === 'someday' ? 'someday' : 'anytime',
    status: 'open',
    area_id: target.kind === 'area' ? target.id! : null,
    project_id: target.kind === 'project' ? target.id! : null,
    start_on: target.kind === 'today' ? today(now) : null,
    seen_on: target.kind === 'today' ? today(now) : null, // the server marks it seen too: no dot
    due_on: null,
    remind_at: null,
    done_at: null,
    trashed: false,
    sort_order: null,
    today_order: null,
    checklist_total: 0,
    created_at: now.toISOString(),
  }
}

// Quick add: an empty card at the top of the list with the keyboard up.
// Enter (the keyboard's ✓) adds the to-do to the list at once and closes the
// card; Esc or a tap outside closes it, keeping what was typed. When the
// server refuses, the row goes, a toast says so, and the draft waits: it shows in this card (or the next one of this target) once
// the card is empty, one at a time, never mixed into a draft being typed.
// Editing it takes it into the card; Enter sends it again.
export function NewTodoCard({ target, onDone }: { target: Target; onDone(): void }) {
  const qc = useQueryClient()
  const key = keyOf(target)
  const k = JSON.stringify(target)
  const ref = useRef<HTMLTextAreaElement>(null)
  const [title, setTitle] = useState('')
  const [notes, setNotes] = useState('')
  useSyncExternalStore(subscribe, () => version)
  const back = !title && !notes ? failed.get(k)?.[0] : undefined // a refused draft, shown while the card is empty
  useEffect(() => {
    cards.set(k, (cards.get(k) ?? 0) + 1)
    return () => void cards.set(k, cards.get(k)! - 1)
  }, [k])
  const { mutate } = useMutation({
    mutationFn: (t: Todo) => createTodo(t.title, t.notes, target),
    onMutate: async (t: Todo) => {
      await qc.cancelQueries({ queryKey: key })
      edit(qc, key, (rows) => [t, ...rows])
    },
    onSuccess: (saved, t) => edit(qc, key, (rows) => rows.map((r) => (r.id === t.id ? saved : r))),
    onError: (_e, t) => {
      edit(qc, key, (rows) => rows.filter((r) => r.id !== t.id))
      failed.set(k, [...(failed.get(k) ?? []), { title: t.title, notes: t.notes }])
      changed()
      showToast(cards.get(k) ? "Couldn't save. Try again." : `Couldn't save “${t.title}”. Tap + to try again.`)
    },
    onSettled: () => refetchWhenIdle(qc),
  })
  useFocusOnMount(ref)
  useEffect(() => {
    ref.current?.scrollIntoView({ block: 'nearest' })
  }, [])

  // Typing in a shown draft takes it into the card.
  const change = (field: 'title' | 'notes', value: string) => {
    if (back) {
      take(k)
      setTitle(back.title)
      setNotes(back.notes)
    }
    ;(field === 'title' ? setTitle : setNotes)(value)
  }
  const save = () => {
    const d = back ?? { title, notes }
    if (!d.title.trim()) return false
    if (back) take(k)
    mutate(draftTodo(d.title.trim(), d.notes, target))
    if (target.kind === 'inbox' && !location.pathname.startsWith('/inbox')) showToast('Added to the Inbox.')
    setTitle('')
    setNotes('')
    return true
  }
  const close = () => {
    save()
    onDone()
  }

  return (
    <>
      <div aria-hidden="true" onClick={close} className="fixed inset-0 z-20 bg-bg-dim/60" />
      <section
        aria-label="New To-Do"
        onKeyDown={(e) => e.key === 'Escape' && close()}
        data-card
        className="relative z-30 -mx-4 mt-5 scroll-mb-24 rounded-2xl bg-bg1 px-4 pt-[9px] pb-3"
      >
        <div className="flex items-start">
          <span aria-hidden="true" className="-mr-1 -ml-[11px] grid size-11 shrink-0 place-items-center">
            <span className="size-4 rounded-[4px] border-[1.5px] border-bg5" />
          </span>
          <textarea
            ref={ref}
            autoFocus
            aria-label="Title"
            placeholder="New To-Do"
            rows={1}
            enterKeyHint="done"
            value={back?.title ?? title}
            onChange={(e) => change('title', e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== 'Enter') return
              e.preventDefault()
              if (!save()) return
              e.currentTarget.blur()
              onDone()
            }}
            className="mt-[11px] min-w-0 flex-1 resize-none bg-transparent text-[17px] leading-[22px] outline-none placeholder:text-grey1 [field-sizing:content]"
          />
        </div>
        <textarea
          aria-label="Notes"
          placeholder="Notes"
          rows={1}
          value={back?.notes ?? notes}
          onChange={(e) => change('notes', e.target.value)}
          className="ml-[34px] block w-[calc(100%-34px)] resize-none bg-transparent text-[16px] leading-[21px] outline-none placeholder:text-grey1 [field-sizing:content]"
        />
        <div className="mt-[35px] ml-[34px] flex h-11 items-center gap-1.5 text-[16px]">
          {target.kind === 'today' && (
            <>
              <ListIcon name="today" size={18} />
              Today
            </>
          )}
          {target.kind === 'someday' && (
            <>
              <ListIcon name="someday" size={18} />
              Someday
            </>
          )}
        </div>
      </section>
    </>
  )
}
