import { useQuery } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { Link } from 'react-router'
import { FlagControl } from '../components/FlagsSheet'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { quadrantOf } from '../quadrants'
import { listQuery } from '../queries'
import type { Todo } from '../types'
import { KeepProvider, useAct, useKeep } from '../useAct'
import { ageDays, MatrixIcon } from './Matrix'

// Sortable: open, in Inbox or Anytime, no When date (a scheduled to-do is decided already).
const sortable = (t: Todo) => t.status === 'open' && !t.trashed && t.list !== 'someday' && t.start_on == null
const unsorted = (t: Todo) => sortable(t) && quadrantOf(t.urgent, t.important) === null

// One unsorted to-do at a time (the server's order: half-sorted, Inbox, the
// rest; oldest first). Each flag tap saves at once; the to-do stays until
// Next (Gautam: no auto-advance). Next on an unsorted one passes it for this
// visit. A chosen flag is not cleared here (the card does that). A tap on the
// row opens its card; an edit there that makes it unsortable (Trash, done, a
// When) moves on when the card closes. The buttons sit at the bottom, for the thumb.
export default function Sort() {
  const { data } = useQuery(listQuery('sort'))
  const [, keep] = useKeep(data) // for the card only
  const act = useAct()
  const [passed, setPassed] = useState<ReadonlySet<number>>(new Set())
  const [sorted, setSorted] = useState<ReadonlySet<number>>(new Set())
  const queue = data?.filter(unsorted) ?? []
  // The to-do on screen: its latest version from the list, or the last one seen
  // once a refetch has dropped it (sorted).
  const held = useRef<Todo | undefined>(undefined)
  const h = held.current && (data?.find((t) => t.id === held.current!.id) ?? keep.kept.get(held.current.id)?.todo ?? held.current)
  const stays = h && !passed.has(h.id) && (keep.open === h.id || sortable(h))
  const current = stays ? h : queue.find((t) => !passed.has(t.id))
  held.current = current
  // This visit's taps win over the list: a refetch can drop a sorted to-do
  // before its new flags reach the screen.
  const [tapped, setTapped] = useState<Record<number, { urgent: boolean | null; important: boolean | null }>>({})
  const value = (current && tapped[current.id]) ?? { urgent: current?.urgent ?? null, important: current?.important ?? null }

  const tap = (flag: 'urgent' | 'important', v: boolean) => {
    if (!current || value[flag] === v) return
    act(current, { type: 'flags', [flag]: v })
    const both = { ...value, [flag]: v }
    setTapped((m) => ({ ...m, [current.id]: both }))
    if (quadrantOf(both.urgent, both.important)) setSorted((s) => new Set(s).add(current.id))
  }

  return (
    <Screen title="Sort" icon={<MatrixIcon size={28} />} noAdd>
      {data && (
        <p data-counter className="mt-2 text-[15px] text-grey2">
          {sorted.size} sorted · {queue.length} left
        </p>
      )}
      <KeepProvider value={keep}>
        {current && (
          <div className="mt-5">
            <TodoList todos={[current]} />
            <p className="ml-[34px] text-[15px] text-grey2">
              {current.list === 'inbox' ? 'Inbox' : 'Anytime'} · added {ageDays(current.created_at, new Date())} d ago
            </p>
          </div>
        )}
      </KeepProvider>
      {data && !current && (
        <div className="mt-8 text-center text-[17px]">
          <p className="font-semibold">{queue.length === 0 ? 'All sorted' : 'Only passed to-dos left'}</p>
          <Link to="/matrix" className="mt-2 inline-grid h-11 place-items-center px-4 text-blue">
            Back to the Matrix
          </Link>
        </div>
      )}
      {current && keep.open == null && (
        <div className="fixed right-0 bottom-0 left-0 z-20 bg-bg0 px-[calc(env(safe-area-inset-left)+16px)] pt-3 pb-[calc(env(safe-area-inset-bottom)+14px)] min-[900px]:left-[320px]">
          <div className="mx-auto max-w-2xl">
            <FlagControl value={value} onTap={tap} />
            <button
              type="button"
              onClick={() => setPassed((s) => new Set(s).add(current.id))}
              className="mt-2 h-12 w-full rounded-full bg-bg3 text-[17px] font-semibold active:bg-bg5"
            >
              Next
            </button>
          </div>
        </div>
      )}
    </Screen>
  )
}
