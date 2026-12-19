import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { ApiError, actHabit, createHabit, type Habit } from '../api'
import { Sheet } from './Sheet'
import { showToast } from './Toast'

// New Habit, or Rename of a habit: one name field and its button.
export function HabitNameSheet({ habit, onClose }: { habit?: Habit; onClose(): void }) {
  const qc = useQueryClient()
  const [name, setName] = useState(habit?.name ?? '')
  const ref = useRef<HTMLInputElement>(null)
  const { mutate, isPending } = useMutation({
    mutationFn: () => (habit ? actHabit(habit.id, { type: 'rename', value: name }) : createHabit(name)),
    onSuccess: () => onClose(),
    // 400 (empty, too long) and 409 (the name is taken) say why.
    onError: (e) => showToast(e instanceof ApiError && (e.status === 400 || e.status === 409) ? capital(e.message) : "Couldn't save. Try again."),
    onSettled: () => {
      qc.invalidateQueries({ queryKey: ['habits'] })
      qc.invalidateQueries({ queryKey: ['habit'] })
    },
  })
  const unchanged = habit && name.trim() === habit.name
  return (
    <Sheet
      title={habit ? 'Rename Habit' : 'New Habit'}
      open
      onClose={onClose}
      onOpenAutoFocus={(e) => {
        e.preventDefault() // the name field, not ✕
        ref.current?.focus()
      }}
    >
      <form
        onSubmit={(e) => {
          e.preventDefault()
          if (unchanged) onClose()
          else if (name.trim() && !isPending) mutate()
        }}
        className="flex flex-col px-5 pb-5"
      >
        <input
          ref={ref}
          aria-label="Name"
          placeholder="Habit name"
          value={name}
          maxLength={80}
          onChange={(e) => setName(e.target.value)}
          enterKeyHint="done"
          className="h-11 rounded-lg bg-bg3 px-3 text-[17px] text-fg0 outline-none placeholder:text-grey1 focus-visible:ring-2 focus-visible:ring-blue"
        />
        <button
          type="submit"
          disabled={!name.trim() || isPending}
          className="mt-4 h-11 rounded-full bg-blue font-semibold text-bg0 active:brightness-90 disabled:opacity-40"
        >
          {habit ? 'Save' : 'Create'}
        </button>
      </form>
    </Sheet>
  )
}

// The server's messages start with "invalid: " or "conflict: ".
const capital = (m: string) => {
  const s = m.replace(/^(invalid|conflict): /, '')
  return s.charAt(0).toUpperCase() + s.slice(1)
}
