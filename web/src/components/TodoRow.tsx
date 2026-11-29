import { useQuery } from '@tanstack/react-query'
import { Bell, File, Flag, List } from 'lucide-react'
import { shortDate, todayIST } from '../dates'
import { sidebarQuery } from '../queries'
import type { Todo } from '../types'
import { useAct, useScreenKeep } from '../useAct'
import { TodoCard } from './TodoCard'
import { TodoCheckbox } from './TodoCheckbox'

// A row as in Things: the checkbox, the title on one line and its small icons; with showArea, the area under it.
export function TodoRow({ todo, showArea, onOpen }: { todo: Todo; showArea?: boolean; onOpen(): void }) {
  const act = useAct()
  const { data } = useQuery(sidebarQuery())
  const closed = todo.status !== 'open'
  const area = showArea ? data?.areas.find((a) => a.id === todo.area_id || a.projects.some((p) => p.id === todo.project_id)) : undefined
  const today = todayIST(new Date())
  return (
    <div className="flex min-h-11 items-center">
      <TodoCheckbox todo={todo} />
      <button type="button" data-todo={todo.id} onClick={onOpen} className={`min-w-0 flex-1 py-[3px] text-left ${closed ? 'text-[#8e8e93]' : ''}`}>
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

// The rows of a list. A tap on a row opens its card in place; the screen's
// keep holds which one is open (new rows, with a negative id until the
// server answers, do not open).
export function TodoList({ todos, showArea }: { todos: Todo[]; showArea?: boolean }) {
  const keep = useScreenKeep()
  return (
    <ul>
      {todos.map((t) => (
        <li key={t.id} className={t.id < 0 ? 'pointer-events-none' : undefined}>
          {keep?.open === t.id ? (
            <TodoCard
              todo={t}
              onClose={() => {
                keep.setOpen(null)
                // The focus goes back to the row, or to the screen's title when the row has left the list.
                requestAnimationFrame(() => (document.querySelector<HTMLElement>(`[data-todo="${t.id}"]`) ?? document.querySelector<HTMLElement>('main h1'))?.focus())
              }}
            />
          ) : (
            <TodoRow todo={t} showArea={showArea} onOpen={() => keep?.setOpen(t.id)} />
          )}
        </li>
      ))}
    </ul>
  )
}
