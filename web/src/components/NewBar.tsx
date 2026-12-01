import { isNew, todayIST } from '../dates'
import type { Todo } from '../types'
import { useActMany } from '../useAct'

// Today's "You have N new to-dos" bar. OK marks them all seen in one bulk call.
export function NewBar({ todos }: { todos: Todo[] }) {
  const actMany = useActMany()
  const today = todayIST(new Date())
  const fresh = todos.filter((t) => t.id > 0 && isNew(t, today)).slice(0, 500) // the bulk limit
  if (fresh.length === 0) return null
  return (
    <div role="status" className="mb-4 flex items-center gap-3 rounded-xl bg-bg-visual-yellow py-2 pr-2 pl-4 text-[17px] text-yellow">
      <span className="flex-1">
        You have <b>{fresh.length}</b> new to-do{fresh.length === 1 ? '' : 's'}
      </span>
      <button type="button" onClick={() => actMany(fresh, { type: 'seen' })} className="h-11 rounded-lg bg-yellow px-4 font-semibold text-bg0 active:opacity-80">
        OK
      </button>
    </div>
  )
}
