// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import { getHabits, getSidebar, type Habit } from '../api'
import Home from './Home'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), getSidebar: vi.fn(), getHabits: vi.fn() }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

async function renderHome(today: number, inbox: number) {
  vi.mocked(getSidebar).mockResolvedValue({ areas: [], projects: [], other_projects: [], today, inbox, unsorted: 4 })
  const habit = (id: number, active: boolean, today: Habit['today']): Habit => ({
    id, name: `h${id}`, active, created_at: '2026-12-01T00:00:00Z', today, streak: 0, best: 0, total: 0, last_done: null, recent: [],
  })
  // Left today: only the active habit not logged (not the done one, not the archived one).
  vi.mocked(getHabits).mockResolvedValue({ today: '2026-12-19', habits: [habit(1, true, null), habit(2, true, 'done'), habit(3, false, null)] })
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  const el = document.body.appendChild(document.createElement('div'))
  act(() =>
    createRoot(el).render(
      <QueryClientProvider client={qc}>
        <MemoryRouter>
          <Home />
        </MemoryRouter>
      </QueryClientProvider>,
    ),
  )
  const link = (name: string) => el.querySelector(`a[href="/${name}"]`)!
  await vi.waitFor(() => expect(getSidebar).toHaveBeenCalled())
  return link
}

describe('Home counts', () => {
  it('shows the Inbox count next to the Today count', async () => {
    const link = await renderHome(3, 5)
    await vi.waitFor(() => expect(link('inbox').textContent).toBe('Inbox5'))
    expect(link('today').textContent).toBe('Today3')
    expect(link('matrix').textContent).toBe('Matrix4')
    await vi.waitFor(() => expect(link('habits').textContent).toBe('Habits1'))
  })

  it('shows no Inbox number when it is empty', async () => {
    const link = await renderHome(3, 0)
    await vi.waitFor(() => expect(link('today').textContent).toBe('Today3'))
    expect(link('inbox').textContent).toBe('Inbox')
  })
})
