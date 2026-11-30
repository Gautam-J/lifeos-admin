import { X } from 'lucide-react'
import type { CSSProperties, ReactNode } from 'react'
import { Drawer } from 'vaul'

// The panels of the card (When, Move, Deadline): a floating card at the
// bottom of the phone, a centred dialog from 900 px. A dialog (vaul on
// Radix): it takes and traps the focus (without autoFocus vaul leaves it
// outside), its title names it, and Esc, ✕ or a tap outside closes it. No
// drag closes it, so the lists and the time wheel inside scroll freely.
// onEscape may preventDefault to keep the sheet open (the When sheet closes its time wheel first).
// onOpenAutoFocus may preventDefault to focus a field instead of the first button.
// buttons: the header's own buttons in place of ✕ (the Repeat sheet's ✕ or ‹ and ✓).
export function Sheet({
  title,
  open,
  onClose,
  onEscape,
  onOpenAutoFocus,
  buttons,
  children,
}: {
  title: string
  open: boolean
  onClose(): void
  onEscape?(e: KeyboardEvent): void
  onOpenAutoFocus?(e: Event): void
  buttons?: ReactNode
  children: ReactNode
}) {
  return (
    <Drawer.Root open={open} onOpenChange={(o) => !o && onClose()} handleOnly autoFocus>
      <Drawer.Portal>
        <Drawer.Overlay className="fixed inset-0 z-40 bg-bg-dim/50" />
        <Drawer.Content
          aria-describedby={undefined}
          onEscapeKeyDown={onEscape}
          onOpenAutoFocus={onOpenAutoFocus}
          // Slide in from below the screen, not from just below the card; no
          // ::after (vaul's cover for a drag past the bottom edge of a full-width sheet).
          style={{ '--initial-transform': '100vh' } as CSSProperties}
          className="fixed after:hidden inset-x-[22px] bottom-[calc(env(safe-area-inset-bottom)+22px)] z-50 flex max-h-[calc(100dvh-env(safe-area-inset-top)-44px)] flex-col rounded-[30px] bg-bg1 text-[17px] text-fg0 shadow-[0_8px_40px_rgba(0,0,0,0.6)] outline-none min-[900px]:inset-0 min-[900px]:m-auto min-[900px]:h-fit min-[900px]:w-[360px]"
        >
          <div className="relative grid h-[68px] shrink-0 place-items-center">
            <Drawer.Title className="font-semibold text-fg1">{title}</Drawer.Title>
            {buttons ?? (
              <Drawer.Close aria-label="Close" className="absolute top-3 right-3 grid size-11 place-items-center rounded-full bg-bg3 active:bg-bg5">
                <X size={24} strokeWidth={2} color="var(--color-fg0)" />
              </Drawer.Close>
            )}
          </div>
          {children}
        </Drawer.Content>
      </Drawer.Portal>
    </Drawer.Root>
  )
}

// A row of a sheet: icon, label and a check on the current choice.
export function SheetRow({ icon, label, checked, onClick }: { icon: ReactNode; label: ReactNode; checked?: boolean; onClick(): void }) {
  return (
    <button type="button" onClick={onClick} aria-pressed={checked} className="flex h-11 w-full items-center gap-3 rounded-lg text-left active:bg-white/10">
      <span className="grid w-7 shrink-0 place-items-center">{icon}</span>
      <span className="min-w-0 flex-1 truncate">{label}</span>
      {checked && <Check />}
    </button>
  )
}

const Check = () => (
  <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true" className="shrink-0">
    <path d="M5 12.5l4.5 4.5L19 6.5" fill="none" stroke="var(--color-blue)" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" />
  </svg>
)
