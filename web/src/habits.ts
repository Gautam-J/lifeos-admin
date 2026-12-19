import { useMutation, useQueryClient, type QueryClient } from '@tanstack/react-query'
import { setHabitDay, type Habit, type HabitDetail, type HabitsOverview, type HabitStatus } from './api'
import { showToast } from './components/Toast'
import { addDays } from './dates'

// The box of a habit on the Habits screen: a tap logs today as done, a tap
// on a logged day (done or skipped) clears it.
export const nextFromBox = (s: HabitStatus | null): HabitStatus | null => (s ? null : 'done')

// A day of the calendar on a habit's screen goes round: none, done, skipped.
export const nextFromDay = (s: HabitStatus | null): HabitStatus | null => (s === null ? 'done' : s === 'done' ? 'skipped' : null)

export const streakText = (n: number) => (n === 1 ? '1 day' : `${n} days`)

// The habit with day set to status, for the screen to show before the server
// answers. The server's answer then brings the streaks.
export function withDay(h: Habit, day: string, status: HabitStatus | null, today: string): Habit {
  const recent = h.recent.map((s, i) => (addDays(today, i - h.recent.length + 1) === day ? (status ?? '') : s))
  return { ...h, recent, today: day === today ? status : h.today }
}

// "2026-12": the weeks of the month, Monday first; a cell is a date or null
// (the days of the months around it).
export function monthGrid(month: string): (string | null)[][] {
  const first = `${month}-01`
  const lead = (new Date(`${first}T00:00:00Z`).getUTCDay() + 6) % 7 // Monday 0
  const cells: (string | null)[] = Array(lead).fill(null)
  for (let d = first; d.startsWith(month); d = addDays(d, 1)) cells.push(d)
  while (cells.length % 7) cells.push(null)
  const weeks: (string | null)[][] = []
  for (let i = 0; i < cells.length; i += 7) weeks.push(cells.slice(i, i + 7))
  return weeks
}

// The months from today's back to the month of from, newest first, at most max.
export function monthsBack(from: string, today: string, max = 24): string[] {
  const out: string[] = []
  let y = Number(today.slice(0, 4))
  let m = Number(today.slice(5, 7))
  const stop = from.slice(0, 7)
  while (out.length < max) {
    const key = `${y}-${String(m).padStart(2, '0')}`
    out.push(key)
    if (key <= stop) break
    if (--m === 0) {
      m = 12
      y--
    }
  }
  return out
}

// After the last pending habit change settles, the habit screens refetch.
function refetchHabits(qc: QueryClient) {
  if (qc.isMutating({ mutationKey: ['habit-day'] }) <= 1) {
    qc.invalidateQueries({ queryKey: ['habits'] })
    qc.invalidateQueries({ queryKey: ['habit'] })
  }
}

// Logs or clears a day of a habit: the screens change at once and go back if
// the server refuses.
export function useHabitDay() {
  const qc = useQueryClient()
  return useMutation({
    mutationKey: ['habit-day'],
    mutationFn: (v: { habit: Habit; day: string; status: HabitStatus | null }) => setHabitDay(v.habit.id, v.day, v.status),
    onMutate: async ({ habit, day, status }) => {
      await qc.cancelQueries({ queryKey: ['habits'] })
      await qc.cancelQueries({ queryKey: ['habit', habit.id] })
      qc.setQueryData<HabitsOverview>(['habits'], (o) =>
        o && { ...o, habits: o.habits.map((h) => (h.id === habit.id ? withDay(h, day, status, o.today) : h)) },
      )
      qc.setQueryData<HabitDetail>(['habit', habit.id], (d) => {
        if (!d) return d
        const days = d.days.filter((x) => x.on !== day)
        if (status) days.push({ on: day, status })
        days.sort((a, b) => (a.on < b.on ? 1 : -1))
        return { ...d, habit: withDay(d.habit, day, status, d.today), days }
      })
    },
    onError: () => showToast("Couldn't save. Try again."),
    onSettled: () => refetchHabits(qc),
  })
}
