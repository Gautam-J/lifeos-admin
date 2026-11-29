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
  const { data, isPlaceholderData, isFetching, refetch } = useQuery(name === 'logbook' ? logbookQuery(pages) : listQuery(name))
  // While the next page loads, data is the pages before it; after a failed load, the button tries that page again.
  const loading = isPlaceholderData && isFetching
  const loaded = isPlaceholderData ? pages - 1 : pages
  const [rows, keep] = useKeep(data, name === 'trash')
  return (
    <Screen title={LIST_TITLES[name]} icon={<ListIcon name={name} size={28} />}>
      <div className="mt-5">
        <KeepProvider value={keep}>{rows && <TodoList todos={rows} />}</KeepProvider>
      </div>
      {name === 'logbook' && data?.length === loaded * 100 && (
        <button
          type="button"
          disabled={loading}
          aria-busy={loading}
          onClick={() => (isPlaceholderData ? refetch() : setPages((p) => p + 1))}
          className="mt-2 h-11 w-full rounded-lg text-[17px] text-[#6d9bf5] active:bg-white/10 disabled:text-[#8e8e93]"
        >
          {loading ? 'Loading…' : 'Load more'}
        </button>
      )}
    </Screen>
  )
}
