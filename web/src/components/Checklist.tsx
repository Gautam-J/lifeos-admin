import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Check, Plus, X } from 'lucide-react'
import { useState } from 'react'
import { addChecklistItem, deleteChecklistItem, setChecklistItem, type ChecklistItem } from '../api'
import { todoQuery } from '../queries'
import { refetchWhenIdle } from '../useAct'
import { showToast } from './Toast'

type Op =
  | { type: 'add'; item: ChecklistItem } // item: the new one, with a negative id until the server answers
  | { type: 'set'; item: ChecklistItem; patch: { title?: string; done?: boolean } } // item: as it was
  | { type: 'delete'; item: ChecklistItem }
let temps = 0

// The checklist of a card: round boxes, a tap on the text renames, "+" adds,
// ✕ on the last focused item deletes. Each change shows at once and goes
// back with a toast when the server refuses it.
export function Checklist({ todoId, startAdding = false }: { todoId: number; startAdding?: boolean }) {
  const qc = useQueryClient()
  const { queryKey } = todoQuery(todoId)
  const { data } = useQuery(todoQuery(todoId))
  const edit = (f: (items: ChecklistItem[]) => ChecklistItem[]) => qc.setQueryData(queryKey, (d) => d && { ...d, checklist: f(d.checklist) })
  const { mutate } = useMutation({
    mutationFn: (op: Op) =>
      op.type === 'add'
        ? addChecklistItem(todoId, op.item.title)
        : op.type === 'set'
          ? setChecklistItem(op.item.id, op.patch)
          : deleteChecklistItem(op.item.id).then(() => op.item),
    onMutate: async (op: Op) => {
      await qc.cancelQueries({ queryKey })
      const index = data?.checklist.findIndex((i) => i.id === op.item.id) ?? -1
      if (op.type === 'add') edit((items) => [...items, op.item])
      if (op.type === 'set') edit((items) => items.map((i) => (i.id === op.item.id ? { ...i, ...op.patch } : i)))
      if (op.type === 'delete') edit((items) => items.filter((i) => i.id !== op.item.id))
      return index
    },
    onSuccess: (saved: ChecklistItem, op: Op) => op.type !== 'delete' && edit((items) => items.map((i) => (i.id === op.item.id ? saved : i))),
    onError: (_e, op: Op, index?: number) => {
      if (op.type === 'add') edit((items) => items.filter((i) => i.id !== op.item.id))
      if (op.type === 'set') edit((items) => items.map((i) => (i.id === op.item.id ? op.item : i)))
      if (op.type === 'delete') edit((items) => items.toSpliced(Math.max(0, index ?? 0), 0, op.item))
      showToast("Couldn't save. Try again.")
    },
    onSettled: () => refetchWhenIdle(qc),
  })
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
        {data?.checklist.map((item) => (
          <li key={item.id} className="flex items-center border-b border-white/10">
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
              <span className={`grid size-[15px] place-items-center rounded-full border-[1.5px] ${item.done ? 'border-[#4a80ec] bg-[#4a80ec]' : 'border-[#6f737b]'}`}>
                {item.done && <Check size={10} strokeWidth={4} />}
              </span>
            </button>
            <Title item={item} onFocus={() => setActive(item.id)} onRename={(title) => mutate({ type: 'set', item, patch: { title } })} />
            {active === item.id && item.id > 0 && (
              <button
                type="button"
                aria-label={`Delete ${item.title}`}
                onClick={() => mutate({ type: 'delete', item })}
                className="-mr-3 grid size-11 shrink-0 place-items-center text-[#8b8f97]"
              >
                <X size={16} />
              </button>
            )}
          </li>
        ))}
      </ul>
      {adding ? (
        <input
          autoFocus
          aria-label="New checklist item"
          enterKeyHint="done"
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && add()}
          onBlur={() => {
            add()
            setAdding(false)
          }}
          className="h-11 w-full bg-transparent text-[16px] outline-none placeholder:text-[#717782]"
          placeholder="New item"
        />
      ) : (
        <button type="button" aria-label="Add checklist item" onClick={() => setAdding(true)} className="-ml-[14px] grid size-11 place-items-center text-[#8b8f97]">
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
    <input
      aria-label={`Rename ${item.title}`}
      readOnly={item.id < 0}
      enterKeyHint="done"
      value={draft ?? item.title}
      onFocus={onFocus}
      onChange={(e) => setDraft(e.target.value)}
      onKeyDown={(e) => e.key === 'Enter' && e.currentTarget.blur()}
      onBlur={save}
      className={`h-11 min-w-0 flex-1 bg-transparent text-[16px] outline-none ${item.done ? 'text-[#8b8f97] line-through' : ''}`}
    />
  )
}
