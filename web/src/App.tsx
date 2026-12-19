import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useEffect, useSyncExternalStore, type ComponentType } from 'react'
import { Navigate, Outlet, Route, Routes, useLocation, useParams } from 'react-router'
import type { ListName } from './api'
import { syncBadge } from './badge'
import { LIST_TITLES } from './components/ListIcon'
import { Toast } from './components/Toast'
import { UndoBar } from './components/UndoBar'
import { useLiveRefresh } from './events'
import { KeyboardProxy } from './keyboard'
import { sidebarQuery } from './queries'
import AreaScreen from './screens/AreaScreen'
import HabitScreen from './screens/HabitScreen'
import Habits from './screens/Habits'
import Home from './screens/Home'
import ListScreen from './screens/ListScreen'
import Repeating from './screens/Repeating'
import Matrix from './screens/Matrix'
import QuadrantList from './screens/QuadrantList'
import Sort from './screens/Sort'
import { isQuadrant } from './quadrants'
import ProjectScreen from './screens/ProjectScreen'
import Search from './screens/Search'
import TodoLink from './screens/TodoLink'
import Upcoming from './screens/Upcoming'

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
        className={`${home ? '' : 'hidden'} min-[900px]:fixed min-[900px]:inset-y-0 min-[900px]:block min-[900px]:w-[320px] min-[900px]:overflow-y-auto min-[900px]:border-r min-[900px]:border-bg1`}
      >
        <Home />
      </aside>
      <main className="min-[900px]:ml-[320px]">
        <Outlet />
      </main>
    </>
  )
}

// A new screen for each id, so the rows kept on one area or project never show on the next.
function ById({ screen: S }: { screen: ComponentType<{ id: number }> }) {
  const id = Number(useParams().id)
  return <S key={id} id={id} />
}

function ByQuadrant() {
  const q = useParams().q
  return isQuadrant(q) ? <QuadrantList key={q} q={q} /> : <Navigate to="/matrix" replace />
}

export default function App() {
  useLiveRefresh(useQueryClient())
  const { data: sidebar, dataUpdatedAt } = useQuery(sidebarQuery())
  // On every sidebar load, so the icon follows the count while the app runs.
  useEffect(() => {
    if (sidebar) syncBadge(sidebar.today)
  }, [sidebar, dataUpdatedAt])
  return (
    <>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={null} />
          {LISTS.map((name) => (
            <Route key={name} path={name} element={name === 'upcoming' ? <Upcoming /> : name === 'repeating' ? <Repeating /> : <ListScreen key={name} name={name} />} />
          ))}
          <Route path="area/:id" element={<ById screen={AreaScreen} />} />
          <Route path="project/:id" element={<ById screen={ProjectScreen} />} />
          <Route path="matrix" element={<Matrix />} />
          <Route path="matrix/sort" element={<Sort />} />
          <Route path="matrix/:q" element={<ByQuadrant />} />
          <Route path="habits" element={<Habits />} />
          <Route path="habits/:id" element={<ById screen={HabitScreen} />} />
          <Route path="search" element={<Search />} />
          <Route path="t/:id" element={<ById screen={TodoLink} />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
      <KeyboardProxy />
      <Toast />
      <UndoBar />
    </>
  )
}
