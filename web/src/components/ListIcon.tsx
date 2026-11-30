import type { ReactElement } from 'react'
import type { ListName } from '../api'

export const LIST_TITLES: Record<ListName, string> = {
  inbox: 'Inbox',
  today: 'Today',
  upcoming: 'Upcoming',
  anytime: 'Anytime',
  someday: 'Someday',
  logbook: 'Logbook',
  trash: 'Trash',
  repeating: 'Repeating',
}

// The Things icons, drawn after the iOS screenshots. Holes are even-odd cut-outs, so they work on any background.
const shapes: Record<ListName, ReactElement> = {
  repeating: (
    <g>
      <circle cx="12" cy="12" r="10" fill="var(--color-blue)" />
      <path fill="none" stroke="var(--color-bg0)" strokeWidth="2.2" strokeLinecap="round" d="M16.6 9.6A5 5 0 1 0 17 12.6" />
      <path fill="var(--color-bg0)" d="M13.8 9.9h4.2V5.7z" />
    </g>
  ),
  inbox: (
    <path
      fill="var(--color-blue)"
      fillRule="evenodd"
      d="M6 2h12a4 4 0 0 1 4 4v12a4 4 0 0 1-4 4H6a4 4 0 0 1-4-4V6a4 4 0 0 1 4-4zM5.2 4.3a1 1 0 0 0-1 1v7.3h4.4v6.6a.6.6 0 0 0 .6.6h5.6a.6.6 0 0 0 .6-.6v-6.6h4.4V5.3a1 1 0 0 0-1-1z"
    />
  ),
  today: (
    <path
      fill="var(--color-yellow)"
      stroke="var(--color-yellow)"
      strokeLinejoin="round"
      d="M11.525 2.295a.53.53 0 0 1 .95 0l2.31 4.679a2.123 2.123 0 0 0 1.595 1.16l5.166.756a.53.53 0 0 1 .294.904l-3.736 3.638a2.123 2.123 0 0 0-.611 1.878l.882 5.14a.53.53 0 0 1-.771.56l-4.618-2.428a2.122 2.122 0 0 0-1.973 0L6.396 21.01a.53.53 0 0 1-.77-.56l.881-5.139a2.122 2.122 0 0 0-.611-1.879L2.16 9.795a.53.53 0 0 1 .294-.906l5.165-.755a2.122 2.122 0 0 0 1.597-1.16z"
    />
  ),
  upcoming: (
    <g fill="var(--color-red)">
      <path fillRule="evenodd" d="M6.5 3h11A3.5 3.5 0 0 1 21 6.5v1.8H3V6.5A3.5 3.5 0 0 1 6.5 3zM8.4 5.6a.9.9 0 1 0-1.8 0 .9.9 0 0 0 1.8 0zm9 0a.9.9 0 1 0-1.8 0 .9.9 0 0 0 1.8 0z" />
      <path fill="none" stroke="var(--color-red)" strokeWidth="2" d="M6.5 4h11A2.5 2.5 0 0 1 20 6.5v11a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 4 17.5v-11A2.5 2.5 0 0 1 6.5 4z" />
      <path stroke="var(--color-red)" strokeWidth="1.5" strokeLinecap="round" d="M7.6 11h1.4m2.3 0h1.4m2.3 0h1.4M7.6 13.8h1.4m2.3 0h1.4m2.3 0h1.4M7.6 16.6h1.4m2.3 0h1.4m2.3 0h1.4" />
    </g>
  ),
  anytime: (
    <g stroke="var(--color-aqua)" strokeLinecap="round" strokeLinejoin="round">
      <path fill="var(--color-aqua)" stroke="var(--color-aqua)" strokeWidth="1.2" d="M12 2.8l9 4.7-9 4.7-9-4.7z" />
      <path fill="none" strokeWidth="2.3" d="M3.3 12.1l8.7 4.5 8.7-4.5M3.3 16.4l8.7 4.5 8.7-4.5" />
    </g>
  ),
  someday: (
    <g fill="var(--color-orange)">
      <rect x="2" y="3.5" width="20" height="5" rx="1" />
      <path fillRule="evenodd" d="M3.5 9.8h17v9.7a1 1 0 0 1-1 1h-15a1 1 0 0 1-1-1zm6 2.4a.8.8 0 0 0 0 1.6h5a.8.8 0 0 0 0-1.6z" />
    </g>
  ),
  logbook: (
    <g>
      <rect x="7" y="2.5" width="13" height="17.5" rx="2" fill="none" stroke="var(--color-green)" strokeWidth="1.6" />
      <rect x="4" y="4.5" width="13" height="17" rx="2" fill="var(--color-green)" />
      <path fill="none" stroke="var(--color-bg0)" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" d="M7.4 13.2l2.4 2.5 4.2-5" />
    </g>
  ),
  trash: (
    <g fill="var(--color-grey1)">
      <path fill="none" stroke="var(--color-grey1)" strokeWidth="1.8" strokeLinecap="round" d="M3.5 5.8h17M9 5.8V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v1.8" />
      <path d="M5.4 8h13.2l-.9 12.1a2 2 0 0 1-2 1.9H8.3a2 2 0 0 1-2-1.9z" />
    </g>
  ),
}

export function ListIcon({ name, size = 26 }: { name: ListName; size?: number }) {
  return (
    <svg viewBox="0 0 24 24" width={size} height={size} aria-hidden="true" className="shrink-0">
      {shapes[name]}
    </svg>
  )
}
