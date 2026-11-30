import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CirclePause, CirclePlay, CirclePlus, RotateCw, X } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router'
import { repeatAction } from '../api'
import { MONTHS } from '../dates'
import { todoQuery } from '../queries'
import { repeatText } from '../repeat'
import type { RepeatActionType, Todo } from '../types'
import { refetchWhenIdle } from '../useAct'
import { ConfirmSheet } from './ConfirmSheet'
import { HeaderMenu } from './HeaderMenu'
import { showToast } from './Toast'

const dayMonth = (d: string) => `${Number(d.slice(8))} ${MONTHS[Number(d.slice(5, 7)) - 1]}`

// The blue ↻ of a template (rows and card).
export const RepeatIcon = () => (
  <span aria-hidden="true" className="grid size-[17px] shrink-0 place-items-center rounded-full bg-[#4a80ec]">
    <RotateCw size={11} strokeWidth={3} color="white" />
  </span>
)

// The repeat line of a card (r2/24). A template's names its rule and next 3
// dates, and a tap opens its menu (r2/25): Edit Rule…, Create Next Copy,
// Pause or Resume, Stop (asks first; onStop closes the card). A copy's names
// its template's rule and opens the template; none when that one is gone.
export function RepeatLine({ todo, onEdit, onStop }: { todo: Todo; onEdit(): void; onStop(): void }) {
  const qc = useQueryClient()
  const [confirm, setConfirm] = useState(false)
  // The server answers first: the rule decides where the template goes.
  const { mutate } = useMutation({
    mutationFn: (type: RepeatActionType) => repeatAction(todo.id, type),
    onError: () => showToast("Couldn't save. Try again."),
    onSettled: () => refetchWhenIdle(qc),
  })
  const template = useQuery({ ...todoQuery(todo.repeat_of ?? 0), enabled: !todo.repeat && todo.repeat_of != null })
  const r = todo.repeat
  if (!r) {
    const t = template.data?.todo
    if (!t?.repeat || t.trashed) return null
    return (
      <Link to={`/t/${t.id}`} className="flex min-h-11 items-center gap-1.5 text-[#8e8e93]">
        <RotateCw size={15} aria-hidden="true" />
        Repeats {repeatText(t.repeat)}
      </Link>
    )
  }
  return (
    <>
      <HeaderMenu
        up // the line sits at the foot of the card, near the bottom bar
        className="flex min-h-11 items-start gap-1.5 py-2.5 text-left leading-[21px] active:opacity-70"
        items={[
          { label: 'Edit Rule…', icon: <RotateCw size={20} />, onClick: onEdit },
          { label: 'Create Next Copy', icon: <CirclePlus size={20} />, onClick: () => mutate('next_copy') },
          r.paused
            ? { label: 'Resume', icon: <CirclePlay size={20} />, onClick: () => mutate('resume') }
            : { label: 'Pause', icon: <CirclePause size={20} />, onClick: () => mutate('pause') },
          { label: 'Stop', icon: <X size={20} />, onClick: () => setConfirm(true) },
        ]}
      >
        <span className="mt-0.5">
          <RepeatIcon />
        </span>
        <span>
          Repeat {repeatText(r)} <span className="text-[#8e8e93]">– {r.next_dates.map(dayMonth).join(', ')}, …</span>
          {r.paused && <span className="text-[#8e8e93]"> · Paused</span>}
        </span>
      </HeaderMenu>
      <ConfirmSheet
        title="Stop Repeating"
        message="No more copies will be made. The copies made so far stay."
        confirm="Stop"
        open={confirm}
        onClose={() => setConfirm(false)}
        onConfirm={() => {
          setConfirm(false)
          mutate('stop')
          onStop()
        }}
      />
    </>
  )
}
