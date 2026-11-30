// @vitest-environment happy-dom
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { IconSheet } from './IconSheet'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

let el: HTMLElement
let root: Root
beforeEach(() => {
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const render = (p: { icon: string | null; color: string | null; onPick?: (icon: string | null, color: string | null) => void }) => {
  const onPick = vi.fn(p.onPick)
  act(() => root.render(<IconSheet kind="area" icon={p.icon} color={p.color} onPick={onPick} onClose={() => {}} />))
  return onPick
}
const button = (label: string) =>
  [...document.querySelectorAll<HTMLElement>('button')].find((b) => b.getAttribute('aria-label') === label || b.textContent?.trim() === label)

it('saves a tapped icon with the selected colour', () => {
  const onPick = render({ icon: null, color: null })
  act(() => button('house')!.click())
  expect(onPick).toHaveBeenCalledWith('house', 'aqua')
})

it('saves a tapped colour when an icon is set', () => {
  const onPick = render({ icon: 'wallet', color: 'green' })
  act(() => button('red')!.click())
  expect(onPick).toHaveBeenCalledWith('wallet', 'red')
})

it('only changes the colour when no icon is set', () => {
  const onPick = render({ icon: null, color: null })
  act(() => button('red')!.click())
  expect(onPick).not.toHaveBeenCalled()
  expect(button('red')!.getAttribute('aria-pressed')).toBe('true')
})

it('offers Remove icon only when one is set', () => {
  render({ icon: null, color: null })
  expect(button('Remove icon')).toBeUndefined()
  const onPick = render({ icon: 'wallet', color: 'green' })
  act(() => button('Remove icon')!.click())
  expect(onPick).toHaveBeenCalledWith(null, null)
})

it('filters the grid by the search', () => {
  render({ icon: null, color: null })
  const input = document.querySelector<HTMLInputElement>('input')!
  act(() => {
    // React tracks the value; set it through the native setter so onChange fires.
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(input, 'money')
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
  expect(button('wallet')).toBeDefined()
  expect(button('house')).toBeUndefined()
})
