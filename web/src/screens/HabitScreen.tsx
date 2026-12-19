import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Archive, ArchiveRestore, Pencil } from 'lucide-react'
import { useState } from 'react'
import { ApiError, actHabit, type HabitDetail, type HabitStatus } from '../api'
import { HabitNameSheet } from '../components/HabitNameSheet'
import { HabitsIcon } from '../components/HabitsIcon'
import { Screen } from '../components/Screen'
import { showToast } from '../components/Toast'
import { MONTHS, addDays } from '../dates'
import { monthGrid, monthsBack, nextFromDay, streakText, useHabitDay } from '../habits'
import { habitQuery } from '../queries'

const missing = (e: unknown) => e instanceof ApiError && e.status === 404
const MONTH_NAMES = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']
const LETTERS = ['M', 'T', 'W', 'T', 'F', 'S', 'S']

function Stat({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-xl bg-bg1 px-3 py-2.5">
      <div className="text-[13px] text-grey1">{label}</div>
      <div className="text-[20px] font-semibold text-fg1">{value}</div>
    </div>
  )
}

const cell = (s: HabitStatus | undefined) =>
  s === 'done' ? 'bg-green text-bg0 font-semibold' : s === 'skipped' ? 'border border-grey0 text-grey1' : 'bg-bg1 text-fg0'

// One month: a tap on a day goes round none, done, skipped. Days after today are off.
function Month({ month, detail, onDay }: { month: string; detail: HabitDetail; onDay(day: string, s: HabitStatus | undefined): void }) {
  const by = new Map(detail.days.map((d) => [d.on, d.status]))
  const name = `${MONTH_NAMES[Number(month.slice(5, 7)) - 1]} ${month.slice(0, 4)}`
  return (
    <section aria-label={name} className="mt-6">
      <h2 className="text-[17px] font-bold text-fg1">{name}</h2>
      <div aria-hidden="true" className="mt-2 grid grid-cols-7 gap-1.5 text-center text-[12px] text-grey1">
        {LETTERS.map((l, i) => (
          <span key={i}>{l}</span>
        ))}
      </div>
      <div className="mt-1 grid grid-cols-7 gap-1.5">
        {monthGrid(month)
          .flat()
          .map((d, i) => {
            if (!d) return <span key={i} />
            const s = by.get(d)
            const future = d > detail.today
            return (
              <button
                key={d}
                type="button"
                disabled={future}
                aria-label={`${Number(d.slice(8))} ${MONTHS[Number(d.slice(5, 7)) - 1]}: ${s ?? 'not logged'}`}
                onClick={() => onDay(d, s)}
                className={`grid aspect-square place-items-center rounded-lg text-[15px] active:brightness-125 disabled:opacity-30 ${cell(s)} ${d === detail.today ? 'ring-2 ring-blue' : ''}`}
              >
                {Number(d.slice(8))}
              </button>
            )
          })}
      </div>
    </section>
  )
}

// /habits/:id: the numbers, today's Done and Skip, and a calendar of every
// month since the habit began, where a tap logs a past day.
export default function HabitScreen({ id }: { id: number }) {
  const qc = useQueryClient()
  const { data, error } = useQuery({ ...habitQuery(id), retry: (n, e) => n < 1 && !missing(e) })
  const day = useHabitDay()
  const [renaming, setRenaming] = useState(false)
  const archive = useMutation({
    mutationFn: (type: 'archive' | 'restore') => actHabit(id, { type }),
    onError: () => showToast("Couldn't save. Try again."),
    onSettled: () => {
      qc.invalidateQueries({ queryKey: ['habits'] })
      qc.invalidateQueries({ queryKey: ['habit', id] })
    },
  })
  const h = data?.habit
  const set = (d: string, s: HabitStatus | null) => h && day.mutate({ habit: h, day: d, status: s })
  const last30 = data ? data.days.filter((d) => d.status === 'done' && d.on > addDays(data.today, -30)).length : 0
  const first = data && (data.days.at(-1)?.on ?? data.habit.created_at.slice(0, 10))
  const menu = h && [
    { label: 'Rename…', icon: <Pencil size={20} />, onClick: () => setRenaming(true) },
    h.active
      ? { label: 'Archive', icon: <Archive size={20} />, onClick: () => archive.mutate('archive') }
      : { label: 'Restore', icon: <ArchiveRestore size={20} />, onClick: () => archive.mutate('restore') },
  ]
  return (
    <Screen title={h?.name ?? (missing(error) ? 'Habit' : '')} icon={<HabitsIcon size={28} />} menu={menu} noAdd>
      {missing(error) && <p className="mt-6 text-grey1">This habit doesn't exist.</p>}
      {data && h && (
        <>
          {!h.active && <p className="mt-2 text-[15px] text-grey1">Archived. It stays off the Habits list; Restore brings it back.</p>}
          <div className="mt-5 grid grid-cols-2 gap-2 min-[500px]:grid-cols-4">
            <Stat label="Streak" value={streakText(h.streak)} />
            <Stat label="Best" value={streakText(h.best)} />
            <Stat label="Last 30 days" value={`${last30}/30`} />
            <Stat label="Done in all" value={String(h.total)} />
          </div>
          <div className="mt-5 grid grid-cols-2 gap-2">
            <button
              type="button"
              aria-pressed={h.today === 'done'}
              onClick={() => set(data.today, h.today === 'done' ? null : 'done')}
              className={`h-11 rounded-full font-semibold active:brightness-90 ${h.today === 'done' ? 'bg-green text-bg0' : 'bg-bg1 text-fg0'}`}
            >
              {h.today === 'done' ? 'Done today' : 'Done'}
            </button>
            <button
              type="button"
              aria-pressed={h.today === 'skipped'}
              onClick={() => set(data.today, h.today === 'skipped' ? null : 'skipped')}
              className={`h-11 rounded-full font-semibold active:brightness-90 ${h.today === 'skipped' ? 'bg-bg5 text-fg1' : 'bg-bg1 text-fg0'}`}
            >
              {h.today === 'skipped' ? 'Skipped today' : 'Skip'}
            </button>
          </div>
          <p className="mt-5 text-[13px] text-grey1">Tap a day to log it as done, tap again for skipped, and once more to clear it. A skipped day keeps the streak.</p>
          {monthsBack(first!, data.today).map((m) => (
            <Month key={m} month={m} detail={data} onDay={(d, s) => set(d, nextFromDay(s ?? null))} />
          ))}
        </>
      )}
      {renaming && h && <HabitNameSheet habit={h} onClose={() => setRenaming(false)} />}
    </Screen>
  )
}
