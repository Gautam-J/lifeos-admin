import { ArrowRight, Bell, Calendar as CalendarIcon, Flag, Grid2x2, ListChecks, RotateCw, SquareX, Trash2 } from 'lucide-react'
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { deadlineText, longDate, timeOfDay, todayIST, whenText } from '../dates'
import type { Action, Todo } from '../types'
import { useAct } from '../useAct'
import { Checklist } from './Checklist'
import { DeadlineSheet } from './DeadlineSheet'
import { FlagsSheet } from './FlagsSheet'
import { ListIcon } from './ListIcon'
import { MoveSheet } from './MoveSheet'
import { RepeatLine } from './RepeatLine'
import { RepeatSheet } from './RepeatSheet'
import { TodoCheckbox } from './TodoCheckbox'
import { WhenSheet } from './WhenSheet'

const ICON = 'var(--color-grey1)'
const iconButton = 'grid size-11 place-items-center rounded-full active:bg-white/10'

// A text of the card, edited in place. draft is null until it is edited, so
// a field not edited follows the to-do (another writer may change it).
function useDraft(value: string, save: (v: string) => void) {
  const [draft, setDraft] = useState<string | null>(null)
  return {
    value: draft ?? value,
    set: setDraft,
    save() {
      if (draft !== null && draft !== value) save(draft)
      setDraft(null)
    },
  }
}

