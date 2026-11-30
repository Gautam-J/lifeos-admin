import { Ellipsis } from 'lucide-react'
import { useEffect, useRef, useState, type ReactNode } from 'react'

export type MenuItem = { label: string; icon?: ReactNode; onClick(): void }

// "…" and its menu (r2/15): a floating panel under the button, or over it
// (up, in the bulk bar). A pick, Esc or a tap outside closes it.
export function HeaderMenu({ items, up = false, className }: { items: MenuItem[]; up?: boolean; className?: string }) {
  const [open, setOpen] = useState(false)
  const button = useRef<HTMLButtonElement>(null)
  const menu = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (open) menu.current?.querySelector('button')?.focus({ preventScroll: true })
  }, [open])
  const close = () => {
    setOpen(false)
    button.current?.focus({ preventScroll: true })
  }
  return (
    <div className="relative">
      <button
        ref={button}
        type="button"
        aria-label="More"
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
        className={className ?? 'grid size-11 place-items-center rounded-full bg-[#1c1d21] active:bg-white/10'}
      >
        <Ellipsis size={24} />
      </button>
      {open && (
        <>
          <div aria-hidden="true" className="fixed inset-0 z-40" onClick={() => setOpen(false)} />
          <div
            ref={menu}
            role="menu"
            onKeyDown={(e) => e.key === 'Escape' && close()}
            className={`absolute right-0 z-50 w-[240px] rounded-[22px] bg-[#2d3137] py-2 text-[17px] text-white shadow-[0_8px_40px_rgba(0,0,0,0.6)] ${up ? 'bottom-full mb-2' : 'top-full mt-2'}`}
          >
            {items.map((it) => (
              <button
                key={it.label}
                type="button"
                role="menuitem"
                onClick={() => {
                  setOpen(false)
                  it.onClick()
                }}
                className="flex h-11 w-full items-center gap-3 px-5 text-left active:bg-white/10"
              >
                {it.icon && <span className="grid w-6 shrink-0 place-items-center text-[#6d9bf5]">{it.icon}</span>}
                {it.label}
              </button>
            ))}
          </div>
        </>
      )}
    </div>
  )
}
