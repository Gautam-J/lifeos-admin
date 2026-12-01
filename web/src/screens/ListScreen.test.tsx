// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import { ApiError, getList, getSidebar } from '../api'
import type { Todo } from '../types'
import ListScreen from './ListScreen'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), getList: vi.fn(), getSidebar: vi.fn() }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

const done = (id: number) => ({ id, title: `Done ${id}`, notes: '', status: 'done', trashed: false, checklist_total: 0 }) as Todo
const page = (from: number, n: number) => Array.from({ length: n }, (_, i) => done(from + i))

describe('Logbook', () => {
  it('keeps the shown rows when the next page fails, and tries it again', async () => {
    vi.mocked(getSidebar).mockResolvedValue({ areas: [], projects: [], other_projects: [], today: 0, inbox: 0 })
    let fail = true
    vi.mocked(getList).mockImplementation(async (_, offset = 0) => {
      if (offset === 0) return page(1, 100)
      if (fail) throw new ApiError(0, 'network error')
      return page(101, 1)
    })
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const el = document.body.appendChild(document.createElement('div'))
    act(() =>
      createRoot(el).render(
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <ListScreen name="logbook" />
          </MemoryRouter>
        </QueryClientProvider>,
      ),
    )
    const rows = () => el.querySelectorAll('[role=checkbox]').length
    const more = () => [...el.querySelectorAll('button')].find((b) => /Load more|Try again/.test(b.textContent!))
    await vi.waitFor(() => expect(rows()).toBe(100))

    await act(async () => more()!.click())
    await vi.waitFor(() => expect(more()?.textContent).toBe('Try again'))
    expect(rows()).toBe(100)

    fail = false
    await act(async () => more()!.click())
    await vi.waitFor(() => expect(rows()).toBe(101))
    expect(more()).toBeUndefined()
  }, 15_000) // real timers: over 5 s on the Pi under a full run
})

describe('Anytime', () => {
  it('shows the rows ungrouped when the sidebar fails', async () => {
    vi.mocked(getSidebar).mockRejectedValue(new ApiError(0, 'network error'))
    vi.mocked(getList).mockResolvedValue([done(1), done(2)])
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    const el = document.body.appendChild(document.createElement('div'))
    act(() =>
      createRoot(el).render(
        <QueryClientProvider client={qc}>
          <MemoryRouter>
            <ListScreen name="anytime" />
          </MemoryRouter>
        </QueryClientProvider>,
      ),
    )
    await vi.waitFor(() => expect(el.querySelectorAll('[role=checkbox]').length, el.innerHTML).toBe(2))
  })
})
