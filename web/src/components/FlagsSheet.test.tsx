// @vitest-environment happy-dom
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import type { Action, Todo } from '../types'
import { FlagsSheet } from './FlagsSheet'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

let el: HTMLElement
let root: Root
beforeEach(() => {
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const open = (todo?: Partial<Todo>) => {
  const onPick = vi.fn<(a: Action) => void>()
  const onClose = vi.fn()
  act(() => root.render(<FlagsSheet todo={todo as Todo | undefined} open onClose={onClose} onPick={onPick} />))
  return { onPick, onClose }
}
const click = (name: string) => act(() => [...document.querySelectorAll<HTMLElement>('button')].find((b) => b.textContent?.trim() === name)!.click())
const pressed = (name: string) => [...document.querySelectorAll<HTMLElement>('button')].find((b) => b.textContent?.trim() === name)!.getAttribute('aria-pressed')
const result = () => document.querySelector('[data-result]')!.textContent

it('sends only the flag that changed, and shows the quadrant it gives', () => {
  const { onPick, onClose } = open({ id: 1, urgent: true, important: null })
  expect(pressed('Urgent')).toBe('true')
  expect(pressed('Important')).toBe('false')
  expect(pressed('Not important')).toBe('false')
  expect(result()).toBe('Unsorted')
  click('Not important')
  expect(result()).toBe('→ Delegate')
  click('Done')
  expect(onPick).toHaveBeenCalledWith({ type: 'flags', important: false })
  expect(onClose).toHaveBeenCalled()
})

it('clears a flag on a second tap on the card', () => {
  const { onPick } = open({ id: 1, urgent: true, important: true })
  click('Urgent')
  expect(pressed('Urgent')).toBe('false')
  click('Done')
  expect(onPick).toHaveBeenCalledWith({ type: 'flags', urgent: null })
})

it('sends nothing when nothing changed', () => {
  const { onPick, onClose } = open({ id: 1 })
  click('Done')
  expect(onPick).not.toHaveBeenCalled()
  expect(onClose).toHaveBeenCalled()
})

it('in bulk starts empty, and a second tap takes the flag back out', () => {
  const { onPick } = open(undefined)
  click('Important')
  click('Urgent')
  click('Urgent')
  click('Done')
  expect(onPick).toHaveBeenCalledWith({ type: 'flags', important: true })
})
