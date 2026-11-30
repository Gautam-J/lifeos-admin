import { createElement, useEffect, type RefObject } from 'react'

// iOS shows the keyboard only for a field focused inside the tap that asks for it.
// Home's Quick Find and + open a new screen whose field does not exist yet, so the tap
// focuses this hidden field first (the keyboard stays up) and the new field takes the focus.
export function KeyboardProxy() {
  return createElement('input', {
    id: 'keyboard-proxy',
    'aria-hidden': true,
    tabIndex: -1,
    style: { position: 'fixed', top: 0, left: 0, width: 1, height: 1, opacity: 0, fontSize: 16 }, // 16 px: iOS zooms on smaller fields
  })
}

export function primeKeyboard() {
  document.getElementById('keyboard-proxy')?.focus()
}

export function useFocusOnMount(ref: RefObject<HTMLElement | null>) {
  useEffect(() => ref.current?.focus(), [ref])
}
