import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { ListName } from '../api'
import { LIST_TITLES, ListIcon } from '../components/ListIcon'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { listQuery, logbookQuery } from '../queries'
import { KeepProvider, useKeep } from '../useAct'

// Inbox, Today, Anytime, Someday, Logbook and Trash: one list of rows.
export default function ListScreen({ name }: { name: Exclude<ListName, 'upcoming'> }) {
  const [pages, setPages] = useState(1)
  const { data } = useQuery(name === 'logbook' ? logbookQuery(pages) : listQuery(name))
  const [rows, keep] = useKeep(data, name === 'trash')
  return (
    <Screen title={LIST_TITLES[name]} icon={<ListIcon name={name} size={28} />}>
      <div className="mt-5">
        <KeepProvider value={keep}>{rows && <TodoList todos={rows} />}</KeepProvider>
      </div>
      {name === 'logbook' && data?.length === pages * 100 && (
        <button
          type="button"
          onClick={() => setPages((p) => p + 1)}
          className="mt-2 h-11 w-full rounded-lg text-[17px] text-[#6d9bf5] active:bg-white/10"
        >
          Load more
        </button>
      )}
    </Screen>
  )
}
