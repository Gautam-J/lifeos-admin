import { useQuery } from '@tanstack/react-query'
import { useEffect } from 'react'
import { ApiError } from '../api'
import { LIST_TITLES, ListIcon } from '../components/ListIcon'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { listOf, todayIST } from '../dates'
import { todoQuery } from '../queries'
import { KeepProvider, useKeep } from '../useAct'

const missing = (e: unknown) => e instanceof ApiError && e.status === 404

// /t/:id, the link of a reminder: the to-do's list name and its card, open.
export default function TodoLink({ id }: { id: number }) {
  const { data, error } = useQuery({ ...todoQuery(id), retry: (n, e) => n < 1 && !missing(e) })
  const [rows, keep] = useKeep(data && [data.todo], data?.todo.trashed)
  const loaded = !!data
  useEffect(() => {
    if (loaded) keep.setOpen(id)
  }, [loaded, keep, id])
  const name = data && (data.todo.repeat ? 'upcoming' : listOf(data.todo, todayIST(new Date()))) // a template shows in Upcoming
  return (
    <Screen title={name ? LIST_TITLES[name] : missing(error) ? 'To-Do' : ''} icon={name && <ListIcon name={name} size={28} />}>
      <div className="mt-5">
        <KeepProvider value={keep}>{rows && <TodoList todos={rows} />}</KeepProvider>
        {missing(error) && <p className="mt-6 text-[#8b8f97]">This to-do doesn't exist.</p>}
      </div>
    </Screen>
  )
}
