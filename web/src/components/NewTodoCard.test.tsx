// @vitest-environment happy-dom
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, createTodo } from '../api'
import { isNew, todayIST } from '../dates'
import type { Target, Todo } from '../types'
import { NewTodoCard } from './NewTodoCard'
import { showToast } from './Toast'

vi.mock('../api', async (orig) => ({ ...(await orig<typeof import('../api')>()), createTodo: vi.fn() }))
vi.mock('./Toast', () => ({ showToast: vi.fn() }))
Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

// A create that answers only when the test says so.
function pending() {
  const answer = {} as { resolve(t: Todo): void; reject(e: unknown): void }
  vi.mocked(createTodo).mockReturnValueOnce(new Promise<Todo>((resolve, reject) => Object.assign(answer, { resolve, reject })))
  return answer
}

describe('NewTodoCard', () => {
  let qc: QueryClient
  let el: HTMLElement
  let root: Root
  let target: Target // refused drafts wait per target: each test has its own project
  let n = 0
  const onDone = vi.fn()
  beforeEach(() => {
    vi.clearAllMocks()
    qc = new QueryClient()
    target = { kind: 'project', id: ++n }
    qc.setQueryData(['project', n], { project: { id: n }, todos: [] })
    el = document.body.appendChild(document.createElement('div'))
    root = createRoot(el)
  })
  afterEach(() => act(() => root.unmount()))
  const open = () => act(() => root.render(<QueryClientProvider client={qc}>{<NewTodoCard target={target} onDone={onDone} />}</QueryClientProvider>))
  const closeCard = () => act(() => root.render(<QueryClientProvider client={qc}>{null}</QueryClientProvider>))
  const field = (name: string) => el.querySelector<HTMLTextAreaElement>(`[aria-label=${name}]`)!
  const type = (name: string, value: string) =>
    act(() => {
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')!.set!.call(field(name), value)
      field(name).dispatchEvent(new Event('input', { bubbles: true }))
    })
  const enter = () => act(() => field('Title').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })))
  const shown = () => [field('Title').value, field('Notes').value]
  const fail = async (a: { reject(e: unknown): void }) => {
    await act(async () => a.reject(new ApiError(0, 'network error')))
    await vi.waitFor(() => expect(showToast).toHaveBeenCalledWith(expect.stringContaining("Couldn't save")))
  }

  it('Enter saves and closes', async () => {
    open()
    pending()
    type('Title', 'milk')
    enter()
    await vi.waitFor(() => expect(createTodo).toHaveBeenCalledTimes(1))
    expect(createTodo).toHaveBeenCalledWith('milk', '', target)
    expect(onDone).toHaveBeenCalledTimes(1)
  })

  it('the optimistic row is first', async () => {
    qc.setQueryData(['project', n], { project: { id: n }, todos: [{ id: 5, title: 'old' }] })
    open()
    pending()
    type('Title', 'milk')
    enter()
    await vi.waitFor(() => expect(qc.getQueryData<{ todos: Todo[] }>(['project', n])?.todos.map((t) => t.title)).toEqual(['milk', 'old']))
  })

  it('a draft added in Today is not new (no dot while the server answers)', async () => {
    target = { kind: 'today' }
    qc.setQueryData(['list', 'today'], [])
    open()
    pending()
    type('Title', 'milk')
    enter()
    const today = todayIST(new Date())
    await vi.waitFor(() => expect(qc.getQueryData<Todo[]>(['list', 'today'])).toHaveLength(1))
    expect(isNew(qc.getQueryData<Todo[]>(['list', 'today'])![0], today)).toBe(false)
  })

  it('Enter on a blank title keeps the card', () => {
    open()
    type('Title', '   ')
    enter()
    expect(createTodo).not.toHaveBeenCalled()
    expect(onDone).not.toHaveBeenCalled()
  })

  it('Enter in notes adds a line', () => {
    open()
    type('Title', 'milk')
    type('Notes', 'one\ntwo')
    act(() => field('Notes').dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true })))
    expect(field('Notes').value).toContain('\n')
    expect(createTodo).not.toHaveBeenCalled()
    expect(onDone).not.toHaveBeenCalled()
  })

  it('keeps a refused draft while the next one is typed, without mixing their notes, and brings it back after', async () => {
    open()
    const a = pending()
    type('Title', 'Call the bank')
    type('Notes', 'about the card')
    enter()
    expect(shown()).toEqual(['', ''])
    type('Title', 'Buy bread') // the next draft, no notes
    await fail(a)
    expect(shown()).toEqual(['Buy bread', '']) // (c) the refused draft's notes do not land in this one
    expect(qc.getQueryData<{ todos: Todo[] }>(['project', n])?.todos).toEqual([]) // its row went

    pending().resolve({ id: 9, title: 'Buy bread' } as Todo)
    enter()
    await vi.waitFor(() => expect(shown()).toEqual(['Call the bank', 'about the card'])) // (a) back once the card is empty
  })

  it('brings a draft refused after the card closed back in the next card, and says so', async () => {
    open()
    const a = pending()
    type('Title', 'Call the bank')
    enter()
    closeCard()
    await fail(a)
    expect(showToast).toHaveBeenCalledWith("Couldn't save “Call the bank”. Tap + to try again.")
    open()
    expect(shown()).toEqual(['Call the bank', '']) // (b)

    const retry = pending()
    enter() // sends it again; the card is empty for the next one
    expect(createTodo).toHaveBeenLastCalledWith('Call the bank', '', target)
    expect(shown()).toEqual(['', ''])
    await act(async () => retry.resolve({ id: 10, title: 'Call the bank' } as Todo))
  })

  it('takes the drafts back one at a time', async () => {
    open()
    const [a, b] = [pending(), pending()]
    type('Title', 'One')
    enter()
    type('Title', 'Two')
    enter()
    await fail(a)
    await fail(b)
    expect(shown()).toEqual(['One', ''])
    type('Title', 'One, edited') // editing takes the draft into the card
    expect(shown()).toEqual(['One, edited', ''])
    pending().resolve({ id: 11 } as Todo)
    enter()
    expect(shown()).toEqual(['Two', ''])
  })
})
