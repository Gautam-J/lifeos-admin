// The icon of Habits, drawn like the list icons: a purple ring, nearly
// closed, with a check, for a day ticked in a row of days.
export function HabitsIcon({ size = 26 }: { size?: number }) {
  return (
    <svg viewBox="0 0 24 24" width={size} height={size} aria-hidden="true" className="shrink-0">
      <circle cx="12" cy="12" r="10" fill="var(--color-purple)" />
      <path fill="none" stroke="var(--color-bg0)" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" d="M7.4 12.4l3.1 3.1 6.1-6.6" />
    </svg>
  )
}
