import { keepPreviousData, QueryCache, QueryClient, queryOptions } from '@tanstack/react-query'
import { ApiError, getArea, getHabit, getHabits, getList, getMatrix, getProject, getSidebar, getTodo, search, type ListKey } from './api'
import { showToast } from './components/Toast'

let lastRefreshToast = -Infinity

// events.ts refetches when the app comes back to the foreground, together
// with the stream's reconnect, so TanStack's own focus refetch is off.
export const queryClient = new QueryClient({
  // A failed background refetch keeps the cached screen. Only a screen with
  // nothing to show says it could not load; a 404 is not the connection: its
  // screen says so. A cached screen speaks when the login is the cause (no
  // network, 401, 403, or Access's login page), at most once a minute.
  queryCache: new QueryCache({
    onError: (err, query) => {
      if (query.state.data === undefined) {
        if (!(err instanceof ApiError && err.status === 404)) showToast("Couldn't load. Check the connection.")
      } else if (err instanceof ApiError && (err.status === 0 || err.status === 401 || err.status === 403 || err.message === 'the answer is not JSON')) {
        if (Date.now() - lastRefreshToast < 60_000) return
        lastRefreshToast = Date.now()
        showToast("Couldn't refresh. Open the app again to log in.")
      }
    },
  }),
  defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
})

export const sidebarQuery = () => queryOptions({ queryKey: ['sidebar'], queryFn: getSidebar })
export const matrixQuery = () => queryOptions({ queryKey: ['matrix'], queryFn: getMatrix })
export const listQuery = (name: ListKey) => queryOptions({ queryKey: ['list', name], queryFn: () => getList(name) })
// The Logbook comes in pages of 100. The key holds how many pages are shown,
// so a refetch reloads them all, and the old pages stay up while more load.
// The count is a string so the key has the type of listQuery's.
export const logbookQuery = (pages: number) =>
  queryOptions({
    queryKey: ['list', 'logbook', String(pages)],
    queryFn: async () => (await Promise.all(Array.from({ length: pages }, (_, i) => getList('logbook', i * 100)))).flat(),
    placeholderData: keepPreviousData,
  })
export const areaQuery = (id: number) => queryOptions({ queryKey: ['area', id], queryFn: () => getArea(id) })
export const projectQuery = (id: number) => queryOptions({ queryKey: ['project', id], queryFn: () => getProject(id) })
export const todoQuery = (id: number) => queryOptions({ queryKey: ['todo', id], queryFn: () => getTodo(id) })
export const searchQuery = (q: string) => queryOptions({ queryKey: ['search', q], queryFn: () => search(q) })
export const habitsQuery = () => queryOptions({ queryKey: ['habits'], queryFn: getHabits })
export const habitQuery = (id: number) => queryOptions({ queryKey: ['habit', id], queryFn: () => getHabit(id) })
