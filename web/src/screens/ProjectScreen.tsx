import { useQuery } from '@tanstack/react-query'
import { Circle } from 'lucide-react'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { projectQuery } from '../queries'
import { KeepProvider, useKeep } from '../useAct'

export default function ProjectScreen({ id }: { id: number }) {
  const { data } = useQuery(projectQuery(id))
  const [rows, keep] = useKeep(data?.todos)
  return (
    <Screen
      title={data?.project.name ?? ''}
      icon={<Circle size={26} color="#6e7178" strokeWidth={2} className="shrink-0" />}
      target={{ kind: 'project', id }}
    >
      <div className="mt-5">
        <KeepProvider value={keep}>{rows && <TodoList todos={rows} hidePlace reorder={{ kind: 'todos', key: projectQuery(id).queryKey }} />}</KeepProvider>
      </div>
    </Screen>
  )
}
