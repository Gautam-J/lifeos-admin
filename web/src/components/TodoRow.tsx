import { useQuery, type QueryKey } from '@tanstack/react-query'
import { Bell, File, Flag, List, RotateCw } from 'lucide-react'
import { useEffect } from 'react'
import { useLocation } from 'react-router'
import { deadlineText, isNew, listOf, todayIST } from '../dates'
import { placeOf } from '../place'
import { PlaceIcon } from './PlaceIcon'
import { QuadrantMark } from '../quadrants'
import { sidebarQuery } from '../queries'
import { useScreenSelection } from '../selection'
import type { Todo } from '../types'
import { useAct, useScreenKeep } from '../useAct'
import { useReorder } from '../useReorder'
import { ListIcon } from './ListIcon'
import { RepeatIcon } from './RepeatLine'
import { SortableList, type Drag } from './Sortable'
import { TodoCard } from './TodoCard'
import { TodoCheckbox } from './TodoCheckbox'

// A row as in Things: the checkbox, ★ when it is also in Today (outside
// Today), the title on one line with its small icons, the deadline on the
// right, and its project or area under it unless hidePlace (the screen or a
// header names it). badge: Upcoming's date before the title ("13/12").
// In selection mode a tap anywhere on the row (the checkbox too) selects it,
// and its circle shows on the right. A repeat template (Upcoming's
// projection) has a blue ↻ before its title and is not selectable; a copy
// has a grey ↻ after it.
export function TodoRow({
  todo,
  hidePlace,
  hideQuadrant,
  badge,
  onOpen,
}: {
  todo: Todo
  hidePlace?: boolean
  hideQuadrant?: boolean // a quadrant list's header names it
  badge?: string
  onOpen(): void
}) {
  const act = useAct()
  const sel = useScreenSelection()
  const selecting = !!sel?.on
  const selectable = selecting && !todo.repeat
  const selected = selectable && sel.ids.has(todo.id)
  const { data } = useQuery(sidebarQuery())
  const path = useLocation().pathname
  const closed = todo.status !== 'open'
  const place = hidePlace ? null : placeOf(todo, data)
  const today = todayIST(new Date())
  const star = listOf(todo, today) === 'today' && path !== '/today'
  const deadline = todo.due_on && deadlineText(todo.due_on, today)
  const fresh = isNew(todo, today)
  const open = () => {
    if (fresh) act(todo, { type: 'seen' }) // opening clears its dot
    onOpen()
  }
  return (
    <div
      onClick={selectable ? () => sel.toggle(todo.id) : undefined}
      className={`drag-row flex min-h-11 items-center rounded-lg ${selected ? 'bg-bg-visual-blue' : ''}`}
    >
      {selecting ? (
        <span inert className="pointer-events-none contents">
          <TodoCheckbox todo={todo} />
        </span>
      ) : (
        <TodoCheckbox todo={todo} />
      )}
      <button
        type="button"
        data-todo={todo.id}
        aria-pressed={selectable ? selected : undefined}
        onClick={selecting ? undefined : open} // in selection mode the row's click selects
        className={`flex min-w-0 flex-1 items-center gap-2 self-stretch py-[3px] text-left ${closed ? 'text-grey0' : ''}`}
      >
        {badge && <span className="shrink-0 rounded-[6px] bg-bg3 px-1.5 text-[15px] leading-6 text-grey2 tabular-nums">{badge}</span>}
        <span className="min-w-0 flex-1">
          <span className="flex items-center gap-1 text-[17px] leading-[22px]">
            {todo.repeat && (
              <>
                <RepeatIcon />
                <span className="sr-only">Repeating: </span>
              </>
            )}
            {star && (
              <span data-today className="shrink-0">
                <ListIcon name="today" size={13} />
                <span className="sr-only">Today: </span>
              </span>
            )}
            {fresh && path === '/today' && (
              <span data-new className="mx-0.5 size-2 shrink-0 rounded-full bg-yellow">
                <span className="sr-only">New: </span>
              </span>
            )}
            {!hideQuadrant && <QuadrantMark todo={todo} />}
            <span className={`truncate ${closed ? 'line-through' : ''}`}>{todo.title}</span>
            <span className="flex shrink-0 items-center gap-1 text-grey2">
              {todo.repeat_of != null && (
                <>
                  <RotateCw size={12} strokeWidth={2.5} />
                  <span className="sr-only">, repeat copy</span>
                </>
              )}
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
            {deadline && (
              <span className={`ml-auto flex shrink-0 items-center gap-1 pl-1 text-[14px] ${deadline.late && !closed ? 'text-red' : 'text-grey2'}`}>
                <Flag size={13} fill="currentColor" />
                <span className="sr-only">, deadline </span>
                {deadline.short}
              </span>
            )}
          </span>
          {place && (
            <span className="flex items-center gap-1 text-[14px] leading-[18px] text-grey2">
              <PlaceIcon kind={place.kind} icon={place.icon} color={place.icon_color} size={13} />
              <span className="truncate">{place.name}</span>
            </span>
          )}
        </span>
        {selectable && (
          <span aria-hidden="true" className={`mr-1 grid size-6 shrink-0 place-items-center rounded-full border-2 ${selected ? 'border-blue' : 'border-bg5'}`}>
            {selected && <span className="size-3.5 rounded-full bg-blue" />}
          </span>
        )}
      </button>
      {todo.trashed && !todo.repeat && (
        <button
          type="button"
          aria-label={`Restore ${todo.title}`}
          onClick={() => act(todo, { type: 'restore' })}
          className="-mr-3 h-11 shrink-0 px-3 text-[15px] text-blue"
        >
          Restore
        </button>
      )}
    </div>
  )
}

