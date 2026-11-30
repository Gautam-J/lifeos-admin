import { Box, Circle } from 'lucide-react'
import { colorVar, ICON_COLORS, ICONS, type IconColor } from '../icons'

// An area's or a project's icon in its colour. Without one (or with a name the
// list no longer has) the defaults: an area's cube in aqua, a project's circle in blue.
export function PlaceIcon({ kind, icon, color, size }: { kind: 'area' | 'project'; icon?: string | null; color?: string | null; size: number }) {
  const found = ICONS.find((i) => i.name === icon)
  const c = ICON_COLORS.includes(color as IconColor) ? (color as IconColor) : kind === 'area' ? 'aqua' : 'blue'
  if (found) return <found.Icon size={size} color={colorVar(c)} strokeWidth={1.75} className="shrink-0" />
  return kind === 'area' ? (
    <Box size={size} color={colorVar('aqua')} strokeWidth={1.75} className="shrink-0" />
  ) : (
    <Circle size={size} color={colorVar('blue')} strokeWidth={2} className="shrink-0" />
  )
}
