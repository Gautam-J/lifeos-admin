import { useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { Check, Menu, Plus, X } from 'lucide-react'
import { useState } from 'react'
import { addChecklistItem, deleteChecklistItem, setChecklistItem, type ChecklistItem } from '../api'
import { todoQuery } from '../queries'
import type { Todo } from '../types'
import { refetchWhenIdle } from '../useAct'
import { useReorder } from '../useReorder'
import { SortableList } from './Sortable'
import { showToast } from './Toast'

export type Op =
  | { type: 'add'; item: ChecklistItem } // item: the new one, with a negative id until the server answers
  | { type: 'set'; item: ChecklistItem; patch: { title?: string; done?: boolean } } // item: as it was
  | { type: 'delete'; item: ChecklistItem }
let temps = 0

// Each optimistic write of an item is a version v that remembers the item
// it replaced, as in useAct: an answer or a refusal touches the item only
// while its own version shows, so a newer pending change to the same item
// stays. A refusal under a newer version takes back only its own fields.
type Item = ChecklistItem & { v?: number }
let versions = 0
const replaced = new Map<number, Item | undefined>()
const refused = new Set<number>()
function before(v: number): Item | undefined {
  let t = replaced.get(v)
  while (t?.v && refused.has(t.v)) t = replaced.get(t.v)
  return t
}

// The mutation of the checklist, apart so it can be tested without React.
export function checklistOptions(qc: QueryClient, todo: Todo) {
  const { queryKey } = todoQuery(todo.id)
  // An item added before the checklist has loaded still shows: the to-do's entry starts from the card's to-do.
  const edit = (f: (items: Item[]) => Item[]) => qc.setQueryData(queryKey, (d) => ({ todo: d?.todo ?? todo, checklist: f(d?.checklist ?? []) }))
  const current = (id: number): Item | undefined => qc.getQueryData(queryKey)?.checklist.find((i) => i.id === id)
  return {
    mutationKey: ['checklist'],
    mutationFn: (op: Op) =>
      op.type === 'add'
        ? addChecklistItem(todo.id, op.item.title)
        : op.type === 'set'
          ? setChecklistItem(op.item.id, op.patch)
          : deleteChecklistItem(op.item.id).then(() => op.item),
    onMutate: async (op: Op) => {
      await qc.cancelQueries({ queryKey })
      const v = ++versions
      const old = current(op.item.id)
      const index = qc.getQueryData(queryKey)?.checklist.findIndex((i) => i.id === op.item.id) ?? -1
      replaced.set(v, old)
      if (op.type === 'add') edit((items) => [...items, { ...op.item, v }])
      if (op.type === 'set') edit((items) => items.map((i) => (i.id === op.item.id ? { ...i, ...op.patch, v } : i)))
      if (op.type === 'delete') edit((items) => items.filter((i) => i.id !== op.item.id))
      return { v, index }
    },
    onSuccess: (saved: ChecklistItem, op: Op, ctx?: { v: number }) => {
      if (op.type !== 'delete') edit((items) => items.map((i) => (i.id === op.item.id && i.v === ctx?.v ? saved : i)))
    },
    onError: (_e: unknown, op: Op, ctx?: { v: number; index: number }) => {
      if (!ctx) return showToast("Couldn't save. Try again.")
      refused.add(ctx.v)
      if (op.type === 'add') edit((items) => items.filter((i) => i.id !== op.item.id))
      if (op.type === 'set') {
        const old = replaced.get(ctx.v)
        const fields = Object.keys(op.patch) as (keyof typeof op.patch)[]
        const patch = op.patch
        edit((items) =>
          items.map((i) => {
            if (i.id !== op.item.id || !old) return i
            if (i.v === ctx.v) return before(ctx.v) ?? i
            // A newer change is pending on it: take back only this change's fields, where they still show.
            const back = { ...i }
            for (const k of fields) if (i[k] === patch[k]) Object.assign(back, { [k]: old[k] })
            return back
          }),
        )
      }
      if (op.type === 'delete' && !current(op.item.id)) {
        const item = replaced.get(ctx.v) ?? op.item
        edit((items) => items.toSpliced(Math.max(0, ctx.index), 0, item))
      }
      showToast("Couldn't save. Try again.")
    },
    onSettled: () => {
      if (qc.isMutating({ mutationKey: ['checklist'] }) <= 1) {
        replaced.clear() // nothing left to roll back
        refused.clear()
      }
      refetchWhenIdle(qc)
    },
  }
}

// The checklist of a card: round boxes, a tap on the text renames, "+" adds,
// ✕ on the last focused item deletes, ≡ drags an item. Each change shows at
// once and goes back with a toast when the server refuses it.
export function Checklist({ todo, startAdding = false }: { todo: Todo; startAdding?: boolean }) {
  const todoId = todo.id
  const qc = useQueryClient()
  const { data } = useQuery(todoQuery(todoId))
  const { mutate } = useMutation(checklistOptions(qc, todo))
  const reorder = useReorder('checklist', todoQuery(todoId).queryKey)
  const [active, setActive] = useState<number | null>(null)
  const [adding, setAdding] = useState(startAdding)
  const [draft, setDraft] = useState('')

  const add = () => {
    const title = draft.trim()
    if (!title) return
    const sort = Math.max(0, ...(data?.checklist ?? []).map((i) => i.sort_order)) + 1
    mutate({ type: 'add', item: { id: -++temps, todo_id: todoId, title, done: false, sort_order: sort } })
    setDraft('')
  }
  return (
    <div className="mt-1 ml-[34px]">
      <ul aria-label="Checklist">
        <SortableList items={data?.checklist ?? []} id={(i) => i.id} onReorder={reorder} handle>
          {(item, drag) => (
            <li ref={drag.ref} style={drag.style} className={`flex items-start border-b border-white/10 ${drag.dragging ? 'bg-bg3' : ''}`}>
              {/* a new item waits for its id before it can change */}
              <button
                type="button"
                role="checkbox"
                aria-checked={item.done}
                aria-label={item.title}
                disabled={item.id < 0}
                onClick={() => mutate({ type: 'set', item, patch: { done: !item.done } })}
                className="-ml-[14px] grid size-11 shrink-0 place-items-center"
              >
                <span className={`grid size-[15px] place-items-center rounded-full border-[1.5px] ${item.done ? 'border-green bg-green text-bg0' : 'border-bg5'}`}>
                  {item.done && <Check size={10} strokeWidth={4} />}
                </span>
              </button>
              <Title item={item} onFocus={() => setActive(item.id)} onRename={(title) => mutate({ type: 'set', item, patch: { title } })} />
              {active === item.id && item.id > 0 && (
                <button
                  type="button"
                  aria-label={`Delete ${item.title}`}
                  onClick={() => mutate({ type: 'delete', item })}
                  className="grid size-11 shrink-0 place-items-center text-grey1"
                >
                  <X size={16} />
                </button>
              )}
              <button
                type="button"
                aria-label={`Reorder ${item.title}`}
                disabled={item.id < 0}
                {...drag.handleProps}
                className="drag-row -mr-3 grid size-11 shrink-0 place-items-center rounded-lg text-grey1 outline-none focus-visible:ring-2 focus-visible:ring-blue"
              >
                <Menu size={16} />
              </button>
            </li>
          )}
        </SortableList>
      </ul>
      {adding ? (
        <textarea
          autoFocus
          aria-label="New checklist item"
          rows={1}
          enterKeyHint="done"
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key !== 'Enter') return
            e.preventDefault()
            add()
          }}
          onBlur={() => {
            add()
            setAdding(false)
          }}
          className="block w-full resize-none bg-transparent py-[11px] text-[16px] leading-[22px] outline-none placeholder:text-grey1 [field-sizing:content]"
          placeholder="New item"
        />
      ) : (
        <button type="button" aria-label="Add checklist item" onClick={() => setAdding(true)} className="-ml-[14px] grid size-11 place-items-center text-grey1">
          <Plus size={18} />
        </button>
      )}
    </div>
  )
}

// The text of an item: edits in place, saved on blur or Enter; a blank text goes back to the old one.
function Title({ item, onFocus, onRename }: { item: ChecklistItem; onFocus(): void; onRename(title: string): void }) {
  const [draft, setDraft] = useState<string | null>(null) // null: not edited, shows the item as it is
  const save = () => {
    const title = draft?.trim()
    if (title && title !== item.title) onRename(title)
    setDraft(null)
  }
  return (
    // a text area that grows, so a long item wraps instead of being cut off
    <textarea
      aria-label={`Rename ${item.title}`}
      readOnly={item.id < 0}
      rows={1}
      enterKeyHint="done"
      value={draft ?? item.title}
      onFocus={onFocus}
      onChange={(e) => setDraft(e.target.value)}
      onKeyDown={(e) => {
        if (e.key !== 'Enter') return
        e.preventDefault()
        e.currentTarget.blur()
      }}
      onBlur={save}
      className={`min-w-0 flex-1 resize-none bg-transparent py-[11px] text-[16px] leading-[22px] outline-none [field-sizing:content] ${item.done ? 'text-grey0 line-through' : ''}`}
    />
  )
}
