import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Box, X } from 'lucide-react'
import { useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { ApiError, createArea, createProject } from '../api'
import { useFocusOnMount } from '../keyboard'
import { sidebarQuery } from '../queries'
import { refetchWhenIdle } from '../useAct'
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
          icon={<Box size={24} color="#90c6ac" strokeWidth={1.75} />}
          label={a.name}
          checked={value === a.id}
          onClick={() => onPick(a.id)}
        />
      ))}
    </>
  )
}

// A name (an emoji is typed into it, decision 14) and, for a project, its
// area; Create opens the new page.
export function NewPlaceSheet({ kind, onClose }: { kind: 'area' | 'project'; onClose(): void }) {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [area, setArea] = useState<number | null>(null)
  const ref = useRef<HTMLInputElement>(null)
  useFocusOnMount(ref)
  const { mutate, isPending } = useMutation({
    mutationFn: (): Promise<{ id: number }> => (kind === 'area' ? createArea(name) : createProject(name, area)),
    onSuccess: (p) => {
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
        <input
          ref={ref}
          aria-label="Name"
          placeholder={kind === 'area' ? 'Area name' : 'Project name'}
          value={name}
          onChange={(e) => setName(e.target.value)}
          enterKeyHint="done"
          className="h-11 shrink-0 rounded-lg bg-[#1f2228] px-3 text-[17px] text-white outline-none placeholder:text-[#6e7178] focus-visible:ring-2 focus-visible:ring-[#4a80ec]"
        />
        {kind === 'project' && (
          <div className="mt-3 min-h-0 overflow-y-auto border-t border-[#565c64] pt-2">
            <AreaPicker value={area} onPick={setArea} />
          </div>
        )}
        <button
          type="submit"
          disabled={!name.trim() || isPending}
          className="mt-4 h-11 shrink-0 rounded-full bg-[#4a80ec] font-semibold active:bg-[#3d6fd6] disabled:opacity-40"
        >
          Create
        </button>
      </form>
    </Sheet>
  )
}
