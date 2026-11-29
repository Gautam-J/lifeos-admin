import { useQuery } from '@tanstack/react-query'
import { Bell, Check, File, Flag, List, X } from 'lucide-react'
import { shortDate, todayIST } from '../dates'
import { sidebarQuery } from '../queries'
import type { Todo } from '../types'
import { useAct } from '../useAct'

const GRAY = '#8e8e93'

// A row as in Things: the checkbox, the title on one line and its small icons; with showArea, the area under it.
export function TodoRow({ todo, showArea, onOpen }: { todo: Todo; showArea?: boolean; onOpen(): void }) {
  const act = useAct()
  const { data } = useQuery(sidebarQuery())
  const closed = todo.status !== 'open'
  const area = showArea ? data?.areas.find((a) => a.id === todo.area_id || a.projects.some((p) => p.id === todo.project_id)) : undefined
  const today = todayIST(new Date())
  return (
    <div className="flex min-h-11 items-center">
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
          {todo.status === 'canceled' && <X size={12} strokeWidth={3} color={GRAY} />}
        </span>
      </button>
      <button type="button" onClick={onOpen} className={`min-w-0 flex-1 py-[3px] text-left ${closed ? 'text-[#8e8e93]' : ''}`}>
        <span className="flex items-center gap-1 text-[17px] leading-[22px]">
          <span className={`truncate ${closed ? 'line-through' : ''}`}>{todo.title}</span>
          <span className="flex shrink-0 items-center gap-1 text-[#8e8e93]">
            {todo.remind_at && (
              <>
                <Bell size={12} fill="currentColor" />
                <span className="sr-only">, reminder</span>
              </>
            )}
            {todo.notes && (
              <>
                <File size={12} />
                <span className="sr-only">, notes</span>
              </>
            )}
            {todo.checklist_total > 0 && (
              <>
                <List size={13} />
                <span className="sr-only">, checklist</span>
              </>
            )}
          </span>
          {todo.due_on && (
            <span
              className={`flex shrink-0 items-center gap-0.5 text-[13px] ${todo.due_on <= today && !closed ? 'text-[#ff453a]' : 'text-[#8e8e93]'}`}
            >
              <Flag size={12} />
              <span className="sr-only">, deadline </span>
              {shortDate(todo.due_on, today)}
            </span>
          )}
        </span>
        {area && (
          <span className="block truncate text-[14px] leading-[18px] text-[#8e8e93]">
            {area.emoji} {area.name}
          </span>
        )}
      </button>
      {todo.trashed && (
        <button
          type="button"
          aria-label={`Restore ${todo.title}`}
          onClick={() => act(todo, { type: 'restore' })}
          className="-mr-3 h-11 shrink-0 px-3 text-[15px] text-[#6d9bf5]"
        >
          Restore
        </button>
      )}
    </div>
  )
}

export function TodoList({ todos, showArea }: { todos: Todo[]; showArea?: boolean }) {
  return (
    <ul>
      {todos.map((t) => (
        <li key={t.id}>
          {/* shortcut: a tap opens nothing until Task 13 opens the card in place */}
          <TodoRow todo={t} showArea={showArea} onOpen={() => {}} />
        </li>
      ))}
    </ul>
  )
}
