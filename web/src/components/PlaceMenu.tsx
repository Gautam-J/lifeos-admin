import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useRef, useState, type ReactNode } from 'react'
import { useNavigate } from 'react-router'
import { actArea, actProject, ApiError, type PlaceAction } from '../api'
import { primeKeyboard, useFocusOnMount } from '../keyboard'
import { completeMessage } from '../place'
import { areaQuery, projectQuery } from '../queries'
import { refetchWhenIdle } from '../useAct'
import { ConfirmSheet } from './ConfirmSheet'
import type { MenuItem } from './HeaderMenu'
import { IconSheet } from './IconSheet'
import { AreaPicker } from './NewPlaceSheet'
import { Sheet } from './Sheet'
import { showToast } from './Toast'

// The page title as a field: Enter or a tap elsewhere saves, Esc or a blank name keeps the old one.
function TitleField({ value, onSave, onDone }: { value: string; onSave(name: string): void; onDone(): void }) {
  const ref = useRef<HTMLInputElement>(null)
  useFocusOnMount(ref)
  const [text, setText] = useState(value)
  const done = useRef(false)
  const finish = (save: boolean) => {
    if (done.current) return
    done.current = true
    const name = text.trim()
    if (save && name && name !== value) onSave(name)
    onDone()
  }
  return (
    <input
      ref={ref}
      aria-label="Name"
      value={text}
      onChange={(e) => setText(e.target.value)}
      onBlur={() => finish(true)}
      onKeyDown={(e) => {
        if (e.key === 'Enter') finish(true)
        else if (e.key === 'Escape') finish(false)
      }}
      enterKeyHint="done"
      className="min-w-0 flex-1 border-b-2 border-blue bg-transparent font-bold text-fg0 outline-none"
    />
  )
}

type Icon = { icon?: string | null; color?: string | null }
type Place = ({ kind: 'area'; name?: string } | { kind: 'project'; name?: string; areaId?: number | null; open: number; repeating: number }) & Icon

// The header "…" items of an area or a project page (decisions 12-13), the
// title (a field while renaming) and the sheets they open.
export function usePlaceMenu(id: number, place: Place): { title: ReactNode; items: MenuItem[]; sheets: ReactNode } {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [renaming, setRenaming] = useState(false)
  const [sheet, setSheet] = useState<'icon' | 'move' | 'complete' | 'trash' | null>(null)
  const { mutate } = useMutation({
    mutationFn: (a: PlaceAction): Promise<unknown> => (place.kind === 'area' ? actArea(id, a) : actProject(id, a)),
    // A rename shows at once; the rest wait for the server.
    onMutate: async (a: PlaceAction) => {
      if (a.type !== 'rename') return undefined
      const key = place.kind === 'area' ? areaQuery(id).queryKey : projectQuery(id).queryKey
      await qc.cancelQueries({ queryKey: key })
      const before = qc.getQueryData(key)
      if (place.kind === 'area') qc.setQueryData(areaQuery(id).queryKey, (d) => d && { ...d, area: { ...d.area, name: a.value } })
      else qc.setQueryData(projectQuery(id).queryKey, (d) => d && { ...d, project: { ...d.project, name: a.value } })
      return () => qc.setQueryData(key, before)
    },
    onError: (e, _a, rollback) => {
      rollback?.()
      showToast(e instanceof ApiError && e.status === 409 ? e.message : "Couldn't save. Try again.")
    },
    onSuccess: (_r, a) => {
      if (a.type === 'complete' || a.type === 'trash') navigate('/')
    },
    onSettled: () => refetchWhenIdle(qc),
  })
  const act = (a: PlaceAction) => {
    setSheet(null)
    mutate(a)
  }

  const name = place.name ?? ''
  const title = renaming ? (
    <TitleField value={name} onSave={(value) => mutate({ type: 'rename', value })} onDone={() => setRenaming(false)} />
  ) : (
    name
  )
  // Rename: iOS shows the keyboard only for a focus inside the tap.
  const rename = {
    label: 'Rename',
    onClick: () => {
      primeKeyboard()
      setRenaming(true)
    },
  }
  const icon = { label: 'Icon…', onClick: () => setSheet('icon') }
  const items: MenuItem[] =
    place.kind === 'area'
      ? [rename, icon, { label: 'Delete Area', onClick: () => setSheet('trash') }]
      : [
          rename,
          icon,
          { label: 'Move…', onClick: () => setSheet('move') },
          { label: 'Complete Project', onClick: () => setSheet('complete') },
          { label: 'Delete Project', onClick: () => setSheet('trash') },
        ]
  const Kind = place.kind === 'area' ? 'Area' : 'Project'
  const sheets = (
    <>
      {sheet === 'icon' && (
        <IconSheet
          kind={place.kind}
          icon={place.icon ?? null}
          color={place.color ?? null}
          onPick={(icon, color) => mutate({ type: 'icon', icon, color })}
          onClose={() => setSheet(null)}
        />
      )}
      <ConfirmSheet
        title={`Delete ${Kind}`}
        message={`Delete the ${place.kind}?`}
        confirm="Delete"
        open={sheet === 'trash'}
        onClose={() => setSheet(null)}
        onConfirm={() => act({ type: 'trash' })}
      />
      {place.kind === 'project' && (
        <>
          <ConfirmSheet
            title="Complete Project"
            message={completeMessage(place.open, place.repeating)}
            confirm="Complete"
            open={sheet === 'complete'}
            onClose={() => setSheet(null)}
            onConfirm={() => act({ type: 'complete' })}
          />
          <Sheet title="Move" open={sheet === 'move'} onClose={() => setSheet(null)}>
            <div className="overflow-y-auto px-5 pb-5">
              <AreaPicker value={place.areaId ?? null} onPick={(areaId) => act({ type: 'move', area_id: areaId })} />
            </div>
          </Sheet>
        </>
      )}
    </>
  )
  return { title, items, sheets }
}
