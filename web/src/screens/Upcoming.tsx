import { useQuery } from '@tanstack/react-query'
import { ListIcon } from '../components/ListIcon'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { dayHeading, todayIST } from '../dates'
import { listQuery } from '../queries'
import type { Todo } from '../types'
import { KeepProvider, useKeep } from '../useAct'

// Upcoming: the to-dos by day ("30 Tomorrow", "1 Tuesday"), each with its project or area under the title.
export default function Upcoming() {
  const { data } = useQuery(listQuery('upcoming'))
  const [rows, keep] = useKeep(data)
  const today = todayIST(new Date())
  const days = new Map<string, Todo[]>()
  for (const t of rows ?? []) {
    // The open card stays under the day it had when it opened, also when a When change moves or removes the date.
    const was = t.id === keep.open && keep.opened ? keep.opened : t
    const day = was.start_on ?? was.due_on
    if (day) days.set(day, [...(days.get(day) ?? []), t]) // without a date (a When → Clear) it has left Upcoming
  }
  return (
    <Screen title="Upcoming" icon={<ListIcon name="upcoming" size={28} />}>
      <div className="pt-2.5">
        <KeepProvider value={keep}>
          {[...days]
            .sort(([a], [b]) => (a < b ? -1 : 1))
            .map(([day, todos]) => {
              const h = dayHeading(day, today)
              return (
                <section key={day} aria-label={`${h.num} ${h.label}`} className="mt-[52px]">
                  <h2 className="mb-3 flex items-end gap-1.5 font-bold">
                    <span className="text-[30px] leading-none">{h.num}</span>
                    <span className="flex-1 border-t border-[#3a3c42] pt-2 text-[17px] leading-none text-[#a1a3a9]">{h.label}</span>
                  </h2>
                  <TodoList todos={todos} />
                </section>
              )
            })}
        </KeepProvider>
      </div>
    </Screen>
  )
}
