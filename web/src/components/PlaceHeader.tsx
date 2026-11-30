import { ChevronRight } from 'lucide-react'
import { Link } from 'react-router'
import { PlaceIcon } from './PlaceIcon'

// The header of an area's or a project's group in Anytime and Someday, as
// in Things: its icon, the name and ›, a rule under it; a tap
// opens its page.
export function PlaceHeader({
  kind,
  id,
  name,
  icon,
  color,
}: {
  kind: 'area' | 'project'
  id: number
  name: string
  icon?: string | null
  color?: string | null
}) {
  return (
    <h2>
      <Link to={`/${kind}/${id}`} className="flex h-11 items-center gap-2 border-b border-bg3 text-[17px] font-bold active:bg-white/10">
        <PlaceIcon kind={kind} icon={icon} color={color} size={20} />
        <span className="truncate">{name}</span>
        <ChevronRight size={18} color="var(--color-grey1)" className="-ml-1 shrink-0" />
      </Link>
    </h2>
  )
}
