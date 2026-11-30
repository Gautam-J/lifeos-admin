import { useQuery } from '@tanstack/react-query'
import { Circle } from 'lucide-react'
import { BulkBar } from '../components/BulkBar'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { projectQuery } from '../queries'
import { useSelection } from '../selection'
import { KeepProvider, useKeep } from '../useAct'

export default function ProjectScreen({ id }: { id: number }) {
  const { data } = useQuery(projectQuery(id))
  const [rows, keep] = useKeep(data?.todos)
  const sel = useSelection()
  return (
    <Screen
      title={data?.project.name ?? ''}
      icon={<Circle size={26} color="#6e7178" strokeWidth={2} className="shrink-0" />}
      target={{ kind: 'project', id }}
      menu={[{ label: 'Select', onClick: sel.start }]}
      selection={sel}
    >
      <div className="mt-5">
        <KeepProvider value={keep}>
          {rows && <TodoList todos={rows} hidePlace reorder={{ kind: 'todos', key: projectQuery(id).queryKey }} />}
          <BulkBar />
        </KeepProvider>
      </div>
    </Screen>
  )
}
