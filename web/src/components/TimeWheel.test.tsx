// @vitest-environment happy-dom
import { act, type ReactNode } from 'react'
import { createRoot } from 'react-dom/client'
import { describe, expect, it, vi } from 'vitest'
import { TimeWheel } from './TimeWheel'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

function render(ui: ReactNode) {
  const el = document.body.appendChild(document.createElement('div'))
  act(() => createRoot(el).render(ui))
  return el
}
const button = (el: HTMLElement, name: string) => [...el.querySelectorAll('button')].find((b) => b.textContent === name)!
const selected = (list: Element) => list.querySelector('[aria-selected=true]')?.textContent

describe('TimeWheel', () => {
  it('offers the hours and the minutes in steps of 5, shows the value and sets it', () => {
    const onSet = vi.fn()
    const el = render(<TimeWheel value="05:00" onSet={onSet} onCancel={() => {}} />)
    const [hours, minutes] = el.querySelectorAll('[role=listbox]')
    expect([...hours.querySelectorAll('[role=option]')].map((o) => o.textContent)).toEqual(
      Array.from({ length: 24 }, (_, h) => String(h).padStart(2, '0')),
    )
    expect([...minutes.querySelectorAll('[role=option]')].map((o) => o.textContent)).toEqual(
      Array.from({ length: 12 }, (_, i) => String(i * 5).padStart(2, '0')),
    )
    expect([selected(hours), selected(minutes)]).toEqual(['05', '00'])
    act(() => button(el, 'Set').click())
    expect(onSet).toHaveBeenCalledWith('05:00')
  })

  it('moves with the arrow keys and cancels', () => {
    const [onSet, onCancel] = [vi.fn(), vi.fn()]
    const el = render(<TimeWheel value="23:55" onSet={onSet} onCancel={onCancel} />)
    const [hours, minutes] = el.querySelectorAll('[role=listbox]')
    const key = (list: Element, k: string) => act(() => list.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true })))
    key(hours, 'ArrowUp')
    key(minutes, 'ArrowDown') // already the last: stays
    key(minutes, 'ArrowUp')
    expect([selected(hours), selected(minutes)]).toEqual(['22', '50'])
    expect(hours.getAttribute('aria-activedescendant')).toBe(hours.querySelector('[aria-selected=true]')!.id)
    act(() => button(el, 'Set').click())
    expect(onSet).toHaveBeenCalledWith('22:50')
    act(() => button(el, 'Cancel').click())
    expect(onCancel).toHaveBeenCalled()
  })
})
