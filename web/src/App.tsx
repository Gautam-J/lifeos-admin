import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ChevronLeft } from 'lucide-react'
import { useSyncExternalStore, type ReactNode } from 'react'
import { Link, Navigate, Outlet, Route, Routes, useLocation, useParams } from 'react-router'
import type { ListName } from './api'
import { LIST_TITLES, ListIcon } from './components/ListIcon'
import { Toast } from './components/Toast'
import { useLiveRefresh } from './events'
import { areaQuery, listQuery, projectQuery } from './queries'
import Home from './screens/Home'
import type { Todo } from './types'

const LISTS = Object.keys(LIST_TITLES) as ListName[]

// At 900 px and wider, Home is a fixed sidebar and the screen shows on its right.
const wideQuery = window.matchMedia('(min-width: 900px)')
const subscribeWide = (l: () => void) => {
  wideQuery.addEventListener('change', l)
  return () => wideQuery.removeEventListener('change', l)
}

function Layout() {
  const home = useLocation().pathname === '/'
  const wide = useSyncExternalStore(subscribeWide, () => wideQuery.matches)
  if (home && wide) return <Navigate to="/today" replace />
  return (
    <>
      <aside
        className={`${home ? '' : 'hidden'} min-[900px]:fixed min-[900px]:inset-y-0 min-[900px]:block min-[900px]:w-[320px] min-[900px]:overflow-y-auto min-[900px]:border-r min-[900px]:border-[#1f2125]`}
      >
        <Home />
      </aside>
      <main className="min-[900px]:ml-[320px]">
        <Outlet />
      </main>
    </>
  )
}

// shortcut: plain screens until the lists (Task 12) and the card, search and link screens (Task 13) replace them.
function Placeholder({ title, icon, todos }: { title: string; icon?: ReactNode; todos?: Todo[] }) {
  return (
    <div className="mx-auto max-w-2xl pt-[calc(env(safe-area-inset-top)+12px)] pr-[calc(env(safe-area-inset-right)+16px)] pl-[calc(env(safe-area-inset-left)+16px)] pb-[calc(env(safe-area-inset-bottom)+88px)]">
      <Link to="/" aria-label="Back" className="grid size-11 place-items-center rounded-full bg-[#1c1d21] min-[900px]:hidden">
        <ChevronLeft size={26} />
      </Link>
      <h1 className="mt-6 flex items-center gap-2.5 text-[26px] font-bold min-[900px]:mt-10">
        {icon}
        {title}
      </h1>
      <ul className="mt-6">
        {todos?.map((t) => (
          <li key={t.id} className="flex h-11 items-center truncate text-[17px]">
            {t.title}
          </li>
        ))}
      </ul>
    </div>
  )
}

function ListRoute({ name }: { name: ListName }) {
  const { data } = useQuery(listQuery(name))
  return <Placeholder title={LIST_TITLES[name]} icon={<ListIcon name={name} size={28} />} todos={data} />
}

function AreaRoute() {
  const { data } = useQuery(areaQuery(Number(useParams().id)))
  return <Placeholder title={data ? `${data.area.emoji} ${data.area.name}`.trim() : ''} todos={data?.todos} />
}

function ProjectRoute() {
  const { data } = useQuery(projectQuery(Number(useParams().id)))
  return <Placeholder title={data?.project.name ?? ''} todos={data?.todos} />
}

export default function App() {
  useLiveRefresh(useQueryClient())
  return (
    <>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={null} />
          {LISTS.map((name) => (
            <Route key={name} path={name} element={<ListRoute name={name} />} />
          ))}
          <Route path="area/:id" element={<AreaRoute />} />
          <Route path="project/:id" element={<ProjectRoute />} />
          <Route path="search" element={<Placeholder title="Quick Find" />} />
          <Route path="t/:id" element={<Placeholder title="To-Do" />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
      <Toast />
    </>
  )
}
