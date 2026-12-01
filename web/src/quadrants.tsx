import { Ban, CalendarClock, CircleAlert, Forward, type LucideIcon } from 'lucide-react'
import { colorVar, type IconColor } from './icons'
import type { Quadrant, Todo } from './types'

// The quadrant follows from both flags; one flag not set is unsorted (the
// generated column of migration 00011 and quadrantOf in Go).
export function quadrantOf(urgent?: boolean | null, important?: boolean | null): Quadrant | null {
  if (urgent == null || important == null) return null
  return urgent ? (important ? 'do_first' : 'delegate') : important ? 'schedule' : 'delete'
}

export const QUADRANT_ORDER: Quadrant[] = ['do_first', 'schedule', 'delegate', 'delete']

export const QUADRANTS: Record<Quadrant, { name: string; Icon: LucideIcon; color: IconColor }> = {
  do_first: { name: 'Do First', Icon: CircleAlert, color: 'red' },
  schedule: { name: 'Schedule', Icon: CalendarClock, color: 'yellow' },
  delegate: { name: 'Delegate', Icon: Forward, color: 'aqua' },
  delete: { name: 'Delete', Icon: Ban, color: 'grey' },
}

export const isQuadrant = (s: string | undefined): s is Quadrant => !!s && s in QUADRANTS

export function QuadrantIcon({ q, size, muted }: { q: Quadrant; size: number; muted?: boolean }) {
  const { Icon, color } = QUADRANTS[q]
  return <Icon size={size} color={muted ? 'var(--color-grey0)' : colorVar(color)} strokeWidth={2} className="shrink-0" aria-hidden />
}

// The row marker before a title: nothing while unsorted.
export function QuadrantMark({ todo }: { todo: Todo }) {
  const q = quadrantOf(todo.urgent, todo.important)
  if (!q) return null
  return (
    <span data-quadrant={q} className="shrink-0">
      <QuadrantIcon q={q} size={13} muted={todo.status !== 'open'} />
      <span className="sr-only">{QUADRANTS[q].name}: </span>
    </span>
  )
}
