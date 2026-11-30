import { useSyncExternalStore } from 'react'
import type { Todo } from '../types'
import { useAct, useActMany } from '../useAct'

// "Moved to Trash · Undo" for 5 s after a trash (useAct raises it), "Moved 3
// to Trash · Undo" after a bulk one (an array). One at a time.
let trashed: Todo | Todo[] | null = null
let timer: ReturnType<typeof setTimeout> | undefined
const listeners = new Set<() => void>()
const subscribe = (l: () => void) => {
  listeners.add(l)
  return () => listeners.delete(l)
}
const set = (todo: Todo | Todo[] | null) => {
  clearTimeout(timer)
  trashed = todo
  listeners.forEach((l) => l())
}

// When Undo goes away, the focus goes to the screen's title, not to the page.
const focusTitle = () => document.querySelector<HTMLElement>('main h1')?.focus({ preventScroll: true })
function hide() {
  const focused = document.activeElement?.closest('[data-undo]')
  set(null)
  if (focused) focusTitle()
}

export function showUndo(todo: Todo | Todo[]) {
  set(todo)
  timer = setTimeout(hide, 5000)
}

// Hides the bar if it is the bar of this to-do (its trash was refused); of a bulk trash, its first to-do.
export function hideUndo(id: number) {
  if (trashed && (Array.isArray(trashed) ? trashed[0] : trashed).id === id) hide()
}

export function UndoBar() {
  const todo = useSyncExternalStore(subscribe, () => trashed)
  const act = useAct()
  const actMany = useActMany()
  return (
    <div
      role="status"
      aria-live="polite"
      className="pointer-events-none fixed right-[calc(env(safe-area-inset-right)+84px)] bottom-[calc(env(safe-area-inset-bottom)+14px)] left-[calc(env(safe-area-inset-left)+16px)] z-40 min-[900px]:left-[336px]"
    >
      {todo && (
        <div
          data-undo
          className="pointer-events-auto flex h-[50px] items-center justify-between rounded-full bg-[#3a3f4a] pr-1.5 pl-5 text-[15px] text-white shadow-[0_4px_14px_rgba(0,0,0,0.5)]"
        >
          {Array.isArray(todo) ? `Moved ${todo.length} to Trash` : 'Moved to Trash'}
          <button
            type="button"
            onClick={() => {
              set(null)
              focusTitle() // also after a tap: iOS does not focus a tapped button
              // if refused, the toast says so and the rows stay in Trash
              if (Array.isArray(todo)) actMany(todo, { type: 'restore' })
              else act(todo, { type: 'restore' })
            }}
            className="h-10 rounded-full px-4 font-semibold text-[#6d9bf5] active:bg-white/10"
          >
            Undo
          </button>
        </div>
      )}
    </div>
  )
}
