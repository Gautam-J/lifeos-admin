import { useSyncExternalStore } from 'react'

// One short message at a time, raised from anywhere (a query or a mutation that failed).
let message = ''
let timer: ReturnType<typeof setTimeout> | undefined
const listeners = new Set<() => void>()
const set = (m: string) => {
  message = m
  listeners.forEach((l) => l())
}
const subscribe = (l: () => void) => {
  listeners.add(l)
  return () => listeners.delete(l)
}

export function showToast(m: string) {
  clearTimeout(timer)
  set(m)
  timer = setTimeout(() => set(''), 3000)
}

export function Toast() {
  const m = useSyncExternalStore(subscribe, () => message)
  // The live region is always there, so a screen reader reads each new message.
  return (
    <div
      role="status"
      aria-live="polite"
      className="pointer-events-none fixed inset-x-4 bottom-[calc(env(safe-area-inset-bottom)+80px)] z-50 flex justify-center"
    >
      {m && <div className="rounded-full bg-[#3a3f4a] px-4 py-2.5 text-[15px] text-white shadow-lg">{m}</div>}
    </div>
  )
}