// The card of a to-do, opened in place of its row: the rest of the screen
// dims and a tap there closes it. Title and notes save on blur (the title
// also on Enter); a blank title goes back to the old one. A repeat
// template's card (decision 33) shows its next date and time read-only, the
// repeat line and only Move in the bar: its rule has the date.
export function TodoCard({ todo, onClose }: { todo: Todo; onClose(): void }) {
  const act = useAct()
  const ref = useRef<HTMLElement>(null)
  const notesRef = useRef<HTMLTextAreaElement>(null)
  const today = todayIST(new Date())
  const title = useDraft(todo.title, (v) => v.trim() && act(todo, { type: 'title', value: v }))
  const notes = useDraft(todo.notes, (v) => act(todo, { type: 'notes', value: v }))
  const [sheet, setSheet] = useState<'when' | 'move' | 'deadline' | 'repeat' | 'flags' | null>(null)
  const [checklist, setChecklist] = useState<'shown' | 'adding' | null>(todo.checklist_total > 0 ? 'shown' : null)
  const tpl = todo.repeat
  const when = whenText(tpl ? { ...todo, list: 'anytime', start_on: tpl.next_on } : todo, today)
  const time = tpl ? tpl.remind_time : todo.remind_at && timeOfDay(todo.remind_at)
  const deadline = todo.due_on && { date: longDate(todo.due_on, today), ...deadlineText(todo.due_on, today) }
  const late = deadline && deadline.late && todo.status === 'open'
  // Only a "yes" shows; "not" and not set show nothing (spec: the card).
  const pills = [todo.urgent === true && 'Urgent', todo.important === true && 'Important'].filter((p): p is string => !!p)

  // The focus moves into the card, so the keyboard reaches it (no keyboard pops up on the phone).
  useEffect(() => {
    ref.current?.focus({ preventScroll: true })
    ref.current?.scrollIntoView({ block: 'nearest' })
  }, [])

  const close = () => {
    title.save()
    notes.save()
    onClose()
  }
  // Esc closes the card wherever the focus is (Safari leaves it on <body>
  // after a click), unless a sheet is up: Esc is the sheet's then.
  const closeRef = useRef(close)
  useLayoutEffect(() => {
    closeRef.current = close
  })
  useEffect(() => {
    const onKey = (e: globalThis.KeyboardEvent) => e.key === 'Escape' && !document.querySelector('[role=dialog]') && closeRef.current()
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [])
  const pick = (a: Action) => {
    // A day, Today or a reminder keeps the When sheet open; every other pick closes its sheet.
    if (a.type !== 'remind' && !(a.type === 'when' && (a.kind === 'today' || a.kind === 'date'))) setSheet(null)
    act(todo, a) // a new When day moves the reminder with it (ruling R25, in the rules)
  }

  return (
    <>
      <div aria-hidden="true" onClick={close} className="fixed inset-0 z-20 bg-bg-dim/60" />
      <section
        ref={ref}
        tabIndex={-1}
        aria-label={`To-do: ${todo.title}`}
        data-card className="relative z-30 -mx-4 my-2 scroll-mb-24 rounded-2xl bg-bg1 px-4 pt-[9px] pb-3 outline-none"
      >
        <div className="flex items-start">
          <TodoCheckbox todo={todo} />
          <textarea
            aria-label="Title"
            rows={1}
            enterKeyHint="done"
            value={title.value}
            onChange={(e) => title.set(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== 'Enter') return
              e.preventDefault()
              notesRef.current?.focus() // the title saves on blur; the focus stays in the card
            }}
            onBlur={title.save}
            className="mt-[11px] min-w-0 flex-1 resize-none bg-transparent text-[17px] leading-[22px] outline-none [field-sizing:content]"
          />
        </div>
        <textarea
          ref={notesRef}
          aria-label="Notes"
          placeholder="Notes"
          rows={1}
          value={notes.value}
          onChange={(e) => notes.set(e.target.value)}
          onBlur={notes.save}
          className="ml-[34px] block w-[calc(100%-34px)] resize-none bg-transparent text-[16px] leading-[21px] outline-none placeholder:text-grey1 [field-sizing:content]"
        />
        {checklist && <Checklist todo={todo} startAdding={checklist === 'adding'} />}
        {pills.length > 0 && (
          <div className="mt-3 ml-[34px] flex gap-2">
            {pills.map((p) => (
              <button key={p} type="button" aria-label={`${p}, change urgent and important`} onClick={() => setSheet('flags')} className="flex h-11 items-center">
                <span className="rounded-full bg-bg-visual-green px-3 py-0.5 text-[16px] text-fg1">{p}</span>
              </button>
            ))}
          </div>
        )}
        <div className="mt-[35px] ml-[34px] flex items-end gap-2">
          <div className="min-w-0 flex-1 text-[16px]">
            {tpl && (
              <div aria-label={`Next copy: ${when}${time ? `, reminder ${time}` : ''}`} className="flex h-11 items-center gap-1.5">
                <ListIcon name={when === 'Today' ? 'today' : 'upcoming'} size={18} />
                {when}
                {time && (
                  <span className="flex items-center">
                    <Bell size={13} fill="currentColor" />
                    {time}
                  </span>
                )}
              </div>
            )}
            {!tpl && (when || time) && (
              <button
                type="button"
                aria-label={`When: ${when ?? ''}${time ? `, reminder ${time}` : ''}`}
                onClick={() => setSheet('when')}
                className="flex h-11 items-center gap-1.5"
              >
                {when && <ListIcon name={when === 'Today' ? 'today' : when === 'Someday' ? 'someday' : 'upcoming'} size={18} />}
                {when}
                {time && (
                  <span className="flex items-center">
                    <Bell size={13} fill="currentColor" />
                    {time}
                  </span>
                )}
              </button>
            )}
            {deadline && (
              <button
                type="button"
                aria-label={`Deadline ${deadline.date}, ${deadline.long}`}
                onClick={() => setSheet('deadline')}
                className={`flex h-11 items-center gap-1.5 ${late ? 'text-red' : ''}`}
              >
                <Flag size={17} fill="currentColor" />
                {deadline.date}
                <span className={`ml-1 ${late ? '' : 'text-grey2'}`}>{deadline.long}</span>
              </button>
            )}
            {(tpl || todo.repeat_of != null) && <RepeatLine todo={todo} onEdit={() => setSheet('repeat')} onStop={close} />}
          </div>
          {!when && !time && (
            <button type="button" aria-label="When" onClick={() => setSheet('when')} className={iconButton}>
              <CalendarIcon size={21} color={ICON} strokeWidth={1.75} />
            </button>
          )}
          {pills.length === 0 && (
            <button type="button" aria-label="Urgent / Important" onClick={() => setSheet('flags')} className={iconButton}>
              <Grid2x2 size={20} color={ICON} strokeWidth={1.75} />
            </button>
          )}
          {!checklist && (
            <button type="button" aria-label="Checklist" onClick={() => setChecklist('adding')} className={iconButton}>
              <ListChecks size={22} color={ICON} strokeWidth={1.75} />
            </button>
          )}
          {!todo.due_on && !tpl && (
            <button type="button" aria-label="Deadline" onClick={() => setSheet('deadline')} className={`${iconButton} -mr-2.5`}>
              <Flag size={21} color={ICON} strokeWidth={1.75} />
            </button>
          )}
        </div>
        <div
          role="toolbar"
          aria-label="To-do actions"
          className="fixed bottom-[calc(env(safe-area-inset-bottom)+14px)] left-1/2 z-30 flex h-[50px] -translate-x-1/2 items-center rounded-full border border-white/10 bg-bg3 px-1.5 text-[17px] font-semibold shadow-[0_4px_14px_rgba(0,0,0,0.5)] min-[900px]:left-[calc(50%+160px)]"
        >
          <button type="button" onClick={() => setSheet('move')} className="flex h-11 items-center gap-1.5 rounded-full px-3 active:bg-white/10">
            <ArrowRight size={22} strokeWidth={2} />
            Move
          </button>
          {!tpl && (
            <>
              <button
                type="button"
                aria-label="Cancel to-do"
                onClick={() => act(todo, { type: 'cancel' })}
                className="flex h-11 items-center gap-1.5 rounded-full px-3 active:bg-white/10"
              >
                <SquareX size={20} strokeWidth={1.75} />
                Cancel
              </button>
              <button
                type="button"
                aria-label="Trash"
                onClick={() => {
                  title.save()
                  notes.save()
                  act(todo, { type: 'trash' })
                  onClose()
                }}
                className={iconButton}
              >
                <Trash2 size={21} strokeWidth={1.75} />
              </button>
              {todo.status === 'open' && !todo.trashed && (
                <button type="button" aria-label="Repeat" onClick={() => setSheet('repeat')} className={iconButton}>
                  <RotateCw size={20} strokeWidth={1.75} />
                </button>
              )}
            </>
          )}
        </div>
      </section>
      <WhenSheet todo={todo} open={sheet === 'when'} onClose={() => setSheet(null)} onPick={pick} />
      <MoveSheet todo={todo} open={sheet === 'move'} onClose={() => setSheet(null)} onPick={pick} />
      <DeadlineSheet todo={todo} open={sheet === 'deadline'} onClose={() => setSheet(null)} onPick={pick} />
      <FlagsSheet todo={todo} open={sheet === 'flags'} onClose={() => setSheet(null)} onPick={(a) => act(todo, a)} />
      <RepeatSheet
        todo={todo}
        open={sheet === 'repeat'}
        onClose={(saved) => {
          setSheet(null)
          if (saved && !tpl) close() // the to-do became the template, which lives in Upcoming
        }}
      />
    </>
  )
}
