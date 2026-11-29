import { Check, X } from 'lucide-react'
import type { Todo } from '../types'
import { useAct } from '../useAct'

// The box of a row and of its card: a tap ticks or reopens the to-do.
export function TodoCheckbox({ todo }: { todo: Todo }) {
  const act = useAct()
  const closed = todo.status !== 'open'
  return (
    <button
      type="button"
      role="checkbox"
      aria-checked={todo.status === 'canceled' ? 'mixed' : closed}
      aria-label={todo.status === 'canceled' ? `${todo.title}, canceled` : todo.title}
      onClick={() => act(todo, { type: closed ? 'reopen' : 'complete' })}
      // 44 × 44 to tap; it reaches 4 px under the title so the box and the title stay where Things has them.
      className="relative z-10 -mr-1 -ml-[11px] grid size-11 shrink-0 place-items-center"
    >
      <span
        className={`grid size-4 place-items-center rounded-[4px] border-[1.5px] ${todo.status === 'done' ? 'border-[#4a80ec] bg-[#4a80ec]' : 'border-[#5d6067]'}`}
      >
        {todo.status === 'done' && <Check size={12} strokeWidth={3.5} />}
        {todo.status === 'canceled' && <X size={12} strokeWidth={3} color="#8e8e93" />}
      </span>
    </button>
  )
}
