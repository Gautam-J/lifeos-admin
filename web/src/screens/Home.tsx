import { useQuery } from '@tanstack/react-query'
import { ChevronDown, Plus, Search } from 'lucide-react'
import { useState } from 'react'
import { Link, NavLink } from 'react-router'
import type { ListName, Project } from '../api'
import { askBadge, canAskBadge } from '../badge'
import { AddButton } from '../components/AddButton'
import { HabitsIcon } from '../components/HabitsIcon'
import { LIST_TITLES, ListIcon } from '../components/ListIcon'
import { MatrixIcon } from './Matrix'
import { NewMenu } from '../components/NewMenu'
import { PlaceIcon } from '../components/PlaceIcon'
import { SortableList } from '../components/Sortable'
import { primeKeyboard } from '../keyboard'
import { habitsQuery, sidebarQuery } from '../queries'
import { useReorder } from '../useReorder'

const GROUPS: ListName[][] = [['inbox'], ['today', 'upcoming', 'anytime', 'someday'], ['logbook', 'trash']]
const GRAY = 'var(--color-grey1)'
// A row: 44 px touch target, icons 28 px from the screen edge, as in Things; the iOS body size, 17 px.
const row = 'flex h-11 items-center rounded-lg px-[10px] text-[17px] active:bg-white/10 aria-[current=page]:bg-white/10'
// What a long press drags (no iOS menu; a ring for the keyboard), and its look while dragged.
const grab = 'drag-row rounded-lg outline-none focus-visible:ring-2 focus-visible:ring-blue'
const lift = 'bg-bg1 shadow-lg shadow-black/60'

function ProjectRow({ p }: { p: Project }) {
  return (
    <NavLink to={`/project/${p.id}`} className={`${row} gap-2.5`}>
      <PlaceIcon kind="project" icon={p.icon} color={p.icon_color} size={23} />
      <span className="truncate">{p.name}</span>
    </NavLink>
  )
}

