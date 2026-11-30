import { beforeEach, describe, expect, it, vi } from 'vitest'
import { showToast } from './components/Toast'

vi.mock('./components/Toast', () => ({ showToast: vi.fn() }))

// A fresh module per test: the once-a-minute limit lives in it.
let queryClient: typeof import('./queries').queryClient
let ApiError: typeof import('./api').ApiError
beforeEach(async () => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-11-30T10:00:00Z'))
  vi.mocked(showToast).mockClear()
  vi.resetModules()
  ;({ queryClient } = await import('./queries'))
  ;({ ApiError } = await import('./api'))
})

// Fails a refetch of a query that has data (cached = true) or none.
const fail = async (err: unknown, cached = true, key = 'k') => {
  if (cached) queryClient.setQueryData([key], 1)
  await queryClient
    .fetchQuery({
      queryKey: [key],
      queryFn: () => Promise.reject(err),
      staleTime: 0,
      retry: false,
    })
    .catch(() => {})
}
const REFRESH = "Couldn't refresh. Open the app again to log in."

describe('queryCache.onError', () => {
  it('says so once when Access answers with its login page, and not again within a minute', async () => {
    await fail(new ApiError(200, 'the answer is not JSON'))
    expect(showToast).toHaveBeenCalledExactlyOnceWith(REFRESH)
    vi.setSystemTime(Date.now() + 59_000)
    await fail(new ApiError(0, 'network error'), true, 'k2')
    expect(showToast).toHaveBeenCalledTimes(1)
    vi.setSystemTime(Date.now() + 2_000)
    await fail(new ApiError(401, 'Unauthorized'), true, 'k3')
    expect(showToast).toHaveBeenCalledTimes(2)
  })

  it.each([0, 401, 403])('says so for status %i on a cached query', async (status) => {
    await fail(new ApiError(status, 'x'))
    expect(showToast).toHaveBeenCalledWith(REFRESH)
  })

  it('says nothing for a 404 or a 500 on a cached query', async () => {
    await fail(new ApiError(404, 'not found'))
    await fail(new ApiError(500, 'boom'), true, 'k2')
    expect(showToast).not.toHaveBeenCalled()
  })

  it('keeps release 1 message for a query without data', async () => {
    await fail(new ApiError(200, 'the answer is not JSON'), false)
    expect(showToast).toHaveBeenCalledExactlyOnceWith("Couldn't load. Check the connection.")
  })

  it('says nothing for a 404 on a query without data', async () => {
    await fail(new ApiError(404, 'not found'), false)
    expect(showToast).not.toHaveBeenCalled()
  })
})
