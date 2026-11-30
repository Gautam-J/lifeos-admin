// @vitest-environment happy-dom
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it } from 'vitest'
import { PlaceIcon } from './PlaceIcon'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

let el: HTMLElement
let root: Root
beforeEach(() => {
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const svg = (p: Parameters<typeof PlaceIcon>[0]) => {
  act(() => root.render(<PlaceIcon {...p} />))
  return el.querySelector('svg')!
}

it('draws a known icon in its colour', () => {
  const s = svg({ kind: 'area', icon: 'wallet', color: 'green', size: 20 })
  expect(s.classList).toContain('lucide-wallet')
  expect(s.getAttribute('stroke')).toBe('var(--color-green)')
})

it('falls back to the defaults for an unknown name or no icon', () => {
  let s = svg({ kind: 'area', icon: 'no-such-icon', color: 'red', size: 20 })
  expect(s.classList).toContain('lucide-box')
  expect(s.getAttribute('stroke')).toBe('var(--color-aqua)')
  s = svg({ kind: 'project', icon: null, color: null, size: 20 })
  expect(s.classList).toContain('lucide-circle')
  expect(s.getAttribute('stroke')).toBe('var(--color-blue)')
})

it('draws a known icon in the default colour when the colour is null', () => {
  expect(svg({ kind: 'project', icon: 'code', color: null, size: 20 }).getAttribute('stroke')).toBe('var(--color-blue)')
})
