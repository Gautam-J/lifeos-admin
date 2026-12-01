import { ChevronLeft } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'
import { SelectionProvider, type Selection } from '../selection'
import type { Target } from '../types'
import { AddButton } from './AddButton'
import { HeaderMenu, type MenuItem } from './HeaderMenu'
import { NewTodoCard } from './NewTodoCard'

// A screen right of Home: Back (only on the phone), the title with its icon,
// the content and the + button, which opens the new to-do card at the top
// (also on arrival from Home's +). target: where its new to-dos go, the Inbox
// when the screen has no list of its own. menu: the items of "…" top right;
// selection: the screen's selection mode, where Done takes the place of "…".
export function Screen({
  title,
  icon,
  target = { kind: 'inbox' },
  menu,
  selection,
  noAdd,
  children,
}: {
  title: ReactNode
  icon?: ReactNode
  target?: Target
  menu?: MenuItem[]
  selection?: Selection
  noAdd?: boolean // no + button (Sort: its own buttons fill the bottom)
  children?: ReactNode
}) {
  const location = useLocation()
  const navigate = useNavigate()
  const arrived = (location.state as { add?: boolean } | null)?.add === true
  const [adding, setAdding] = useState(arrived)
  // The flag opens the card once: a return to this history entry (Back, a reload) does not open it again.
  useEffect(() => {
    if (arrived) navigate(location.pathname, { replace: true, state: null })
  }, [arrived, navigate, location.pathname])
  return (
    <div className="mx-auto max-w-2xl pt-[calc(env(safe-area-inset-top)+12px)] pr-[calc(env(safe-area-inset-right)+16px)] pl-[calc(env(safe-area-inset-left)+16px)] pb-[calc(env(safe-area-inset-bottom)+88px)]">
      <div className="flex items-center">
        <Link to="/" aria-label="Back" className="grid size-11 place-items-center rounded-full bg-bg1 min-[900px]:hidden">
          <ChevronLeft size={26} />
        </Link>
        <div className="ml-auto">
          {selection?.on ? (
            <button type="button" onClick={selection.stop} className="h-11 rounded-full bg-blue px-5 text-[17px] font-semibold text-bg0 active:brightness-90">
              Done
            </button>
          ) : (
            !!menu?.length && <HeaderMenu items={menu} />
          )}
        </div>
      </div>
      {/* tabIndex: the UndoBar hands the focus here when its button goes away */}
      <h1 tabIndex={-1} className="mt-6 flex min-w-0 items-center gap-2.5 text-[28px] font-bold text-fg1 outline-none min-[900px]:mt-10">
        {icon}
        {typeof title === 'string' ? <span className="truncate">{title}</span> : title}
      </h1>
      {adding && <NewTodoCard target={target} onDone={() => setAdding(false)} />}
      <SelectionProvider value={selection ?? null}>{children}</SelectionProvider>
      {!selection?.on && !noAdd && <AddButton onClick={() => setAdding(true)} />}
    </div>
  )
}
