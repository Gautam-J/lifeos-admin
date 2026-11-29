import { QueryClient } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { liveRefresh } from './events'

class FakeSource extends EventTarget {
  static last: FakeSource
  closed = false
  url: string
  constructor(url: string) {
    super()
    this.url = url
    FakeSource.last = this
  }
  close() {
    this.closed = true
  }
}

describe('liveRefresh', () => {
  let qc: QueryClient
  let invalidate: ReturnType<typeof vi.spyOn>
  const doc = Object.assign(new EventTarget(), { visibilityState: 'visible' })
  const keysInvalidated = (call: number) =>
    [['list', 'today'], ['sidebar'], ['search', 'x']].filter((queryKey) => {
      const f = invalidate.mock.calls[call][0] as { predicate?: (q: { queryKey: unknown[] }) => boolean } | undefined
      return !f?.predicate || f.predicate({ queryKey })
    })

  beforeEach(() => {
    vi.useFakeTimers()
    vi.stubGlobal('EventSource', FakeSource)
    vi.stubGlobal('document', doc)
    qc = new QueryClient()
    invalidate = vi.spyOn(qc, 'invalidateQueries').mockResolvedValue()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('debounces changes by 300 ms and leaves search alone', () => {
    const stop = liveRefresh(qc)
    expect(FakeSource.last.url).toBe('/api/events')
    for (let i = 0; i < 3; i++) FakeSource.last.dispatchEvent(new Event('change'))
    vi.advanceTimersByTime(299)
    expect(invalidate).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1)
    expect(invalidate).toHaveBeenCalledTimes(1)
    expect(keysInvalidated(0)).toEqual([['list', 'today'], ['sidebar']])
    stop()
    expect(FakeSource.last.closed).toBe(true)
  })

  it('refetches everything on return to the foreground and on a reconnect', () => {
    const stop = liveRefresh(qc)
    FakeSource.last.dispatchEvent(new Event('open'))
    expect(invalidate).not.toHaveBeenCalled() // the first open is the initial load
    FakeSource.last.dispatchEvent(new Event('open'))
    doc.dispatchEvent(new Event('visibilitychange'))
    expect(invalidate).toHaveBeenCalledTimes(2)
    expect(keysInvalidated(0)).toHaveLength(3)
    expect(keysInvalidated(1)).toHaveLength(3)
    stop()
    doc.dispatchEvent(new Event('visibilitychange'))
    expect(invalidate).toHaveBeenCalledTimes(2)
  })
})
