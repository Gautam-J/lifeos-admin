import type { QueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'

// liveRefresh refetches the open screens when the database changes (the
// server's SSE stream, "change" events, RESYNC included) and when the app
// comes back to the foreground, since iOS stops background connections.
// EventSource reconnects by itself. It returns the function that stops it.
export function liveRefresh(queryClient: QueryClient): () => void {
  let timer: ReturnType<typeof setTimeout> | undefined
  // A burst of changes is one refetch. Search results are not refetched under the user's typing.
  const onChange = () => {
    clearTimeout(timer)
    timer = setTimeout(() => queryClient.invalidateQueries({ predicate: (q) => q.queryKey[0] !== 'search' }), 300)
  }
  // Changes made while the stream was down were never sent.
  let opened = false
  const onOpen = () => {
    if (opened) queryClient.invalidateQueries()
    opened = true
  }
  const onVisible = () => {
    if (document.visibilityState === 'visible') queryClient.invalidateQueries()
  }
  const source = new EventSource('/api/events')
  source.addEventListener('change', onChange)
  source.addEventListener('open', onOpen)
  document.addEventListener('visibilitychange', onVisible)
  return () => {
    clearTimeout(timer)
    source.close()
    document.removeEventListener('visibilitychange', onVisible)
  }
}

export const useLiveRefresh = (queryClient: QueryClient) => useEffect(() => liveRefresh(queryClient), [queryClient])
