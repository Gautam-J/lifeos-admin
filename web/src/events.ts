import type { QueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'

// liveRefresh refetches the open screens when the database changes (the
// server's SSE stream, "change" events) and when the app comes back to the
// foreground, since iOS stops background connections. It is the only
// refetch on return: queryClient has refetchOnWindowFocus off. It returns
// the function that stops it.
export function liveRefresh(queryClient: QueryClient): () => void {
  let source: EventSource | undefined
  let refetch: ReturnType<typeof setTimeout> | undefined
  let retry: ReturnType<typeof setTimeout> | undefined
  let backoff = 1000
  let everything = false
  let held = false

  // While an action is pending, a refetch would show its row as the server
  // has it (unticked) until the action settles: the refetch waits for the
  // last one. Search results are refetched only with everything, not under
  // the user's typing.
  const run = () => {
    held = queryClient.isMutating() > 0
    if (held) return
    queryClient.invalidateQueries(everything ? undefined : { predicate: (q) => q.queryKey[0] !== 'search' })
    everything = false
  }
  const stopHolding = queryClient.getMutationCache().subscribe(() => held && run())

  // Each trigger waits 300 ms, so a burst (a bulk update, a reconnect with a
  // RESYNC) is one refetch.
  const schedule = (all: boolean) => {
    everything ||= all
    clearTimeout(refetch)
    refetch = setTimeout(run, 300)
  }

  // Keeps exactly one source.
  const connect = () => {
    clearTimeout(retry)
    let quiet = !source // the first open of the first source is the initial load
    source?.close()
    const s = (source = new EventSource('/api/events'))
    s.addEventListener('change', () => schedule(false))
    s.addEventListener('open', () => {
      backoff = 1000
      if (!quiet) schedule(true) // changes made while the stream was down were never sent
      quiet = false
    })
    s.addEventListener('error', () => {
      // After a network drop the browser retries by itself; after an HTTP
      // error (a 502 during a restart, an Access redirect) it gives up.
      if (s !== source || s.readyState !== EventSource.CLOSED) return
      retry = setTimeout(connect, backoff)
      backoff = Math.min(backoff * 2, 30_000)
    })
  }

  const onVisible = () => {
    if (document.visibilityState !== 'visible' || !source) return
    if (source.readyState === EventSource.CLOSED) connect() // its open refetches
    else if (source.readyState === EventSource.OPEN) schedule(true)
    // CONNECTING: its open refetches
  }

  connect()
  document.addEventListener('visibilitychange', onVisible)
  return () => {
    clearTimeout(refetch)
    clearTimeout(retry)
    stopHolding()
    source?.close()
    source = undefined
    document.removeEventListener('visibilitychange', onVisible)
  }
}

export const useLiveRefresh = (queryClient: QueryClient) => useEffect(() => liveRefresh(queryClient), [queryClient])
