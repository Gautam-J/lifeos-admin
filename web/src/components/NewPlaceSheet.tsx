import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { X } from 'lucide-react'
import { useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { actArea, actProject, ApiError, createArea, createProject } from '../api'
import { useFocusOnMount } from '../keyboard'
import { sidebarQuery } from '../queries'
import { refetchWhenIdle } from '../useAct'
import { IconSheet } from './IconSheet'
import { PlaceIcon } from './PlaceIcon'
import { Sheet, SheetRow } from './Sheet'
import { showToast } from './Toast'

// No Area and the areas, a check on the chosen one (New Project, a project's Move…).
export function AreaPicker({ value, onPick }: { value: number | null; onPick(id: number | null): void }) {
  const { data } = useQuery(sidebarQuery())
  return (
    <>
      <SheetRow icon={<X size={24} strokeWidth={1.75} />} label="No Area" checked={value === null} onClick={() => onPick(null)} />
      {data?.areas.map((a) => (
        <SheetRow
          key={a.id}
          icon={<PlaceIcon kind="area" icon={a.icon} color={a.icon_color} size={24} />}
          label={a.name}
          checked={value === a.id}
          onClick={() => onPick(a.id)}
        />
      ))}
    </>
  )
}

// An icon, a name and, for a project, its area; Create opens the new page.
export function NewPlaceSheet({ kind, onClose }: { kind: 'area' | 'project'; onClose(): void }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [area, setArea] = useState<number | null>(null)
  const [icon, setIcon] = useState<{ icon: string | null; color: string | null }>({ icon: null, color: null })
  const [picking, setPicking] = useState(false)
  const ref = useRef<HTMLInputElement>(null)
  useFocusOnMount(ref)
  const { mutate, isPending } = useMutation({
    mutationFn: (): Promise<{ id: number }> => (kind === 'area' ? createArea(name) : createProject(name, area)),
    onSuccess: (p) => {
      // The create takes no icon; a picked one follows as the icon action, outside
      // the mutation so a failure here can't lead to a second Create.
      if (icon.icon) {
        const a = { type: 'icon' as const, ...icon }
        ;(kind === 'area' ? actArea(p.id, a) : actProject(p.id, a))
          .catch(() => showToast("Couldn't save the icon. Try again."))
          .finally(() => refetchWhenIdle(qc))
      }
      onClose()
      navigate(`/${kind}/${p.id}`)
    },
    onError: (e) => showToast(e instanceof ApiError && e.status === 400 ? e.message : "Couldn't save. Try again."),
    onSettled: () => refetchWhenIdle(qc),
  })
  const title = kind === 'area' ? 'New Area' : 'New Project'
  return (
    <Sheet
      title={title}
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
          if (name.trim() && !isPending) mutate()
        }}
        className="flex min-h-0 flex-col px-5 pb-5"
      >
        <div className="flex shrink-0 gap-2">
          <button
            type="button"
            aria-label="Icon"
            onClick={() => setPicking(true)}
            className="grid size-11 shrink-0 place-items-center rounded-lg bg-bg3 active:bg-bg5"
          >
            <PlaceIcon kind={kind} icon={icon.icon} color={icon.color} size={24} />
          </button>
          <input
            ref={ref}
            aria-label="Name"
            placeholder={kind === 'area' ? 'Area name' : 'Project name'}
            value={name}
            onChange={(e) => setName(e.target.value)}
            enterKeyHint="done"
            className="h-11 min-w-0 flex-1 rounded-lg bg-bg3 px-3 text-[17px] text-fg0 outline-none placeholder:text-grey1 focus-visible:ring-2 focus-visible:ring-blue"
          />
        </div>
        {kind === 'project' && (
          <div className="mt-3 min-h-0 overflow-y-auto border-t border-bg3 pt-2">
            <AreaPicker value={area} onPick={setArea} />
          </div>
        )}
        <button
          type="submit"
          disabled={!name.trim() || isPending}
          className="mt-4 h-11 shrink-0 rounded-full bg-blue font-semibold text-bg0 active:brightness-90 disabled:opacity-40"
        >
          Create
        </button>
      </form>
      {picking && (
        <IconSheet
          kind={kind}
          icon={icon.icon}
          color={icon.color}
          onPick={(i, color) => setIcon({ icon: i, color })}
          onClose={() => setPicking(false)}
        />
      )}
    </Sheet>
  )
}
