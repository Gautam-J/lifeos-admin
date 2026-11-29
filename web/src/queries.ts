import { keepPreviousData, QueryCache, QueryClient, queryOptions } from '@tanstack/react-query'
import { ApiError, getArea, getList, getProject, getSidebar, getTodo, search, type ListName } from './api'
import { showToast } from './components/Toast'

// events.ts refetches when the app comes back to the foreground, together
// with the stream's reconnect, so TanStack's own focus refetch is off.
export const queryClient = new QueryClient({
  // A failed background refetch keeps the cached screen; only a screen with
  // nothing to show says so. A 404 is not the connection: its screen says so.
  queryCache: new QueryCache({
    onError: (err, query) =>
      query.state.data === undefined && !(err instanceof ApiError && err.status === 404) && showToast("Couldn't load. Check the connection."),
  }),
  defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
})

export const sidebarQuery = () => queryOptions({ queryKey: ['sidebar'], queryFn: getSidebar })
export const listQuery = (name: ListName) => queryOptions({ queryKey: ['list', name], queryFn: () => getList(name) })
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