// The rows of a list. A tap on a row opens its card in place; the screen's
// keep holds which one is open. A new row has a negative id until the
// server answers: inert, it takes no tap, key or focus until then.
// reorder: the rows drag (decision 17) and the order is saved as kind, in
// the cached data of key; not while a card is open, nor in selection mode.
export function TodoList({
  todos,
  hidePlace,
  hideQuadrant,
  badge,
  reorder,
}: {
  todos: Todo[]
  hidePlace?: boolean
  hideQuadrant?: boolean
  badge?: (t: Todo) => string | null
  reorder?: { kind: 'todos' | 'today'; key: QueryKey }
}) {
  const keep = useScreenKeep()
  const selecting = !!useScreenSelection()?.on
  // Selection mode closes the open card.
  useEffect(() => {
    if (selecting && keep?.open != null) keep.setOpen(null)
  }, [selecting, keep])
  const save = useReorder(reorder?.kind ?? 'todos', reorder?.key ?? [])
  const row = (t: Todo, drag?: Drag) => (
    <li
      key={t.id}
      ref={drag?.ref}
      style={drag?.style}
      {...drag?.handleProps}
      inert={t.id < 0}
      className={`rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-blue ${drag?.dragging ? 'bg-bg1 shadow-lg shadow-black/60' : ''}`}
    >
      {keep?.open === t.id ? (
        <TodoCard
          todo={t}
          onClose={() => {
            keep.setOpen(null)
            // The focus goes back to the row, or to the screen's title when the row has left the list.
            requestAnimationFrame(() => (document.querySelector<HTMLElement>(`[data-todo="${t.id}"]`) ?? document.querySelector<HTMLElement>('main h1'))?.focus({ preventScroll: true }))
          }}
        />
      ) : (
        <TodoRow todo={t} hidePlace={hidePlace} hideQuadrant={hideQuadrant} badge={badge?.(t) ?? undefined} onOpen={() => keep?.setOpen(t.id)} />
      )}
    </li>
  )
  // A list that does not drag (the Logbook's hundreds of rows) skips the drag machinery.
  return (
    <ul>
      {reorder ? (
        <SortableList items={todos} id={(t) => t.id} onReorder={save} disabled={keep?.open != null || selecting}>
          {row}
        </SortableList>
      ) : (
        todos.map((t) => row(t))
      )}
    </ul>
  )
}
