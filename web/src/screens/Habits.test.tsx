// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { MemoryRouter } from 'react-router'
import { beforeEach, expect, it, vi } from 'vitest'
import { getHabits, setHabitDay, type Habit } from '../api'
import Habits from './Habits'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), getHabits: vi.fn(), setHabitDay: vi.fn() }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

const habit = (id: number, name: string, over: Partial<Habit> = {}): Habit => ({
  id, name, active: true, created_at: '2026-12-01T00:00:00Z', today: null,
  streak: 0, best: 0, total: 0, last_done: null, recent: ['', '', '', '', '', '', ''], ...over,
})

beforeEach(() => {
  vi.mocked(setHabitDay).mockReset()
  vi.mocked(getHabits).mockResolvedValue({
    today: '2026-12-19',
    habits: [
      habit(1, 'Meditate', { streak: 4, best: 6, total: 20, last_done: '2026-12-18', recent: ['done', 'done', '', 'done', 'done', 'done', ''] }),
      habit(2, 'Cold Shower', { today: 'done', streak: 1, best: 1, total: 1, last_done: '2026-12-19' }),
      habit(3, 'Gym', { active: false }),
    ],
  })
})

async function render() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const el = document.body.appendChild(document.createElement('div'))
  act(() =>
    createRoot(el).render(
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={['/habits']}>
          <Habits />
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  )
  await vi.waitFor(() => expect(el.textContent).toContain('Meditate'))
  return el
}

it('lists the active habits with their streaks and hides the archived ones under a fold', async () => {
  const el = await render()
  expect(el.textContent).toContain('1 of 2 done today')
  expect(el.textContent).toContain('4 days in a row')
  expect(el.querySelector('a[href="/habits/1"]')).not.toBeNull()
  expect(el.textContent).toContain('Archived (1)')
  expect(el.querySelector('a[href="/habits/3"]')).toBeNull()
})

it('ticks today with one tap and clears a done day', async () => {
  vi.mocked(setHabitDay).mockImplementation(async (id) => habit(id, 'x'))
  const el = await render()
  const box = (name: string) => el.querySelector<HTMLButtonElement>(`[role="checkbox"][aria-label^="${name}"]`)!
  expect(box('Cold Shower').getAttribute('aria-checked')).toBe('true')
  // Cold Shower is logged, so its Skip is off; Meditate's is on.
  expect(el.querySelector<HTMLButtonElement>('[aria-label="Skip Cold Shower today"]')!.disabled).toBe(true)
  expect(el.querySelector<HTMLButtonElement>('[aria-label="Skip Meditate today"]')!.disabled).toBe(false)
  await act(async () => box('Meditate').click())
  expect(setHabitDay).toHaveBeenLastCalledWith(1, '2026-12-19', 'done')
  await act(async () => box('Cold Shower').click())
  expect(setHabitDay).toHaveBeenLastCalledWith(2, '2026-12-19', null)
})

it('skips today with the skip button', async () => {
  vi.mocked(setHabitDay).mockImplementation(async (id) => habit(id, 'x'))
  const el = await render()
  await act(async () => el.querySelector<HTMLButtonElement>('[aria-label="Skip Meditate today"]')!.click())
  expect(setHabitDay).toHaveBeenLastCalledWith(1, '2026-12-19', 'skipped')
})