export default function Home() {
  const { data } = useQuery(sidebarQuery())
  const { data: habits } = useQuery(habitsQuery())
  // The active habits not logged today.
  const habitsLeft = habits?.habits.filter((h) => h.active && h.today === null).length
  const [collapsed, setCollapsed] = useState<ReadonlySet<number>>(new Set())
  const [adding, setAdding] = useState(false)
  const [askable, setAskable] = useState(canAskBadge)
  const reorderAreas = useReorder('areas', sidebarQuery().queryKey)
  const reorderProjects = useReorder('projects', sidebarQuery().queryKey)
  const toggle = (id: number) =>
    setCollapsed((s) => {
      const next = new Set(s)
      if (!next.delete(id)) next.add(id)
      return next
    })

  return (
    <div className="pt-[calc(env(safe-area-inset-top)+16px)] pr-[calc(env(safe-area-inset-right)+16px)] pl-[calc(env(safe-area-inset-left)+16px)] pb-[calc(env(safe-area-inset-bottom)+88px)] select-none">
      <Link
        to="/search"
        onClick={primeKeyboard}
        className="flex h-[39px] items-center justify-center gap-1.5 rounded-full bg-bg1 text-[17px] text-grey1 active:bg-bg3"
      >
        <Search size={19} strokeWidth={2.2} />
        Quick Find
      </Link>

      <nav aria-label="Lists" className="mt-4 space-y-[11px]">
        {GROUPS.map((group) => (
          <ul key={group[0]}>
            {group.map((name) => (
              <li key={name}>
                <NavLink to={`/${name}`} className={`${row} gap-1.5`}>
                  <ListIcon name={name} />
                  <span className="flex-1 font-semibold">{LIST_TITLES[name]}</span>
                  {(name === 'today' || name === 'inbox') && !!data?.[name] && <span className="text-grey1">{data[name]}</span>}
                </NavLink>
              </li>
            ))}
            {group.includes('someday') && (
              <li>
                <NavLink to="/matrix" className={`${row} gap-1.5`}>
                  <MatrixIcon size={24} />
                  <span className="flex-1 font-semibold">Matrix</span>
                  {!!data?.unsorted && <span className="text-grey1">{data.unsorted}</span>}
                </NavLink>
              </li>
            )}
            {group.includes('someday') && (
              <li>
                <NavLink to="/habits" className={`${row} gap-1.5`}>
                  <HabitsIcon size={24} />
                  <span className="flex-1 font-semibold">Habits</span>
                  {!!habitsLeft && <span className="text-grey1">{habitsLeft}</span>}
                </NavLink>
              </li>
            )}
          </ul>
        ))}
      </nav>

      {askable && (
        <button
          type="button"
          onClick={() => {
            setAskable(false)
            void askBadge().catch(() => {})
          }}
          className="mt-4 flex min-h-11 w-full items-center rounded-lg px-[10px] text-left text-[15px] text-blue active:bg-white/10"
        >
          Show the Today count on the app icon
        </button>
      )}

      {/* Areas and projects drag (decision 17): an area with its projects, a project within its area. */}
      {data && data.projects.length > 0 && (
        <ul aria-label="Projects" className="mt-4 border-t border-bg1 pt-4">
          <SortableList items={data.projects} id={(p) => p.id} onReorder={reorderProjects}>
            {(p, drag) => (
              <li ref={drag.ref} style={drag.style} {...drag.handleProps} className={`${grab} ${drag.dragging ? lift : ''}`}>
                <ProjectRow p={p} />
              </li>
            )}
          </SortableList>
        </ul>
      )}

      <SortableList items={data?.areas ?? []} id={(a) => a.id} onReorder={reorderAreas} handle>
        {(a, drag) => {
          const open = !collapsed.has(a.id)
          return (
            <section ref={drag.ref} style={drag.style} aria-label={a.name} className={`mt-4 border-t border-bg1 pt-4 ${drag.dragging ? `rounded-lg ${lift}` : ''}`}>
              <div {...drag.handleProps} className={`flex items-center ${grab}`}>
                <NavLink to={`/area/${a.id}`} className={`${row} min-w-0 flex-1 gap-2`}>
                  <PlaceIcon kind="area" icon={a.icon} color={a.icon_color} size={23} />
                  <span className="truncate font-semibold">{a.name}</span>
                </NavLink>
                {a.projects.length > 0 ? (
                  <button
                    type="button"
                    aria-expanded={open}
                    aria-label={`Projects of ${a.name}`}
                    onClick={() => toggle(a.id)}
                    className="grid size-11 shrink-0 place-items-center rounded-lg active:bg-white/10"
                  >
                    <ChevronDown size={20} color={GRAY} className={`transition-transform ${open ? '' : '-rotate-90'}`} />
                  </button>
                ) : (
                  <ChevronDown size={20} color={GRAY} aria-hidden="true" className="mx-3 shrink-0" />
                )}
              </div>
              {open && a.projects.length > 0 && (
                <ul>
                  <SortableList items={a.projects} id={(p) => p.id} onReorder={reorderProjects}>
                    {(p, d) => (
                      <li ref={d.ref} style={d.style} {...d.handleProps} className={`${grab} ${d.dragging ? lift : ''}`}>
                        <ProjectRow p={p} />
                      </li>
                    )}
                  </SortableList>
                </ul>
              )}
            </section>
          )
        }}
      </SortableList>

      {/* + on Home opens New To-Do, New Project, New Area (decision 11); in the wide sidebar, a row at its foot */}
      <AddButton label="New" onClick={() => setAdding(true)} className="min-[900px]:hidden" />
      <button
        type="button"
        onClick={() => setAdding(true)}
        className={`${row} mt-4 hidden w-full gap-2.5 border-t border-bg1 text-grey1 min-[900px]:flex`}
      >
        <Plus size={23} strokeWidth={1.75} className="shrink-0" />
        New
      </button>
      <NewMenu open={adding} onClose={() => setAdding(false)} />
    </div>
  )
}
