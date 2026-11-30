import { createContext, useContext, useState } from 'react'

// Selection mode of one screen: on, the rows show a circle and a tap
// selects; ids are the selected to-dos.
export type Selection = {
  on: boolean
  ids: ReadonlySet<number>
  start(): void
  stop(): void
  toggle(id: number): void
  all(ids: number[]): void
}

const none: ReadonlySet<number> = new Set()

export function useSelection(): Selection {
  const [ids, setIds] = useState<ReadonlySet<number> | null>(null) // null: not in selection mode
  return {
    on: ids !== null,
    ids: ids ?? none,
    start: () => setIds(new Set()),
    stop: () => setIds(null),
    toggle: (id) =>
      setIds((s) => {
        if (!s) return s
        const next = new Set(s)
        if (!next.delete(id)) next.add(id)
        return next
      }),
    all: (list) => setIds((s) => s && new Set(list)),
  }
}

const SelectionContext = createContext<Selection | null>(null)
export const SelectionProvider = SelectionContext.Provider
export const useScreenSelection = () => useContext(SelectionContext)
