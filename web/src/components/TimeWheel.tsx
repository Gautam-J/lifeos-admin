import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react'
import { timeOfDay } from '../dates'

const ITEM = 44 // px per row, a 44 px target; five rows show, the middle one is the selection
const HOURS = Array.from({ length: 24 }, (_, h) => String(h).padStart(2, '0'))
const MINUTES = Array.from({ length: 12 }, (_, i) => String(i * 5).padStart(2, '0'))

// One scroll-snap column. A listbox: the arrow keys move the selection, and
// the screen reader reads the active option. width: a Tailwind width class.
export function Column({
  label,
  options,
  index,
  onChange,
  autoFocus,
  width = 'w-16',
}: {
  label: string
  options: string[]
  index: number
  onChange(i: number): void
  autoFocus?: boolean
  width?: string
}) {
  const ref = useRef<HTMLDivElement>(null)
  const id = useId()
  useEffect(() => {
    if (autoFocus) ref.current!.focus({ preventScroll: true })
  }, [autoFocus])
  const pick = (i: number) => onChange(Math.max(0, Math.min(options.length - 1, i)))
  // The scroll follows a selection made by key or tap; a scroll by finger sets the selection (onScroll), so the two agree.
  useLayoutEffect(() => {
    const el = ref.current!
    if (Math.round(el.scrollTop / ITEM) !== index) el.scrollTop = index * ITEM
  }, [index])
  return (
    <div
      ref={ref}
      role="listbox"
      tabIndex={0}
      aria-label={label}
      aria-activedescendant={`${id}-${index}`}
      onScroll={(e) => pick(Math.round(e.currentTarget.scrollTop / ITEM))}
      onKeyDown={(e) => {
        const step = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0
        if (!step) return
        e.preventDefault()
        pick(index + step)
      }}
      className={`relative h-[220px] ${width} snap-y snap-mandatory overflow-y-auto py-[88px] text-center [mask-image:linear-gradient(transparent,#000_35%,#000_65%,transparent)] [scrollbar-width:none] focus-visible:outline-2 focus-visible:outline-[#6d9bf5]`}
    >
      {options.map((o, i) => (
        <div
          key={o}
          id={`${id}-${i}`}
          role="option"
          aria-selected={i === index}
          onClick={() => pick(i)}
          className={`grid h-11 snap-center place-items-center tabular-nums ${i === index ? 'text-[24px] text-white' : 'text-[20px] text-[#8e8e93]'}`}
        >
          {o}
        </div>
      ))}
    </div>
  )
}

// The reminder time: hours 00–23 and minutes in steps of 5. Without a value it starts at the next full hour, as Things does.
export function TimeWheel({ value, onSet, onCancel }: { value: string | null; onSet(t: string): void; onCancel(): void }) {
  const start = value ?? `${HOURS[(Number(timeOfDay(new Date().toISOString()).slice(0, 2)) + 1) % 24]}:00`
  const [hour, setHour] = useState(Number(start.slice(0, 2)))
  const [minute, setMinute] = useState(Math.floor(Number(start.slice(3, 5)) / 5))
  const button = 'h-11 flex-1 rounded-full bg-[#4b5058] text-[17px] font-semibold active:bg-[#5a5f68]'
  return (
    <div role="group" aria-label="Reminder time" className="rounded-[28px] bg-[#31353b] p-4 shadow-[0_8px_30px_rgba(0,0,0,0.6)]">
      <div className="relative flex justify-center gap-6">
        <div aria-hidden="true" className="absolute inset-x-0 top-[88px] h-11 rounded-full bg-[#505358]" />
        <Column label="Hour" options={HOURS} index={hour} onChange={setHour} autoFocus />
        <Column label="Minute" options={MINUTES} index={minute} onChange={setMinute} />
      </div>
      <div className="mt-4 flex gap-3">
        <button type="button" onClick={onCancel} className={button}>
          Cancel
        </button>
        <button type="button" onClick={() => onSet(`${HOURS[hour]}:${MINUTES[minute]}`)} className={button}>
          Set
        </button>
      </div>
    </div>
  )
}
