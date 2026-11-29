import { ChevronLeft } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { AddButton } from './AddButton'

// A screen right of Home: Back (only on the phone), the title with its icon, the content and the + button.
export function Screen({ title, icon, children }: { title: string; icon?: ReactNode; children?: ReactNode }) {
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
      {children}
      {/* shortcut: the + does nothing until Task 13 opens the new to-do card */}
      <AddButton onClick={() => {}} />
    </div>
  )
}
