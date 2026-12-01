import { useQuery } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { Link } from 'react-router'
import { FlagControl } from '../components/FlagsSheet'
import { Screen } from '../components/Screen'
import { TodoList } from '../components/TodoRow'
import { QUADRANTS, quadrantOf } from '../quadrants'
import { listQuery } from '../queries'
import type { Action, Quadrant, Todo } from '../types'
import { KeepProvider, useAct, useKeep } from '../useAct'
import { ageDays, MatrixIcon } from './Matrix'

type Flags = { urgent?: boolean; important?: boolean }
const unsorted = (t: Todo) => t.status === 'open' && !t.trashed && t.list !== 'someday' && quadrantOf(t.urgent, t.important) === null

// One unsorted to-do at a time (the server's order: half-sorted, Inbox, the
// rest; oldest first). Both flags set saves at once and shows the next one.
// Skip lasts for this visit. A chosen flag is not cleared here (the card does
// that). A tap on the row opens its card, where it can be trashed or edited.
export default function Sort() {
  const { data } = useQuery(listQuery('sort'))
  const [, keep] = useKeep(data) // for the card only: a kept row would hold a sorted to-do in the queue
  const rows = data
  const act = useAct()
  const [skipped, setSkipped] = useState<ReadonlySet<number>>(new Set())
  const [draft, setDraft] = useState<Flags & { id?: number }>({})
  const [sorted, setSorted] = useState(0)
  const [last, setLast] = useState<{ todo: Todo; q: Quadrant } | null>(null)
  const queue = rows?.filter(unsorted) ?? []
  // The to-do whose card is open stays until the card closes, though an edit
  // there (flags, When, Someday) took it out of the queue.
  const held = useRef<Todo | undefined>(undefined)
  const current = (keep.open != null && keep.open === held.current?.id ? (rows?.find((t) => t.id === keep.open) ?? held.current) : undefined) ?? queue.find((t) => !skipped.has(t.id))
  held.current = current
  const { id: draftId, ...drafted } = draft
  const mine: Flags = current && draftId === current.id ? drafted : {}
  const value = { urgent: mine.urgent ?? current?.urgent ?? null, important: mine.important ?? current?.important ?? null }

  const tap = (flag: 'urgent' | 'important', v: boolean) => {
    if (!current || value[flag] === v) return
    const next = { ...mine, [flag]: v }
    const both = { ...value, [flag]: v }
    const q = quadrantOf(both.urgent, both.important)
    if (!q) return setDraft({ ...next, id: current.id })
    act(current, { type: 'flags', ...next } as Action)
    setLast({ todo: current, q })
    setSorted((n) => n + 1)
    setDraft({})
  }
  const undo = () => {
    if (!last) return
    act(last.todo, { type: 'flags', urgent: last.todo.urgent ?? null, important: last.todo.important ?? null })
    setSorted((n) => n - 1)
    setLast(null)
  }

  return (
    <Screen title="Sort" icon={<MatrixIcon size={28} />}>
      {rows && (
        <p data-counter className="mt-2 text-[15px] text-grey2">
          {sorted} sorted · {queue.length} left
        </p>
      )}
      <KeepProvider value={keep}>
        {current && (
          <div className="mt-5">
            <TodoList todos={[current]} />
            <p className="ml-[34px] text-[15px] text-grey2">
              {current.list === 'inbox' ? 'Inbox' : 'Anytime'} · added {ageDays(current.created_at, new Date())} d ago
            </p>
            <div className="mt-5">
              <FlagControl value={value} onTap={tap} />
            </div>
            <button
              type="button"
              onClick={() => setSkipped((s) => new Set(s).add(current.id))}
              className="mt-2 h-11 w-full rounded-full text-[17px] text-blue active:bg-white/10"
            >
              Skip
            </button>
          </div>
        )}
      </KeepProvider>
      {rows && !current && (
        <div className="mt-8 text-center text-[17px]">
          <p className="font-semibold">{queue.length === 0 ? 'All sorted' : 'Only skipped to-dos left'}</p>
          <Link to="/matrix" className="mt-2 inline-grid h-11 place-items-center px-4 text-blue">
            Back to the Matrix
          </Link>
        </div>
      )}
      {last && (
        <div role="status" className="mt-4 flex items-center justify-between rounded-full bg-bg3 px-4 text-[16px]">
          <span>Moved to {QUADRANTS[last.q].name}</span>
          <button type="button" onClick={undo} className="h-11 px-2 font-semibold text-blue">
            Undo
          </button>
        </div>
      )}
    </Screen>
  )
}
