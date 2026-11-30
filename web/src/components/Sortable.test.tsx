// @vitest-environment happy-dom
import { act } from 'react'
import { createRoot } from 'react-dom/client'
import { expect, it } from 'vitest'
import { SortableList } from './Sortable'

Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true })

it('a list that unmounts mid-drag leaves clicks alone', async () => {
  const el = document.body.appendChild(document.createElement('div'))
  const root = createRoot(el)
  act(() =>
    root.render(
      <SortableList items={[1, 2]} id={(n) => n} onReorder={() => {}}>
        {(n, drag) => (
          <div key={n} ref={drag.ref} {...drag.handleProps} data-row={n}>
            row {n}
          </div>
        )}
      </SortableList>,
    ),
  )
  const row = el.querySelector<HTMLElement>('[data-row="1"]')!
  row.focus()
  await act(async () => {
    row.dispatchEvent(new KeyboardEvent('keydown', { key: ' ', code: 'Space', bubbles: true }))
  })
  // The drag started: a click is held back.
  const during = new MouseEvent('click', { bubbles: true, cancelable: true })
  document.body.dispatchEvent(during)
  expect(during.defaultPrevented).toBe(true)

  act(() => root.unmount())
  const after = new MouseEvent('click', { bubbles: true, cancelable: true })
  document.body.dispatchEvent(after)
  expect(after.defaultPrevented).toBe(false)
})
