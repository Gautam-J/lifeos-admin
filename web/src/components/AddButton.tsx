import { Plus } from 'lucide-react'

// The round blue + at the bottom right; hidden while a card is open (data-card), as in Things.
export function AddButton({ onClick, className = '' }: { onClick(): void; className?: string }) {
  return (
    <button
      type="button"
      aria-label="New To-Do"
      onClick={onClick}
      className={`fixed right-[calc(env(safe-area-inset-right)+18px)] bottom-[calc(env(safe-area-inset-bottom)+14px)] grid size-[50px] place-items-center rounded-full bg-[#4a80ec] text-white shadow-[0_4px_14px_rgba(0,0,0,0.5)] transition-transform active:scale-95 [body:has([data-card])_&]:hidden ${className}`}
    >
      <Plus size={30} strokeWidth={1.75} />
    </button>
  )
}
