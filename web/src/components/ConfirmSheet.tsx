import { Sheet } from './Sheet'

// Asks before a step that cannot be undone from the app (Complete Project, Delete).
export function ConfirmSheet({
  title,
  message,
  confirm,
  open,
  onClose,
  onConfirm,
}: {
  title: string
  message: string
  confirm: string
  open: boolean
  onClose(): void
  onConfirm(): void
}) {
  return (
    <Sheet title={title} open={open} onClose={onClose}>
      <div className="px-5 pb-5">
        <p className="text-center text-fg0">{message}</p>
        <button
          type="button"
          onClick={onConfirm}
          className="mt-5 h-11 w-full rounded-full bg-blue font-semibold text-bg0 active:brightness-90"
        >
          {confirm}
        </button>
      </div>
    </Sheet>
  )
}
