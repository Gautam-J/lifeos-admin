import { QueryCache, QueryClient, queryOptions } from '@tanstack/react-query'
import { getArea, getList, getProject, getSidebar, getTodo, search, type ListName } from './api'
import { showToast } from './components/Toast'

// events.ts refetches when the app comes back to the foreground, together
// with the stream's reconnect, so TanStack's own focus refetch is off.
export const queryClient = new QueryClient({
  // A failed background refetch keeps the cached screen; only a screen with nothing to show says so.
  queryCache: new QueryCache({
    onError: (_err, query) => query.state.data === undefined && showToast("Couldn't load. Check the connection."),
  }),
  defaultOptions: { queries: { retry: 1, refetchOnWindowFocus: false } },
})

export const sidebarQuery = () => queryOptions({ queryKey: ['sidebar'], queryFn: getSidebar })
export const listQuery = (name: ListName) => queryOptions({ queryKey: ['list', name], queryFn: () => getList(name) })
export const areaQuery = (id: number) => queryOptions({ queryKey: ['area', id], queryFn: () => getArea(id) })
export const projectQuery = (id: number) => queryOptions({ queryKey: ['project', id], queryFn: () => getProject(id) })
export const todoQuery = (id: number) => queryOptions({ queryKey: ['todo', id], queryFn: () => getTodo(id) })
export const searchQuery = (q: string) => queryOptions({ queryKey: ['search', q], queryFn: () => search(q) })
