import { useQuery } from '@tanstack/react-query'
import { BulkBar } from '../components/BulkBar'
import { PlaceIcon } from '../components/PlaceIcon'
import { usePlaceMenu } from '../components/PlaceMenu'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { projectQuery } from '../queries'
import { useSelection } from '../selection'
import { KeepProvider, useKeep } from '../useAct'

export default function ProjectScreen({ id }: { id: number }) {
  const { data } = useQuery(projectQuery(id))
  const [rows, keep] = useKeep(data?.todos)
  const sel = useSelection()
  const open = rows?.filter((t) => t.status === 'open').length ?? 0
  const place = usePlaceMenu(id, { kind: 'project', name: data?.project.name, icon: data?.project.icon, color: data?.project.icon_color, areaId: data?.project.area_id, open, repeating: data?.repeating ?? 0 })
  return (
    <Screen
      title={place.title}
      icon={<PlaceIcon kind="project" icon={data?.project.icon} color={data?.project.icon_color} size={26} />}
      target={{ kind: 'project', id }}
      menu={[...place.items, { label: 'Select', onClick: sel.start }]}
      selection={sel}
    >
      <div className="mt-5">
        <KeepProvider value={keep}>
          {rows && <TodoList todos={rows} hidePlace reorder={{ kind: 'todos', key: projectQuery(id).queryKey }} />}
          <BulkBar />
        </KeepProvider>
      </div>
      {place.sheets}
    </Screen>
  )
}
