// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { setRepeat } from '../api'
import type { Repeat, Todo } from '../types'
import { RepeatSheet } from './RepeatSheet'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), setRepeat: vi.fn(() => new Promise(() => {})) }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

let el: HTMLElement
let root: Root
beforeEach(() => {
  vi.clearAllMocks()
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-11-30T06:30:00Z')) // Monday 30 Nov, 12:00 IST
  el = document.body.appendChild(document.createElement('div'))
  root = createRoot(el)
})
afterEach(() => {
  act(() => root.unmount())
  vi.useRealTimers()
})

const template = (repeat: Omit<Repeat, 'paused' | 'next_dates'>) =>
  ({ id: 7, title: 't', status: 'open', trashed: false, repeat: { ...repeat, paused: false, next_dates: [] } }) as unknown as Todo
const render = (t: Todo) =>
  act(() =>
    root.render(
      <QueryClientProvider client={new QueryClient()}>
        <RepeatSheet todo={t} open onClose={() => {}} />
      </QueryClientProvider>,
    ),
  )
const button = (name: string) => [...document.querySelectorAll<HTMLElement>('button')].find((b) => b.getAttribute('aria-label') === name || b.textContent?.trim() === name)!
const click = (name: string) => act(() => button(name).click())
const save = async () => {
  click('Save')
  await act(async () => {}) // the mutation calls the api a tick later
  return vi.mocked(setRepeat).mock.calls[0][1]
}

it('a weekday added under On moves Next to the first matching day from today', async () => {
  render(template({ unit: 'week', every: 2, weekdays: [0], next_on: '2026-12-13', remind_time: null }))
  click('On Sunday')
  click('On Wednesday')
  click('Back')
  expect(button('Next Wed')).toBeTruthy()
  expect(await save()).toEqual({ rule: { unit: 'week', every: 2, weekdays: [0, 3] }, next_on: '2026-12-02', remind_time: null })
})

it('a new day of the month moves Next; opening On without a change keeps it', async () => {
  render(template({ unit: 'month', every: 3, month_day: 9, next_on: '2027-02-09', remind_time: null }))
  click('On the 9th day')
  click('Back')
  expect(button('Next 9 Feb')).toBeTruthy()
  click('On the 9th day')
  act(() => [...document.querySelectorAll<HTMLElement>('[role=option]')].find((o) => o.textContent === '1st')!.click())
  click('Back')
  expect(await save()).toEqual({ rule: { unit: 'month', every: 3, month_day: 1 }, next_on: '2026-12-01', remind_time: null })
})
