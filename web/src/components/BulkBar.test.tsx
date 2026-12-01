// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, useEffect } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { bulk } from '../api'
import { SelectionProvider, useSelection, type Selection } from '../selection'
import type { Todo } from '../types'
import { KeepProvider, newKeep } from '../useAct'
import { BulkBar } from './BulkBar'
import { showToast } from './Toast'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), bulk: vi.fn(() => new Promise(() => {})) }))
vi.mock('./Toast', () => ({ showToast: vi.fn() }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

const todo = (id: number) => ({ id, title: `t${id}`, status: 'open', trashed: false }) as Todo

let el: HTMLElement
let root: Root
let sel: Selection
beforeEach(() => {
  vi.clearAllMocks()
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => act(() => root.unmount()))

// BulkBar over shown rows, in selection mode with ids selected.
function Harness({ shown, ids }: { shown: Todo[]; ids: number[] }) {
  sel = useSelection()
  const keep = newKeep(() => {})
  keep.shown = shown
  useEffect(() => {
    sel.start()
    sel.all(ids)
  }, []) // eslint-disable-line react-hooks/exhaustive-deps
  return (
    <SelectionProvider value={sel}>
      <KeepProvider value={keep}>
        <BulkBar />
      </KeepProvider>
    </SelectionProvider>
  )
}
const render = (shown: Todo[], ids: number[]) =>
  act(() =>
    root.render(
      <QueryClientProvider client={new QueryClient()}>
        <Harness shown={shown} ids={ids} />
      </QueryClientProvider>,
    ),
  )
const click = (name: string) => act(() => [...document.querySelectorAll<HTMLElement>('button')].find((b) => b.textContent?.trim() === name || b.getAttribute('aria-label') === name)!.click())

it('counts only the selected rows still shown, and drops the others from the selection', () => {
  render([todo(1), todo(2)], [1, 2, 3])
  expect(el.querySelector('[role=toolbar]')?.getAttribute('aria-label')).toBe('2 selected')
  expect([...sel.ids].sort()).toEqual([1, 2])
})

it('refuses more than 500 to-dos with a toast and sends nothing', () => {
  const many = Array.from({ length: 501 }, (_, i) => todo(i + 1))
  render(many, [1])
  click('More')
  click('Select All')
  expect(el.querySelector('[role=toolbar]')?.getAttribute('aria-label')).toBe('501 selected')
  click('More')
  click('Mark as Done')
  expect(showToast).toHaveBeenCalledWith('Select up to 500 to-dos')
  expect(bulk).not.toHaveBeenCalled()
  expect(sel.on).toBe(true) // the selection stays, to be made smaller
})

it('sets only the flags touched in the sheet on every selected to-do', async () => {
  render([todo(1), todo(2)], [1, 2])
  click('More')
  click('Urgent / Important…')
  click('Not important')
  click('Done')
  expect(sel.on).toBe(false)
  await vi.waitFor(() => expect(bulk).toHaveBeenCalledWith([1, 2], { type: 'flags', important: false }))
})
