import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import type { ListName } from '../api'
import { LIST_TITLES, ListIcon } from '../components/ListIcon'
import { PlaceHeader } from '../components/PlaceHeader'
import { BulkBar } from '../components/BulkBar'
import { DoneBar } from '../components/DoneBar'
import { NewBar } from '../components/NewBar'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { listOf, todayIST } from '../dates'
import { groupByPlace } from '../place'
import { listQuery, logbookQuery, sidebarQuery } from '../queries'
import { useSelection } from '../selection'
import { KeepProvider, useKeep } from '../useAct'

// Inbox, Today, Anytime, Someday, Logbook and Trash: one list of rows;
// Anytime and Someday grouped under area and project headers.
export default function ListScreen({ name }: { name: Exclude<ListName, 'upcoming' | 'repeating'> }) {
  const [pages, setPages] = useState(1)
  const [failed, setFailed] = useState(false)
  const { data, isPlaceholderData, isFetching, isError } = useQuery(name === 'logbook' ? logbookQuery(pages) : listQuery(name))
  // While the next page loads, data is the pages before it.
  const loading = isPlaceholderData && isFetching
  const loaded = isPlaceholderData ? pages - 1 : pages
  // A failed load of more pages has no rows of its own: go back to the pages
  // shown before (still cached), and the button tries again.
  if (isError && !data && pages > 1) {
    setPages(pages - 1)
    setFailed(true)
  }
  // A to-do whose new When takes it out of Today leaves at once, not when the
  // server answers (a bulk When has no open card to hold it); kept rows stay.
  const today = todayIST(new Date())
  const [rows, keep] = useKeep(name === 'today' ? data?.filter((t) => listOf(t, today) === 'today') : data, name === 'trash')
  const sel = useSelection()
  const selectable = name !== 'logbook' && name !== 'trash'
  const { data: sidebar, isPending, errorUpdateCount } = useQuery(sidebarQuery())
  // The groups wait for the sidebar, which names them, until it has failed
  // once: then the rows go ungrouped, not blank. (errorUpdateCount stays up
  // while the rows' own sidebar observers refetch it, so the rows do not flicker.)
  const grouped = name === 'anytime' || name === 'someday'
  const waiting = !sidebar && isPending && errorUpdateCount === 0
  // Rows drag in the Inbox, in Today (its own order) and in each group of
  // Anytime and Someday; not when those show ungrouped.
  const reorder = name === 'logbook' || name === 'trash' ? undefined : { kind: name === 'today' ? ('today' as const) : ('todos' as const), key: listQuery(name).queryKey }
  return (
    <Screen
      title={LIST_TITLES[name]}
      icon={<ListIcon name={name} size={28} />}
      target={name === 'logbook' || name === 'trash' ? undefined : { kind: name }}
      menu={selectable ? [{ label: 'Select', onClick: sel.start }] : undefined}
      selection={selectable ? sel : undefined}
    >
      <div className="mt-5">
        <KeepProvider value={keep}>
          {name === 'today' && <DoneBar count={sidebar?.done_today} />}
          {name === 'today' && data && <NewBar todos={data} />}
          {rows && !waiting && !(grouped && sidebar) && <TodoList todos={rows} reorder={grouped ? undefined : reorder} />}
          {rows &&
            grouped &&
            sidebar &&
            groupByPlace(rows, sidebar).map((g) =>
              g.kind === 'none' ? (
                <TodoList key={g.key} todos={g.todos} reorder={reorder} />
              ) : (
                <section key={g.key} aria-label={g.name} className="mt-8 first:mt-0">
                  <PlaceHeader kind={g.kind} id={g.id!} name={g.name!} icon={g.icon} color={g.icon_color} />
                  <div className="mt-1">
                    <TodoList todos={g.todos} hidePlace reorder={reorder} />
                  </div>
                </section>
              ),
            )}
          <BulkBar />
        </KeepProvider>
      </div>
      {name === 'logbook' && data?.length === loaded * 100 && (
        <button
          type="button"
          disabled={loading}
          aria-busy={loading}
          onClick={() => {
            setFailed(false)
            setPages(pages + 1)
          }}
          className="mt-2 h-11 w-full rounded-lg text-[17px] text-blue active:bg-white/10 disabled:text-grey2"
        >
          {loading ? 'Loading…' : failed ? 'Try again' : 'Load more'}
        </button>
      )}
    </Screen>
  )
}
