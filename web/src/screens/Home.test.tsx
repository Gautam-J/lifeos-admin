// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import { getSidebar } from '../api'
import Home from './Home'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), getSidebar: vi.fn() }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

async function renderHome(today: number, inbox: number) {
  vi.mocked(getSidebar).mockResolvedValue({ areas: [], projects: [], other_projects: [], today, inbox, unsorted: 4 })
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
  })

  it('shows no Inbox number when it is empty', async () => {
    const link = await renderHome(3, 0)
    await vi.waitFor(() => expect(link('today').textContent).toBe('Today3'))
    expect(link('inbox').textContent).toBe('Inbox')
  })
})
