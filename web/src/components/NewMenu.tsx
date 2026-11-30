import { ChartPie, Plus } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { flushSync } from 'react-dom'
import { useNavigate } from 'react-router'
import { primeKeyboard } from '../keyboard'
import { NewPlaceSheet } from './NewPlaceSheet'
import { PlaceIcon } from './PlaceIcon'
import { Sheet } from './Sheet'

function Row({ icon, title, line, onClick }: { icon: ReactNode; title: string; line: string; onClick(): void }) {
  return (
    <button type="button" onClick={onClick} className="flex w-full gap-3 rounded-xl px-3 py-2.5 text-left active:bg-white/10">
      <span className="grid h-6 w-7 shrink-0 place-items-center">{icon}</span>
      <span>
        <span className="block">{title}</span>
        <span className="block text-[15px] leading-5 text-grey2">{line}</span>
      </span>
    </button>
  )
}

// Home's + (r2/13): New To-Do, New Project, New Area.
export function NewMenu({ open, onClose }: { open: boolean; onClose(): void }) {
  const navigate = useNavigate()
  const [place, setPlace] = useState<'area' | 'project' | null>(null)
  // The menu lets go of the focus first (its dialog would take it back), so
  // the hidden field can hold the keyboard until the next field mounts.
  const pick = (then: () => void) => {
    flushSync(onClose)
    primeKeyboard()
    then()
  }
  return (
    <>
      <Sheet title="New" open={open} onClose={onClose}>
        <div className="px-2 pb-4">
          <Row
            icon={<Plus size={24} strokeWidth={1.75} />}
            title="New To-Do"
            line="Quickly add a to-do to your inbox."
            onClick={() => pick(() => navigate('/inbox', { state: { add: true } }))}
          />
          <Row
            icon={<ChartPie size={24} color="var(--color-blue)" strokeWidth={2} />}
            title="New Project"
            line="Define a goal, then work towards it one to-do at a time."
            onClick={() => pick(() => setPlace('project'))}
          />
          <Row
            icon={<PlaceIcon kind="area" size={24} />}
            title="New Area"
            line="Group projects and to-dos based on different responsibilities, such as Family or Work."
            onClick={() => pick(() => setPlace('area'))}
          />
        </div>
      </Sheet>
      {place && <NewPlaceSheet kind={place} onClose={() => setPlace(null)} />}
    </>
  )
}
