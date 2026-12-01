import { useEffect, useState } from 'react'
import { QUADRANTS, QuadrantIcon, quadrantOf } from '../quadrants'
import type { Action, Todo } from '../types'
import { Sheet } from './Sheet'

type Flag = 'urgent' | 'important'
type Draft = Partial<Record<Flag, boolean | null>>

const ROWS: { flag: Flag; yes: string; no: string }[] = [
  { flag: 'urgent', yes: 'Urgent', no: 'Not urgent' },
  { flag: 'important', yes: 'Important', no: 'Not important' },
]

// The two flags, each yes, "not" or not set. Not set never means "not".
// The result line shows the quadrant they give; nobody picks a quadrant.
export function FlagControl({ value, onTap }: { value: Draft; onTap(flag: Flag, v: boolean): void }) {
  const q = quadrantOf(value.urgent, value.important)
  return (
    <div className="space-y-2">
      {ROWS.map(({ flag, yes, no }) => (
        <div key={flag} role="group" aria-label={yes} className="grid grid-cols-2 gap-2">
          {[true, false].map((v) => (
            <button
              key={String(v)}
              type="button"
              aria-pressed={value[flag] === v}
              onClick={() => onTap(flag, v)}
              className={`h-11 rounded-full border text-[17px] font-semibold ${value[flag] === v ? 'border-transparent bg-bg-visual-green text-fg1' : 'border-bg5 text-grey2 active:bg-bg3'}`}
            >
              {v ? yes : no}
            </button>
          ))}
        </div>
      ))}
      <p data-result className="flex h-8 items-center justify-center gap-1.5 text-[16px] text-grey2">
        {q ? (
          <>
            <QuadrantIcon q={q} size={16} />→ {QUADRANTS[q].name}
          </>
        ) : (
          'Unsorted'
        )}
      </p>
    </div>
  )
}

// The flags of one to-do (the card) or of the selected ones (bulk: no todo,
// nothing chosen at first). Done sends only the flags that were touched.
// A second tap on a chosen flag clears it on the card; in bulk it untouches it.
export function FlagsSheet({ todo, open, onClose, onPick }: { todo?: Todo; open: boolean; onClose(): void; onPick(a: Action): void }) {
  const [draft, setDraft] = useState<Draft>({})
  useEffect(() => {
    if (open) setDraft({})
  }, [open])
  const base: Draft = todo ? { urgent: todo.urgent ?? null, important: todo.important ?? null } : {}
  const shown: Draft = { ...base, ...draft }
  const tap = (flag: Flag, v: boolean) =>
    setDraft((d) => {
      const next = { ...d }
      if (shown[flag] !== v) next[flag] = v
      else if (todo) next[flag] = null
      else delete next[flag]
      if (todo && next[flag] === base[flag]) delete next[flag] // back to what it was: nothing to send
      return next
    })
  const done = () => {
    if (Object.keys(draft).length > 0) onPick({ type: 'flags', ...draft })
    onClose()
  }
  return (
    <Sheet title="Urgent / Important" open={open} onClose={onClose}>
      <div className="px-4 pb-4">
        <FlagControl value={shown} onTap={tap} />
        <button type="button" onClick={done} className="mt-2 h-11 w-full rounded-full bg-bg3 text-[17px] font-semibold active:bg-bg5">
          Done
        </button>
      </div>
    </Sheet>
  )
}
