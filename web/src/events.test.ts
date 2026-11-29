import { MutationObserver, QueryClient } from '@tanstack/react-query'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { liveRefresh } from './events'

class FakeSource extends EventTarget {
  static CONNECTING = 0
  static OPEN = 1
  static CLOSED = 2
  static all: FakeSource[] = []
  readyState = FakeSource.CONNECTING
  url: string
  constructor(url: string) {
    super()
    this.url = url
    FakeSource.all.push(this)
  }
  close() {
    this.readyState = FakeSource.CLOSED
  }
  open() {
    this.readyState = FakeSource.OPEN
    this.dispatchEvent(new Event('open'))
  }
  // An HTTP error (502, a redirect): the browser gives up on this source.
  fail() {
    this.readyState = FakeSource.CLOSED
    this.dispatchEvent(new Event('error'))
  }
  // A network drop: the browser retries this source by itself.
  drop() {
    this.readyState = FakeSource.CONNECTING
    this.dispatchEvent(new Event('error'))
  }
}
const last = () => FakeSource.all[FakeSource.all.length - 1]

describe('liveRefresh', () => {
  let qc: QueryClient
  let invalidate: ReturnType<typeof vi.spyOn>
  const doc = Object.assign(new EventTarget(), { visibilityState: 'visible' })
  const keysInvalidated = (call: number) =>
    [['list', 'today'], ['sidebar'], ['search', 'x']].filter((queryKey) => {
      const f = invalidate.mock.calls[call][0] as { predicate?: (q: { queryKey: unknown[] }) => boolean } | undefined
      return !f?.predicate || f.predicate({ queryKey })
    })
  const visible = () => doc.dispatchEvent(new Event('visibilitychange'))

  beforeEach(() => {
    vi.useFakeTimers()
    vi.stubGlobal('EventSource', FakeSource)
    vi.stubGlobal('document', doc)
    FakeSource.all = []
    qc = new QueryClient()
    invalidate = vi.spyOn(qc, 'invalidateQueries').mockResolvedValue()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('debounces changes by 300 ms and leaves search alone', () => {
    const stop = liveRefresh(qc)
    expect(last().url).toBe('/api/events')
    last().open()
    for (let i = 0; i < 3; i++) last().dispatchEvent(new Event('change'))
    vi.advanceTimersByTime(299)
    expect(invalidate).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1)
    expect(invalidate).toHaveBeenCalledTimes(1)
    expect(keysInvalidated(0)).toEqual([['list', 'today'], ['sidebar']])
    stop()
    expect(last().readyState).toBe(FakeSource.CLOSED)
  })

  it('refetches everything once per reconnect, a RESYNC included', () => {
    liveRefresh(qc)
    last().open()
    vi.advanceTimersByTime(1000)
    expect(invalidate).not.toHaveBeenCalled() // the first open is the initial load
    last().drop()
    last().open()
    last().dispatchEvent(new MessageEvent('change', { data: '{"table":"*","id":0,"op":"RESYNC"}' }))
    vi.advanceTimersByTime(300)
    expect(invalidate).toHaveBeenCalledTimes(1)
    expect(keysInvalidated(0)).toHaveLength(3)
    expect(FakeSource.all).toHaveLength(1) // the browser retried this one itself
  })

  it('makes a new source after an HTTP error, with a doubling delay reset by an open', () => {
    liveRefresh(qc)
    last().fail()
    vi.advanceTimersByTime(999)
    expect(FakeSource.all).toHaveLength(1)
    vi.advanceTimersByTime(1)
    expect(FakeSource.all).toHaveLength(2)
    last().fail()
    vi.advanceTimersByTime(1999)
    expect(FakeSource.all).toHaveLength(2)
    vi.advanceTimersByTime(1)
    expect(FakeSource.all).toHaveLength(3)
    last().open()
    vi.advanceTimersByTime(300)
    expect(invalidate).toHaveBeenCalledTimes(1) // changes made while it was down
    last().fail()
    vi.advanceTimersByTime(1000)
    expect(FakeSource.all).toHaveLength(4)
    expect(FakeSource.all.filter((s) => s.readyState !== FakeSource.CLOSED)).toHaveLength(1)
  })

  it('on return to the foreground: reopens a closed source at once, else refetches once', () => {
    const stop = liveRefresh(qc)
    last().open()
    visible()
    vi.advanceTimersByTime(300)
    expect(invalidate).toHaveBeenCalledTimes(1)
    expect(keysInvalidated(0)).toHaveLength(3)

    last().drop() // reconnecting: its open will refetch
    visible()
    vi.advanceTimersByTime(300)
    expect(invalidate).toHaveBeenCalledTimes(1)
    last().open()
    vi.advanceTimersByTime(300)
    expect(invalidate).toHaveBeenCalledTimes(2)

    last().fail()
    visible()
    expect(FakeSource.all).toHaveLength(2)
    vi.advanceTimersByTime(60_000)
    expect(FakeSource.all).toHaveLength(2) // the pending retry was replaced, not added
    stop()
    visible()
    expect(FakeSource.all).toHaveLength(2)
  })

  it('holds a change while an action is pending, and refetches once the last one settles', async () => {
    const stop = liveRefresh(qc)
    last().open()
    const finish: (() => void)[] = []
    const mutate = () => new MutationObserver(qc, { mutationFn: () => new Promise<void>((r) => finish.push(r)) }).mutate()
    const both = [mutate(), mutate()]
    await vi.advanceTimersByTimeAsync(0)
    last().dispatchEvent(new Event('change'))
    vi.advanceTimersByTime(300)
    expect(invalidate).not.toHaveBeenCalled() // a refetch now would undo the pending ticks on screen
    finish[0]()
    await vi.advanceTimersByTimeAsync(0)
    expect(invalidate).not.toHaveBeenCalled()
    finish[1]()
    await Promise.all(both)
    expect(invalidate).toHaveBeenCalledTimes(1)
    expect(keysInvalidated(0)).toEqual([['list', 'today'], ['sidebar']])
    stop()
  })

  it('stop cancels a pending retry and a pending refetch', () => {
    const stop = liveRefresh(qc)
    last().open()
    last().dispatchEvent(new Event('change'))
    last().fail()
    stop()
    vi.advanceTimersByTime(60_000)
    expect(FakeSource.all).toHaveLength(1)
    expect(invalidate).not.toHaveBeenCalled()
  })
})
