import { Check, X } from 'lucide-react'
import type { Todo } from '../types'
import { useAct } from '../useAct'

// The box of a row and of its card: a tap ticks or reopens the to-do. A
// repeat template's is off: its copies are ticked, not the template.
export function TodoCheckbox({ todo }: { todo: Todo }) {
  const act = useAct()
  const closed = todo.status !== 'open'
  const someday = !closed && todo.list === 'someday'
  return (
    <button
      type="button"
      role="checkbox"
      aria-checked={todo.status === 'canceled' ? 'mixed' : closed}
      aria-label={todo.status === 'canceled' ? `${todo.title}, canceled` : todo.title}
      disabled={!!todo.repeat}
      onClick={() => act(todo, { type: closed ? 'reopen' : 'complete' })}
      // 44 × 44 to tap; it reaches 4 px under the title so the box and the title stay where Things has them.
      className="relative z-10 -mr-1 -ml-[11px] grid size-11 shrink-0 place-items-center"
    >
      {/* An open Someday to-do has a dashed box, as in Things. */}
      <span
        data-someday={someday || undefined}
        className={`grid size-4 place-items-center rounded-[4px] border-[1.5px] ${todo.status === 'done' ? 'border-green bg-green text-bg0' : 'border-bg5'} ${someday ? 'border-dashed' : ''}`}
      >
        {todo.status === 'done' && <Check size={12} strokeWidth={3.5} />}
        {todo.status === 'canceled' && <X size={12} strokeWidth={3} color="var(--color-grey2)" />}
      </span>
    </button>
  )
}
