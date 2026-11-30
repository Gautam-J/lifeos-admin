import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { BulkBar } from '../components/BulkBar'
import { PlaceIcon } from '../components/PlaceIcon'
import { usePlaceMenu } from '../components/PlaceMenu'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { areaQuery } from '../queries'
import { useSelection } from '../selection'
import { KeepProvider, useKeep } from '../useAct'


// An area: its own to-dos, then each of its projects with its to-dos.
export default function AreaScreen({ id }: { id: number }) {
  const { data } = useQuery(areaQuery(id))
  const [rows = [], keep] = useKeep(data && [...data.todos, ...data.projects.flatMap((p) => p.todos)])
  const sel = useSelection()
  const inProjects = new Set(data?.projects.map((p) => p.project.id))
  const reorder = { kind: 'todos' as const, key: areaQuery(id).queryKey }
  const place = usePlaceMenu(id, { kind: 'area', name: data?.area.name, icon: data?.area.icon, color: data?.area.icon_color })
  return (
    <Screen
      title={place.title}
      icon={<PlaceIcon kind="area" icon={data?.area.icon} color={data?.area.icon_color} size={28} />}
      target={{ kind: 'area', id }}
      menu={[...place.items, { label: 'Select', onClick: sel.start }]}
      selection={sel}
    >
      <KeepProvider value={keep}>
        <div className="mt-5">
          <TodoList todos={rows.filter((t) => !inProjects.has(t.project_id ?? 0))} hidePlace reorder={reorder} />
        </div>
        {data?.projects.map(({ project }) => (
          <section key={project.id} aria-label={project.name} className="mt-8">
            <h2>
              <Link
                to={`/project/${project.id}`}
                className="flex h-11 items-center gap-2.5 border-b border-bg1 text-[17px] font-semibold active:bg-white/10"
              >
                <PlaceIcon kind="project" icon={project.icon} color={project.icon_color} size={20} />
                <span className="truncate">{project.name}</span>
              </Link>
            </h2>
            <div className="mt-1">
              <TodoList todos={rows.filter((t) => t.project_id === project.id)} hidePlace reorder={reorder} />
            </div>
          </section>
        ))}
        <BulkBar />
      </KeepProvider>
      {place.sheets}
    </Screen>
  )
}
