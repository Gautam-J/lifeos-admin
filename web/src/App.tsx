import { useQueryClient } from '@tanstack/react-query'
import { useSyncExternalStore, type ComponentType } from 'react'
import { Navigate, Outlet, Route, Routes, useLocation, useParams } from 'react-router'
import type { ListName } from './api'
import { LIST_TITLES } from './components/ListIcon'
import { Screen } from './components/Screen'
import { Toast } from './components/Toast'
import { UndoBar } from './components/UndoBar'
import { useLiveRefresh } from './events'
import AreaScreen from './screens/AreaScreen'
import Home from './screens/Home'
import ListScreen from './screens/ListScreen'
import ProjectScreen from './screens/ProjectScreen'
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

// A new screen for each id, so the rows kept on one area or project never show on the next.
function ById({ screen: S }: { screen: ComponentType<{ id: number }> }) {
  const id = Number(useParams().id)
  return <S key={id} id={id} />
}

export default function App() {
  useLiveRefresh(useQueryClient())
  return (
    <>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={null} />
          {LISTS.map((name) => (
            <Route key={name} path={name} element={name === 'upcoming' ? <Upcoming /> : <ListScreen key={name} name={name} />} />
          ))}
          <Route path="area/:id" element={<ById screen={AreaScreen} />} />
          <Route path="project/:id" element={<ById screen={ProjectScreen} />} />
          {/* shortcut: empty screens until Task 13 builds Quick Find and the to-do link */}
          <Route path="search" element={<Screen title="Quick Find" />} />
          <Route path="t/:id" element={<Screen title="To-Do" />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
      <Toast />
      <UndoBar />
    </>
  )
}
