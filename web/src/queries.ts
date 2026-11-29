import { QueryCache, QueryClient, queryOptions } from '@tanstack/react-query'
import { getArea, getList, getProject, getSidebar, getTodo, search, type ListName } from './api'
import { showToast } from './components/Toast'

// Queries refetch when the app comes back to the foreground (TanStack's default).
export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: () => showToast("Couldn't load. Check the connection.") }),
  defaultOptions: { queries: { retry: 1 } },
})

export const sidebarQuery = () => queryOptions({ queryKey: ['sidebar'], queryFn: getSidebar })
export const listQuery = (name: ListName) => queryOptions({ queryKey: ['list', name], queryFn: () => getList(name) })
export const areaQuery = (id: number) => queryOptions({ queryKey: ['area', id], queryFn: () => getArea(id) })
export const projectQuery = (id: number) => queryOptions({ queryKey: ['project', id], queryFn: () => getProject(id) })
export const todoQuery = (id: number) => queryOptions({ queryKey: ['todo', id], queryFn: () => getTodo(id) })
export const searchQuery = (q: string) => queryOptions({ queryKey: ['search', q], queryFn: () => search(q) })
