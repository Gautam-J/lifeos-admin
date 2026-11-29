import { useSyncExternalStore } from 'react'
import type { Todo } from '../types'
import { useAct } from '../useAct'

// "Moved to Trash · Undo" for 5 s after a trash (useAct raises it). One at a time.
let trashed: Todo | null = null
let timer: ReturnType<typeof setTimeout> | undefined
const listeners = new Set<() => void>()
const subscribe = (l: () => void) => {
  listeners.add(l)
  return () => listeners.delete(l)
}

// showUndo(todo) shows the bar for that trashed to-do; showUndo(null) hides it.
export function showUndo(todo: Todo | null) {
  clearTimeout(timer)
  trashed = todo
  listeners.forEach((l) => l())
  if (todo) timer = setTimeout(() => showUndo(null), 5000)
}

export function UndoBar() {
  const todo = useSyncExternalStore(subscribe, () => trashed)
  const act = useAct()
  return (
    <div
      role="status"
      aria-live="polite"
      className="pointer-events-none fixed right-[calc(env(safe-area-inset-right)+84px)] bottom-[calc(env(safe-area-inset-bottom)+14px)] left-[calc(env(safe-area-inset-left)+16px)] z-40"
    >
      {todo && (
        <div className="pointer-events-auto flex h-[50px] items-center justify-between rounded-full bg-[#3a3f4a] pr-1.5 pl-5 text-[15px] text-white shadow-[0_4px_14px_rgba(0,0,0,0.5)]">
          Moved to Trash
          <button
            type="button"
            onClick={() => {
              showUndo(null)
              act(todo, { type: 'restore' })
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
