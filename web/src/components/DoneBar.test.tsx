// @vitest-environment happy-dom
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeEach, expect, it } from 'vitest'
import { DoneBar } from './DoneBar'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

let el: HTMLElement
let root: Root
beforeEach(() => {
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

const show = (count?: number) =>
  act(() =>
    root.render(
      <MemoryRouter>
        <DoneBar count={count} />
      </MemoryRouter>,
    ),
  )

it('shows the count and opens the Logbook', () => {
  show(3)
  expect(el.textContent).toBe('3 done today')
  expect(el.querySelector('a')!.getAttribute('href')).toBe('/logbook')
})

it('hides at 0 and before the count loads', () => {
  show(0)
  expect(el.textContent).toBe('')
  show(undefined)
  expect(el.textContent).toBe('')
})
