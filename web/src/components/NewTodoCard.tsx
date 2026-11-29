import { useMutation, useQueryClient, type QueryClient, type QueryKey } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { today } from '../actions'
import { createTodo } from '../api'
import type { Target, Todo } from '../types'
import { refetchWhenIdle } from '../useAct'
import { ListIcon } from './ListIcon'
import { showToast } from './Toast'

let temps = 0

// The query whose screen shows new to-dos of target; the server puts them last (no sort_order).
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
    due_on: null,
    remind_at: null,
    done_at: null,
    trashed: false,
    sort_order: null,
    checklist_total: 0,
    created_at: now.toISOString(),
  }
}

// Quick add: an empty card at the top of the list with the keyboard up.
// Enter (the keyboard's ✓) adds the to-do to the list at once and leaves the
// card empty for the next one; Esc or a tap outside closes it, keeping what
// was typed. When the server refuses, the row goes, a toast says so, and the
// text comes back into the card if it is still open and empty.
export function NewTodoCard({ target, onDone }: { target: Target; onDone(): void }) {
  const qc = useQueryClient()
  const key = keyOf(target)
  const ref = useRef<HTMLTextAreaElement>(null)
  const [title, setTitle] = useState('')
  const [notes, setNotes] = useState('')
  const { mutate } = useMutation({
    mutationFn: (t: Todo) => createTodo(t.title, t.notes, target),
    onMutate: async (t: Todo) => {
      await qc.cancelQueries({ queryKey: key })
      edit(qc, key, (rows) => [...rows, t])
    },
    onSuccess: (saved, t) => edit(qc, key, (rows) => rows.map((r) => (r.id === t.id ? saved : r))),
    onError: (_e, t) => {
      edit(qc, key, (rows) => rows.filter((r) => r.id !== t.id))
      showToast("Couldn't save. Try again.")
    },
    onSettled: () => refetchWhenIdle(qc),
  })
  useEffect(() => {
    ref.current?.scrollIntoView({ block: 'nearest' })
  }, [])

  const save = () => {
    if (!title.trim()) return
    const t = draftTodo(title.trim(), notes, target)
    mutate(t, {
      onError: () => {
        setTitle((s) => s || t.title)
        setNotes((s) => s || t.notes)
      },
    })
    if (target.kind === 'inbox' && !location.pathname.startsWith('/inbox')) showToast('Added to the Inbox.')
    setTitle('')
    setNotes('')
    ref.current?.focus()
  }
  const close = () => {
    save()
    onDone()
  }

  return (
    <>
      <div aria-hidden="true" onClick={close} className="fixed inset-0 z-20 bg-black/60" />
      <section
        aria-label="New To-Do"
        onKeyDown={(e) => e.key === 'Escape' && close()}
        data-card className="relative z-30 -mx-4 mt-5 scroll-mb-24 rounded-2xl bg-[#1f2226] px-4 pt-[9px] pb-3"
      >
        <div className="flex items-start">
          <span aria-hidden="true" className="-mr-1 -ml-[11px] grid size-11 shrink-0 place-items-center">
            <span className="size-4 rounded-[4px] border-[1.5px] border-[#5d6067]" />
          </span>
          <textarea
            ref={ref}
            autoFocus
            aria-label="Title"
            placeholder="New To-Do"
            rows={1}
            enterKeyHint="done"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== 'Enter') return
              e.preventDefault()
              save()
            }}
            className="mt-[11px] min-w-0 flex-1 resize-none bg-transparent text-[17px] leading-[22px] outline-none placeholder:text-[#717782] [field-sizing:content]"
          />
        </div>
        <textarea
          aria-label="Notes"
          placeholder="Notes"
          rows={1}
          value={notes}
          onChange={(e) => setNotes(e.target.value)}
          className="ml-[34px] block w-[calc(100%-34px)] resize-none bg-transparent text-[16px] leading-[21px] outline-none placeholder:text-[#717782] [field-sizing:content]"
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
