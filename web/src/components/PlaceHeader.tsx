import { Box, ChevronRight, Circle } from 'lucide-react'
import { Link } from 'react-router'

// The header of an area's or a project's group in Anytime and Someday, as
// in Things: the cube or the circle, the name and ›, a rule under it; a tap
// opens its page.
export function PlaceHeader({ kind, id, name }: { kind: 'area' | 'project'; id: number; name: string }) {
  return (
    <h2>
      <Link to={`/${kind}/${id}`} className="flex h-11 items-center gap-2 border-b border-bg3 text-[17px] font-bold active:bg-white/10">
        {kind === 'area' ? (
          <Box size={20} color="var(--color-aqua)" strokeWidth={1.75} className="shrink-0" />
        ) : (
          <Circle size={20} color="var(--color-blue)" strokeWidth={2} className="shrink-0" />
        )}
        <span className="truncate">{name}</span>
        <ChevronRight size={18} color="var(--color-grey1)" className="-ml-1 shrink-0" />
      </Link>
    </h2>
  )
}
