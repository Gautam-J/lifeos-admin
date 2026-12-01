import { CircleCheck } from 'lucide-react'
import { Link } from 'react-router'

// Today's "N done today" line: the day's wins, hidden at 0; it opens the Logbook.
export function DoneBar({ count }: { count?: number }) {
  if (!count) return null
  return (
    <Link to="/logbook" className="mb-2 flex min-h-11 items-center gap-2 text-[15px] text-green active:opacity-70">
      <CircleCheck size={16} aria-hidden />
      <span>
        <b>{count}</b> done today
      </span>
    </Link>
  )
}
