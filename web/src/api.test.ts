import { afterEach, describe, expect, it, vi } from 'vitest'
import { act, ApiError, deleteChecklistItem, getList, repeatAction, setRepeat } from './api'

const answer = (status: number, body: string, type = 'application/json') =>
  vi.fn().mockResolvedValue(new Response(status === 204 ? null : body, { status, headers: { 'Content-Type': type } }))

describe('api', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('sends JSON and unwraps the answer', async () => {
    const fetch = answer(200, '{"todo":{"id":7}}')
    vi.stubGlobal('fetch', fetch)
    expect(await act(7, { type: 'complete' })).toEqual({ id: 7 })
    expect(fetch).toHaveBeenCalledWith('/api/todos/7/actions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '{"type":"complete"}',
      signal: expect.any(AbortSignal),
    })
  })

  it('sends a repeat rule with PUT and a repeat action with POST', async () => {
    const fetch = answer(200, '{"todo":{"id":7}}')
    vi.stubGlobal('fetch', fetch)
    const input = { rule: { unit: 'week' as const, every: 1, weekdays: [0] }, next_on: '2026-12-06', remind_time: null }
    expect(await setRepeat(7, input)).toEqual({ id: 7 })
    expect(fetch).toHaveBeenLastCalledWith('/api/todos/7/repeat', expect.objectContaining({ method: 'PUT', body: JSON.stringify(input) }))
    const fetch2 = answer(200, '{"todo":{"id":7}}')
    vi.stubGlobal('fetch', fetch2)
    expect(await repeatAction(7, 'next_copy')).toEqual({ id: 7 })
    expect(fetch2).toHaveBeenLastCalledWith('/api/todos/7/repeat/actions', expect.objectContaining({ method: 'POST', body: '{"type":"next_copy"}' }))
  })

  it('gives up after 15 s, so a hung request cannot hold the refetches', async () => {
    vi.useFakeTimers()
    try {
      const hang = (_: string, init: RequestInit) => new Promise((_, reject) => init.signal!.addEventListener('abort', () => reject(init.signal!.reason)))
      vi.stubGlobal('fetch', vi.fn(hang))
      const answer = expect(getList('today')).rejects.toEqual(new ApiError(0, 'timed out'))
      await vi.advanceTimersByTimeAsync(14_999)
      await vi.advanceTimersByTimeAsync(1)
      await answer
    } finally {
      vi.useRealTimers()
    }
  })

  it('throws ApiError with the server message, the status text, or status 0 offline', async () => {
    vi.stubGlobal('fetch', answer(400, '{"error":"invalid title"}'))
    await expect(getList('today')).rejects.toEqual(new ApiError(400, 'invalid title'))
    vi.stubGlobal('fetch', answer(403, 'no valid token', 'text/plain'))
    await expect(getList('today')).rejects.toMatchObject({ status: 403 })
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    await expect(getList('today')).rejects.toMatchObject({ status: 0 })
  })

  it('throws ApiError when a 200 is not JSON (an Access login page)', async () => {
    vi.stubGlobal('fetch', answer(200, '<!doctype html><title>Sign in</title>', 'text/html'))
    await expect(getList('today')).rejects.toEqual(new ApiError(200, 'the answer is not JSON'))
  })

  it('reads no body from 204', async () => {
    vi.stubGlobal('fetch', answer(204, ''))
    expect(await deleteChecklistItem(3)).toBeUndefined()
  })
})
