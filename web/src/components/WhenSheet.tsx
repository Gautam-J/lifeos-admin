import { Bell, ChevronLeft, ChevronRight, CircleX, Plus, Star } from 'lucide-react'
import { useState } from 'react'
import { gridDays, MONTHS, timeOfDay, todayIST, WEEKDAYS, whenText } from '../dates'
import type { Action, Todo } from '../types'
import { ListIcon } from './ListIcon'
import { Sheet, SheetRow } from './Sheet'
import { TimeWheel } from './TimeWheel'

const GRAY = 'var(--color-grey1)'

// 4 weeks from the Sunday of this week, as in Things: today is a star, the
// 1st of a month and the chosen day show their month, past days are blank,
// "›" shows the next weeks and "‹" the weeks before.
export function Calendar({ selected, onPick }: { selected: string | null; onPick(d: string): void }) {
  const today = todayIST(new Date())
  const [page, setPage] = useState(0)
  const arrow = 'grid h-[45px] place-items-center rounded-full active:bg-white/10'
  return (
    <div className="grid grid-cols-7 text-center">
      {WEEKDAYS.map((w) => (
        <div key={w} aria-hidden="true" className="pb-1.5 text-[13px] font-semibold text-grey1">
          {w.slice(0, 3)}
        </div>
      ))}
      {gridDays(today, page).map((d, i) => {
        if (i === 27)
          return (
            <button key="next" type="button" aria-label="Next weeks" onClick={() => setPage(page + 1)} className={arrow}>
              <ChevronRight size={24} />
            </button>
          )
        if (i === 0 && page > 0)
          return (
            <button key="prev" type="button" aria-label="Earlier weeks" onClick={() => setPage(page - 1)} className={arrow}>
              <ChevronLeft size={24} />
            </button>
          )
        if (d < today) return <div key={d} />
        const num = Number(d.slice(8))
        const month = MONTHS[Number(d.slice(5, 7)) - 1]
        const label = `${WEEKDAYS[i % 7]} ${num} ${month}`
        const chosen = d === selected
        return (
          <button
            key={d}
            type="button"
            aria-label={d === today ? `Today, ${label}` : label}
            aria-pressed={chosen}
            onClick={() => onPick(d)}
            className="grid h-[45px] place-items-center"
          >
            <span className={`grid size-[42px] place-items-center rounded-full ${chosen ? 'ring-2 ring-blue' : ''}`}>
              {d === today ? (
                <Star size={18} fill={GRAY} stroke="none" />
              ) : num === 1 || chosen ? (
                <span className="flex flex-col text-[13px] leading-[15px]">
                  {month}
                  <span className="text-[14px]">{num}</span>
                </span>
              ) : (
                num
              )}
            </span>
          </button>
        )
      })}
    </div>
  )
}

// When? Today, a day, Someday, the reminder (a time on the When day) and
// Clear. Picking Someday or Clear closes it (the card does); a day, Today
// and a reminder keep it open, the chosen day showing its check. No todo
// (a bulk When): no checks.
export function WhenSheet({ todo, open, onClose, onPick }: { todo?: Todo; open: boolean; onClose(): void; onPick(a: Action): void }) {
  const today = todayIST(new Date())
  const [wheel, setWheel] = useState(false)
  if (!open && wheel) setWheel(false) // however the sheet closed (a pick, ✕, Esc, outside), it reopens without the wheel
  const when = todo && whenText(todo, today)
  const time = todo?.remind_at ? timeOfDay(todo.remind_at) : null
  return (
    <Sheet
      title="When?"
      open={open}
      onClose={onClose}
      onEscape={(e) => {
        if (!wheel) return
        e.preventDefault() // Esc closes the wheel only
        setWheel(false)
      }}
    >
      <div className="overflow-y-auto px-5">
        <SheetRow icon={<ListIcon name="today" size={24} />} label="Today" checked={when === 'Today'} onClick={() => onPick({ type: 'when', kind: 'today' })} />
        <div className="mt-3">
          <Calendar
            selected={todo?.start_on && todo.start_on > today ? todo.start_on : null}
            onPick={(d) => onPick(d === today ? { type: 'when', kind: 'today' } : { type: 'when', kind: 'date', date: d })}
          />
        </div>
        <div className="mt-2">
          <SheetRow icon={<ListIcon name="someday" size={24} />} label="Someday" checked={when === 'Someday'} onClick={() => onPick({ type: 'when', kind: 'someday' })} />
        </div>
        {time ? (
          <div className="mt-2 flex h-[52px] items-center gap-3 border-t border-bg3 pt-2">
            <span className="grid w-7 place-items-center">
              <Bell size={22} fill="var(--color-grey2)" stroke="var(--color-grey2)" />
            </span>
            <span className="flex-1">Reminder</span>
            <button type="button" aria-label={`Reminder ${time}, change`} onClick={() => setWheel(true)} className="h-11 px-1 text-blue">
              {time}
            </button>
            <button
              type="button"
              aria-label="Remove reminder"
              onClick={() => onPick({ type: 'remind', time: null })}
              className="-mr-2.5 grid size-11 place-items-center"
            >
              <CircleX size={24} fill="var(--color-grey1)" stroke="var(--color-bg1)" />
            </button>
          </div>
        ) : (
          <button type="button" onClick={() => setWheel(true)} className="mt-1 flex h-11 w-full items-center gap-3 text-grey1 active:bg-white/10">
            <span className="grid w-7 place-items-center">
              <Plus size={24} />
            </span>
            Add Reminder
          </button>
        )}
      </div>
      <div className="shrink-0 px-4 pt-4 pb-4">
        <button type="button" onClick={() => onPick({ type: 'when', kind: 'clear' })} className="h-11 w-full rounded-full bg-bg-visual-red font-semibold text-red active:bg-bg3">
          Clear
        </button>
      </div>
      {wheel && (
        <div className="absolute right-[-8px] bottom-[58px] w-[268px]">
          <TimeWheel
            value={time}
            onSet={(t) => {
              setWheel(false)
              onPick({ type: 'remind', time: t })
            }}
            onCancel={() => setWheel(false)}
          />
        </div>
      )}
    </Sheet>
  )
}
