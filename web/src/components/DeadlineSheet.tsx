import type { Action, Todo } from '../types'
import { Sheet } from './Sheet'
import { Calendar } from './WhenSheet'

// The deadline (the flag): a day, no time. No todo (bulk): no check; Remove always shows.
export function DeadlineSheet({ todo, open, onClose, onPick }: { todo?: Todo; open: boolean; onClose(): void; onPick(a: Action): void }) {
  return (
    <Sheet title="Deadline" open={open} onClose={onClose}>
      <div className="overflow-y-auto px-5 pb-4">
        <Calendar selected={todo?.due_on ?? null} onPick={(d) => onPick({ type: 'deadline', date: d })} />
      </div>
      {(!todo || todo.due_on) && (
        <div className="shrink-0 px-4 pb-4">
          <button
            type="button"
            onClick={() => onPick({ type: 'deadline', date: null })}
            className="h-11 w-full rounded-full bg-bg-visual-red font-semibold text-red active:bg-bg3"
          >
            Remove deadline
          </button>
        </div>
      )}
    </Sheet>
  )
}
