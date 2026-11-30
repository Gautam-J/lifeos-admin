import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { ListIcon } from '../components/ListIcon'
import { BulkBar } from '../components/BulkBar'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { dateBadge, todayIST, upcomingGroup, type UpcomingGroup } from '../dates'
import { listQuery } from '../queries'
import type { Todo } from '../types'
import { useSelection } from '../selection'
import { KeepProvider, useKeep } from '../useAct'

// Upcoming, grouped as in Things: each of the next 7 days ("30 Tomorrow"),
// then the rest of the month, months, years and Later, whose rows carry their
// date ("13/12", in Later the year). Each row has its project or area under the title.
// A repeat shows once, at its next copy's day (the server projects it); a
// paused one in "Paused", last (decision 32).
export default function Upcoming() {
  const { data } = useQuery(listQuery('upcoming'))
  const [rows, keep] = useKeep(data)
  const sel = useSelection()
  const navigate = useNavigate()
  const today = todayIST(new Date())
  const groups = new Map<string, { group: UpcomingGroup; first: string; todos: Todo[] }>()
  const paused: Todo[] = []
  for (const t of rows ?? []) {
    // The open card stays under the day it had when it opened, also when a When change moves or removes the date.
    const was = t.id === keep.open && keep.opened ? keep.opened : t
    if (was.repeat?.paused) {
      paused.push(t)
      continue
    }
    const day = was.start_on ?? was.due_on
    if (!day) continue // without a date (a When → Clear) it has left Upcoming
    const group = upcomingGroup(day, today)
    const g = groups.get(group.key) ?? { group, first: day, todos: [] }
    if (day < g.first) g.first = day
    g.todos.push(t)
    groups.set(group.key, g)
  }
  return (
    <Screen title="Upcoming" icon={<ListIcon name="upcoming" size={28} />} menu={[
        { label: 'Select', onClick: sel.start },
        { label: 'Repeating To-Dos', onClick: () => navigate('/repeating') },
      ]} selection={sel}>
      <div className="pt-2.5">
        <KeepProvider value={keep}>
          {[...groups.values()]
            .sort((a, b) => (a.first < b.first ? -1 : 1))
            .map(({ group: g, todos }) => (
              <section key={g.key} aria-label={g.kind === 'day' ? `${g.num} ${g.label}` : g.label} className="mt-[52px]">
                {g.kind === 'day' ? (
                  <h2 className="mb-3 flex items-end gap-1.5 font-bold">
                    <span className="text-[30px] leading-none">{g.num}</span>
                    <span className="flex-1 border-t border-[#3a3c42] pt-2 text-[17px] leading-none text-[#a1a3a9]">{g.label}</span>
                  </h2>
                ) : (
                  <h2 className="mb-3 border-t border-[#3a3c42] pt-2 text-[17px] font-bold">{g.label}</h2>
                )}
                {/* A row shown has a date: only the open card's row can lose it, and the card shows no badge. */}
                <TodoList todos={todos} badge={(t) => dateBadge((t.start_on ?? t.due_on)!, g.kind)} />
              </section>
            ))}
          {paused.length > 0 && (
            <section aria-label="Paused" className="mt-[52px]">
              <h2 className="mb-3 border-t border-[#3a3c42] pt-2 text-[17px] font-bold">Paused</h2>
              <TodoList todos={paused} />
            </section>
          )}
          <BulkBar />
        </KeepProvider>
      </div>
    </Screen>
  )
}
