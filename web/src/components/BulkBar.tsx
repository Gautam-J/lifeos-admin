import { ArrowRight, CalendarDays, CircleCheck, CircleX, Flag, Grid2x2, ListChecks, Trash2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { applyAction } from '../actions'
import { useScreenSelection } from '../selection'
import type { Action, Todo } from '../types'
import { useActMany, useScreenKeep } from '../useAct'
import { DeadlineSheet } from './DeadlineSheet'
import { FlagsSheet } from './FlagsSheet'
import { HeaderMenu } from './HeaderMenu'
import { MoveSheet } from './MoveSheet'
import { showToast } from './Toast'
import { WhenSheet } from './WhenSheet'

const item = 'flex h-11 items-center gap-2 rounded-full px-3 text-[17px] font-semibold active:bg-white/10'

// The bar of selection mode (r2/14): When · Move · Delete · …, over the
// selected rows of the screen. Hidden while nothing is selected. Every action
// ends selection mode; When when its sheet closes, as a day or a reminder
// keeps that sheet open (the card's rule). Closing Move or Deadline without
// a pick keeps the selection. One request takes at most 500 to-dos (the server's limit).
export function BulkBar() {
  const sel = useScreenSelection()
  const keep = useScreenKeep()
  const actMany = useActMany()
  // The rows a sheet acts on, taken when it opens: a When can take them off the list.
  // draft: what the When sheet shows after a pick that keeps it open (a day, a reminder).
  const [sheet, setSheet] = useState<{ kind: 'when' | 'move' | 'deadline' | 'flags'; todos: Todo[]; draft?: Todo } | null>(null)
  const shown = keep?.shown.filter((t) => t.id > 0 && !t.repeat) ?? [] // a repeat template is not selectable
  // A selected row that left the list (a refetch, a live change) leaves the selection.
  // keep.shown is set after the screen renders, so this runs after it.
  useEffect(() => {
    if (!sel?.on) return
    const ids = new Set((keep?.shown ?? []).map((t) => t.id))
    if ([...sel.ids].some((id) => !ids.has(id))) sel.all([...sel.ids].filter((id) => ids.has(id)))
  })
  if (!sel?.on) return null
  const chosen = shown.filter((t) => sel.ids.has(t.id))
  const tooMany = (todos: Todo[]) => {
    if (todos.length <= 500) return false
    showToast('Select up to 500 to-dos')
    return true
  }
  const run = (todos: Todo[], a: Action) => todos.length > 0 && actMany(todos, a)
  const now = (a: Action) => {
    if (tooMany(chosen)) return
    run(chosen, a)
    sel.stop()
  }
  const close = () => {
    setSheet(null)
    sel.stop()
  }
  const pick = (a: Action) => {
    run(sheet?.todos ?? [], a)
    if (sheet?.kind === 'when' && sheet.todos.length > 0) {
      const blank = { ...sheet.todos[0], list: 'anytime' as const, start_on: null, due_on: null, due_handled: null, remind_at: null }
      setSheet({ ...sheet, draft: applyAction(sheet.draft ?? blank, a, new Date()) })
    }
    if (a.type !== 'remind' && !(a.type === 'when' && (a.kind === 'today' || a.kind === 'date'))) close()
  }
  const open = (kind: 'when' | 'move' | 'deadline' | 'flags') => !tooMany(chosen) && setSheet({ kind, todos: chosen })
  return (
    <>
      {chosen.length > 0 && (
        <div
          role="toolbar"
          aria-label={`${chosen.length} selected`}
          className="fixed right-[calc(env(safe-area-inset-right)+16px)] bottom-[calc(env(safe-area-inset-bottom)+14px)] left-[calc(env(safe-area-inset-left)+16px)] z-30 flex h-[60px] items-center justify-between rounded-full bg-bg3 px-2 text-fg0 shadow-[0_4px_14px_rgba(0,0,0,0.5)] min-[900px]:left-[336px]"
        >
          <button type="button" onClick={() => open('when')} className={item}>
            <CalendarDays size={22} /> When
          </button>
          <button type="button" onClick={() => open('move')} className={item}>
            <ArrowRight size={22} /> Move
          </button>
          <button type="button" onClick={() => now({ type: 'trash' })} className={item}>
            <Trash2 size={22} /> Delete
          </button>
          <HeaderMenu
            up
            className="grid size-11 place-items-center rounded-full active:bg-white/10"
            items={[
              { label: 'Mark as Done', icon: <CircleCheck size={20} />, onClick: () => now({ type: 'complete' }) },
              { label: 'Deadline…', icon: <Flag size={20} />, onClick: () => open('deadline') },
              { label: 'Urgent / Important…', icon: <Grid2x2 size={20} />, onClick: () => open('flags') },
              { label: 'Mark as Canceled', icon: <CircleX size={20} />, onClick: () => now({ type: 'cancel' }) },
              { label: 'Select All', icon: <ListChecks size={20} />, onClick: () => sel.all(shown.map((t) => t.id)) },
            ]}
          />
        </div>
      )}
      <WhenSheet todo={sheet?.draft} open={sheet?.kind === 'when'} onClose={close} onPick={pick} />
      <MoveSheet open={sheet?.kind === 'move'} onClose={() => setSheet(null)} onPick={pick} />
      <DeadlineSheet open={sheet?.kind === 'deadline'} onClose={() => setSheet(null)} onPick={pick} />
      <FlagsSheet open={sheet?.kind === 'flags'} onClose={() => setSheet(null)} onPick={pick} />
    </>
  )
}
