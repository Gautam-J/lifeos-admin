import { useQuery } from '@tanstack/react-query'
import { BulkBar } from '../components/BulkBar'
import { PlaceHeader } from '../components/PlaceHeader'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { groupByPlace } from '../place'
import { QUADRANTS, QuadrantIcon } from '../quadrants'
import { listQuery, sidebarQuery } from '../queries'
import { useSelection } from '../selection'
import type { Quadrant } from '../types'
import { KeepProvider, useKeep } from '../useAct'

// A quadrant's open to-dos from every list, grouped as in Anytime. The header
// names the quadrant, so the rows show no marker; no drag (Anytime's order).
export default function QuadrantList({ q }: { q: Quadrant }) {
  const { data } = useQuery(listQuery(q))
  const { data: sidebar } = useQuery(sidebarQuery())
  const [rows, keep] = useKeep(data)
  const sel = useSelection()
  return (
    <Screen title={QUADRANTS[q].name} icon={<QuadrantIcon q={q} size={28} />} menu={[{ label: 'Select', onClick: sel.start }]} selection={sel}>
      <div className="mt-5">
        <KeepProvider value={keep}>
          {rows?.length === 0 && <p className="text-[17px] text-grey2">Nothing here</p>}
          {rows &&
            groupByPlace(rows, sidebar).map((g) =>
              g.kind === 'none' ? (
                <TodoList key={g.key} todos={g.todos} hideQuadrant />
              ) : (
                <section key={g.key} aria-label={g.name} className="mt-8 first:mt-0">
                  <PlaceHeader kind={g.kind} id={g.id!} name={g.name!} icon={g.icon} color={g.icon_color} />
                  <div className="mt-1">
                    <TodoList todos={g.todos} hidePlace hideQuadrant />
                  </div>
                </section>
              ),
            )}
          <BulkBar />
        </KeepProvider>
      </div>
    </Screen>
  )
}
