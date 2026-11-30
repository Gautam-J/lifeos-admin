import { useQuery } from '@tanstack/react-query'
import { ListIcon } from '../components/ListIcon'
import { PlaceHeader } from '../components/PlaceHeader'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { addDays, shortDate, todayIST } from '../dates'
import { groupByPlace } from '../place'
import { listQuery, sidebarQuery } from '../queries'
import type { Todo } from '../types'
import { KeepProvider, useKeep } from '../useAct'

// Every repeat template, grouped by area and project as in Anytime. The badge
// is the next copy's day ("Sun" within a week, else "01/01") or "Paused".
// A tap opens the template's card (Edit Rule…, Create Next Copy, Pause, Stop).
export function repeatBadge(t: Todo, today: string): string | null {
  if (!t.repeat) return null
  if (t.repeat.paused) return 'Paused'
  const d = t.repeat.next_on
  return d < addDays(today, 7) ? shortDate(d, today) : `${d.slice(8)}/${d.slice(5, 7)}`
}

export default function Repeating() {
  const { data } = useQuery(listQuery('repeating'))
  const { data: sidebar } = useQuery(sidebarQuery())
  const [rows, keep] = useKeep(data)
  const today = todayIST(new Date())
  const badge = (t: Todo) => repeatBadge(t, today)
  return (
    <Screen title="Repeating" icon={<ListIcon name="repeating" size={28} />}>
      <div className="mt-5">
        <KeepProvider value={keep}>
          {rows?.length === 0 && <p className="text-[17px] text-grey2">No repeating to-dos</p>}
          {rows &&
            groupByPlace(rows, sidebar).map((g) =>
              g.kind === 'none' ? (
                <TodoList key={g.key} todos={g.todos} badge={badge} />
              ) : (
                <section key={g.key} aria-label={g.name} className="mt-8 first:mt-0">
                  <PlaceHeader kind={g.kind} id={g.id!} name={g.name!} icon={g.icon} color={g.icon_color} />
                  <div className="mt-1">
                    <TodoList todos={g.todos} hidePlace badge={badge} />
                  </div>
                </section>
              ),
            )}
        </KeepProvider>
      </div>
    </Screen>
  )
}
