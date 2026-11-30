import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { askBadge, badgeSupported, canAskBadge, syncBadge } from './badge'

const setAppBadge = vi.fn()
const clearAppBadge = vi.fn()
let permission: string
let requestPermission: ReturnType<typeof vi.fn>

beforeEach(() => {
  setAppBadge.mockReset().mockResolvedValue(undefined)
  clearAppBadge.mockReset().mockResolvedValue(undefined)
  permission = 'granted'
  requestPermission = vi.fn()
  vi.stubGlobal('navigator', { setAppBadge, clearAppBadge })
  vi.stubGlobal('window', { Notification: true })
  vi.stubGlobal('Notification', {
    get permission() {
      return permission
    },
    requestPermission,
  })
})
afterEach(() => vi.unstubAllGlobals())

describe('badge', () => {
  it('sets the count when granted, and clears it at 0', () => {
    syncBadge(3)
    expect(setAppBadge).toHaveBeenCalledWith(3)
    syncBadge(0)
    expect(clearAppBadge).toHaveBeenCalledTimes(1)
    expect(setAppBadge).toHaveBeenCalledTimes(1)
  })

  it('does nothing while the permission is default', () => {
    permission = 'default'
    syncBadge(3)
    expect(setAppBadge).not.toHaveBeenCalled()
    expect(canAskBadge()).toBe(true)
  })

  it('does not throw without the API', () => {
    vi.stubGlobal('navigator', {})
    vi.stubGlobal('window', {})
    expect(badgeSupported()).toBe(false)
    expect(canAskBadge()).toBe(false)
    expect(() => syncBadge(2)).not.toThrow()
  })

  it('askBadge asks, then shows the last synced count', async () => {
    permission = 'default'
    syncBadge(5)
    requestPermission.mockImplementation(async () => (permission = 'granted'))
    expect(await askBadge()).toBe(true)
    expect(setAppBadge).toHaveBeenCalledWith(5)
    expect(canAskBadge()).toBe(false)
  })

  it('askBadge is false when the answer is no', async () => {
    permission = 'default'
    requestPermission.mockImplementation(async () => (permission = 'denied'))
    expect(await askBadge()).toBe(false)
    expect(setAppBadge).not.toHaveBeenCalled()
  })

  it('swallows a rejected setAppBadge', async () => {
    setAppBadge.mockRejectedValue(new Error('no'))
    expect(() => syncBadge(1)).not.toThrow()
    await Promise.resolve()
  })
})
