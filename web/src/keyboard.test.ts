// @vitest-environment happy-dom
import { act, createElement } from 'react'
import { createRoot } from 'react-dom/client'
import { describe, expect, it } from 'vitest'
import { KeyboardProxy, primeKeyboard } from './keyboard'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

describe('keyboard', () => {
  it('primeKeyboard focuses the proxy', () => {
    const el = document.body.appendChild(document.createElement('div'))
    act(() => createRoot(el).render(createElement(KeyboardProxy)))
    primeKeyboard()
    expect(document.activeElement?.id).toBe('keyboard-proxy')
  })

  it('primeKeyboard without a proxy does not throw', () => {
    document.body.innerHTML = ''
    expect(() => primeKeyboard()).not.toThrow()
  })
})
