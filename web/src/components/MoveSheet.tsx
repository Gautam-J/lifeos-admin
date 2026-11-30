import { useQuery } from '@tanstack/react-query'
import { Box, Circle, X } from 'lucide-react'
import { sidebarQuery } from '../queries'
import type { Action, Todo } from '../types'
import { ListIcon } from './ListIcon'
import { Sheet, SheetRow } from './Sheet'

const project = <Circle size={22} color="var(--color-blue)" strokeWidth={2} />

// Move: Inbox, No Project, the projects without an area, then each area and its active projects; a check on the current place (none in bulk: no todo).
export function MoveSheet({ todo, open, onClose, onPick }: { todo?: Todo; open: boolean; onClose(): void; onPick(a: Action): void }) {
  const { data } = useQuery(sidebarQuery())
  const toProject = (id: number) => onPick({ type: 'move', to: 'project', id })
  return (
    <Sheet title="Move" open={open} onClose={onClose}>
      <div className="overflow-y-auto px-5 pb-5">
        <SheetRow icon={<ListIcon name="inbox" size={24} />} label="Inbox" checked={todo?.list === 'inbox'} onClick={() => onPick({ type: 'move', to: 'inbox' })} />
        <SheetRow
          icon={<X size={24} strokeWidth={1.75} />}
          label="No Project"
          checked={!!todo && todo.list !== 'inbox' && !todo.area_id && !todo.project_id}
          onClick={() => onPick({ type: 'move', to: 'none' })}
        />
        {!!data?.projects.length && (
          <div className="mt-2 border-t border-bg3 pt-2">
            {data.projects.map((p) => (
              <SheetRow key={p.id} icon={project} label={p.name} checked={todo?.project_id === p.id} onClick={() => toProject(p.id)} />
            ))}
          </div>
        )}
        {data?.areas.map((a) => (
          <div key={a.id} className="mt-2 border-t border-bg3 pt-2">
            <SheetRow
              icon={<Box size={24} color="var(--color-aqua)" strokeWidth={1.75} />}
              label={<span className="font-semibold">{a.name}</span>}
              checked={todo?.area_id === a.id}
              onClick={() => onPick({ type: 'move', to: 'area', id: a.id })}
            />
            {a.projects.map((p) => (
              <SheetRow key={p.id} icon={project} label={p.name} checked={todo?.project_id === p.id} onClick={() => toProject(p.id)} />
            ))}
          </div>
        ))}
      </div>
    </Sheet>
  )
}
