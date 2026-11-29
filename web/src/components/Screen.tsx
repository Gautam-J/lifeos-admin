import { ChevronLeft } from 'lucide-react'
import { useEffect, useState, type ReactNode } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'
import type { Target } from '../types'
import { AddButton } from './AddButton'
import { NewTodoCard } from './NewTodoCard'

// A screen right of Home: Back (only on the phone), the title with its icon,
// the content and the + button, which opens the new to-do card at the top
// (also on arrival from Home's +). target: where its new to-dos go, the Inbox
// when the screen has no list of its own.
export function Screen({ title, icon, target = { kind: 'inbox' }, children }: { title: string; icon?: ReactNode; target?: Target; children?: ReactNode }) {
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
      <Link to="/" aria-label="Back" className="grid size-11 place-items-center rounded-full bg-[#1c1d21] min-[900px]:hidden">
        <ChevronLeft size={26} />
      </Link>
      {/* tabIndex: the UndoBar hands the focus here when its button goes away */}
      <h1 tabIndex={-1} className="mt-6 flex min-w-0 items-center gap-2.5 text-[28px] font-bold outline-none min-[900px]:mt-10">
        {icon}
        <span className="truncate">{title}</span>
      </h1>
      {adding && <NewTodoCard target={target} onDone={() => setAdding(false)} />}
      {children}
      <AddButton onClick={() => setAdding(true)} />
    </div>
  )
}
