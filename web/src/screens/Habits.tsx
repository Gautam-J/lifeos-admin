import { useQuery } from '@tanstack/react-query'
import { Check, ChevronDown, Minus, SkipForward } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import type { Habit, HabitStatus } from '../api'
import { AddButton } from '../components/AddButton'
import { HabitNameSheet } from '../components/HabitNameSheet'
import { HabitsIcon } from '../components/HabitsIcon'
import { Screen } from '../components/Screen'
import { WEEKDAYS, addDays } from '../dates'
import { nextFromBox, streakText, useHabitDay } from '../habits'
import { habitsQuery } from '../queries'

// The round box of a habit: green with a check when done, a dash when
// skipped. A tap logs today as done or clears it.
export function HabitBox({ habit, today }: { habit: Habit; today: string }) {
  const day = useHabitDay()
  const s = habit.today
  return (
    <button
      type="button"
      role="checkbox"
      aria-checked={s === 'done' ? true : s === 'skipped' ? 'mixed' : false}
      aria-label={s === 'skipped' ? `${habit.name}, skipped today` : habit.name}
      onClick={() => day.mutate({ habit, day: today, status: nextFromBox(s) })}
      className="-ml-[11px] grid size-11 shrink-0 place-items-center"
    >
      <span
        className={`grid size-[22px] place-items-center rounded-full border-[1.5px] ${s === 'done' ? 'border-green bg-green text-bg0' : s === 'skipped' ? 'border-grey0 text-grey1' : 'border-bg5'}`}
      >
        {s === 'done' && <Check size={14} strokeWidth={3.5} />}
        {s === 'skipped' && <Minus size={14} strokeWidth={3} />}
      </span>
    </button>
  )
}

const dot = (s: HabitStatus | '') => (s === 'done' ? 'bg-green' : s === 'skipped' ? 'border border-grey1' : 'bg-bg3')

// The last 7 days, oldest first, today last.
export function WeekDots({ habit, today }: { habit: Habit; today: string }) {
  const done = habit.recent.filter((s) => s === 'done').length
  return (
    <span role="img" aria-label={`Last 7 days: ${done} done`} className="flex shrink-0 gap-[5px]">
      {habit.recent.map((s, i) => {
        const d = addDays(today, i - habit.recent.length + 1)
        return <span key={d} title={`${WEEKDAYS[new Date(`${d}T00:00:00Z`).getUTCDay()]}: ${s || 'not logged'}`} className={`size-[9px] rounded-full ${dot(s)}`} />
      })}
    </span>
  )
}

function HabitRow({ habit, today }: { habit: Habit; today: string }) {
  const day = useHabitDay()
  const meta = habit.streak > 0 ? `${streakText(habit.streak)} in a row` : habit.last_done ? `Best: ${streakText(habit.best)}` : 'Not done yet'
  return (
    <li className="flex min-h-[52px] items-center gap-2 border-b border-bg1">
      <HabitBox habit={habit} today={today} />
      <Link to={`/habits/${habit.id}`} className="min-w-0 flex-1 py-1.5 active:opacity-70">
        <span className="block truncate text-[17px] text-fg0">{habit.name}</span>
        <span className={`block text-[13px] ${habit.streak > 0 ? 'text-orange' : 'text-grey1'}`}>{meta}</span>
      </Link>
      <WeekDots habit={habit} today={today} />
      {/* Skip today: a planned rest that keeps the streak. Hidden once today is logged. */}
      <button
        type="button"
        aria-label={`Skip ${habit.name} today`}
        disabled={habit.today !== null}
        onClick={() => day.mutate({ habit, day: today, status: 'skipped' })}
        className="-mr-2 grid size-11 shrink-0 place-items-center text-grey1 active:text-fg0 disabled:invisible"
      >
        <SkipForward size={18} />
      </button>
    </li>
  )
}

// Today's habits, each with a one-tap box and Skip; the archived ones under
// a fold. A tap on a name opens its history (HabitScreen).
export default function Habits() {
  const { data } = useQuery(habitsQuery())
  const [adding, setAdding] = useState(false)
  const [showArchived, setShowArchived] = useState(false)
  const active = data?.habits.filter((h) => h.active) ?? []
  const archived = data?.habits.filter((h) => !h.active) ?? []
  const done = active.filter((h) => h.today === 'done').length
  const skipped = active.filter((h) => h.today === 'skipped').length
  return (
    <Screen title="Habits" icon={<HabitsIcon size={28} />} noAdd>
      {data && (
        <>
          <p className="mt-1 text-[15px] text-grey1">
            {active.length === 0
              ? 'No habits yet. Tap + to add one.'
              : done + skipped === active.length
                ? `All ${active.length} logged today`
                : `${done} of ${active.length} done today${skipped ? `, ${skipped} skipped` : ''}`}
          </p>
          <ul aria-label="Habits" className="mt-4">
            {active.map((h) => (
              <HabitRow key={h.id} habit={h} today={data.today} />
            ))}
          </ul>
          {archived.length > 0 && (
            <section className="mt-8">
              <button
                type="button"
                aria-expanded={showArchived}
                onClick={() => setShowArchived(!showArchived)}
                className="flex h-11 items-center gap-1 text-[15px] font-semibold text-grey1"
              >
                <ChevronDown size={18} className={`transition-transform ${showArchived ? '' : '-rotate-90'}`} />
                Archived ({archived.length})
              </button>
              {showArchived && (
                <ul aria-label="Archived habits">
                  {archived.map((h) => (
                    <li key={h.id}>
                      <Link to={`/habits/${h.id}`} className="flex h-11 items-center border-b border-bg1 text-[17px] text-grey2 active:opacity-70">
                        <span className="truncate">{h.name}</span>
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          )}
        </>
      )}
      <AddButton label="New Habit" onClick={() => setAdding(true)} />
      {adding && <HabitNameSheet onClose={() => setAdding(false)} />}
    </Screen>
  )
}
