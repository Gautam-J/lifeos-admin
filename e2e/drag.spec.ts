import { expect, test, type Page } from '@playwright/test'
import { insert, unique } from './helpers'
import { longPressDrag, mouseDrag, swipeUp } from './touch'

// Resolves once the drop's order is saved.
const saved = (page: Page) => page.waitForResponse((r) => r.url().endsWith('/api/reorder') && r.status() === 204)

test('mouse drag reorders the Inbox', async ({ page, request }) => {
  const [a, b, c] = [unique('mouse drag'), unique('mouse drag'), unique('mouse drag')]
  for (const title of [a, b, c]) await insert(request, { title }) // new to-dos go on top: c, b, a
  await page.goto('/inbox')
  const mine = page.locator('main button[data-todo]', { hasText: 'mouse drag' })
  await expect(mine).toContainText([c, b, a])
  await expect(page.locator('main button[data-todo]').nth(2)).toContainText(a) // the 3rd row

  const save = saved(page)
  await mouseDrag(page, mine.nth(2), mine.nth(0))
  await expect(mine).toContainText([a, c, b])
  await expect(page.locator('section[data-card]')).toHaveCount(0) // the drop is not a tap
  await save
  await page.reload()
  await expect(mine).toContainText([a, c, b])
})

test('long press drags in Today', async ({ page, request }) => {
  const [a, b, c] = [unique('touch drag'), unique('touch drag'), unique('touch drag')]
  for (const title of [a, b, c]) await insert(request, { title, list: 'anytime', start_days: 0 })
  await page.goto('/today')
  const mine = page.locator('main button[data-todo]', { hasText: 'touch drag' })
  await expect(mine).toContainText([c, b, a])

  const save = saved(page)
  await longPressDrag(page, mine.nth(2), mine.nth(0))
  await expect(mine).toContainText([a, c, b])
  await expect(page.locator('section[data-card]')).toHaveCount(0)
  await save
  await page.reload()
  await expect(mine).toContainText([a, c, b])
})

test('a tap still opens the card and a swipe still scrolls', async ({ page }) => {
  let reorders = 0
  page.on('request', (r) => r.url().endsWith('/api/reorder') && reorders++)
  await page.setViewportSize({ width: 393, height: 300 }) // so the Inbox is taller than the screen
  await page.goto('/inbox')
  const rows = page.locator('main button[data-todo]')
  await expect(rows.nth(3)).toBeAttached()
  const before = await rows.allTextContents()

  await rows.first().tap()
  await expect(page.locator('section[data-card]')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('section[data-card]')).toBeHidden()

  await page.evaluate(() => window.scrollTo(0, 0))
  await swipeUp(page, rows.nth(1), 120)
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(0)
  expect(await rows.allTextContents()).toEqual(before)
  expect(reorders).toBe(0)
})

test('checklist items reorder by their handle', async ({ page, request }) => {
  const title = unique('checklist drag')
  const { todo } = await (await request.post('/api/todos', { data: { title, notes: '', target: { kind: 'inbox' } } })).json()
  for (const item of ['one', 'two', 'three']) {
    expect((await request.post(`/api/todos/${todo.id}/checklist`, { data: { title: item } })).status()).toBe(201)
  }
  const items = page.getByRole('list', { name: 'Checklist' }).getByRole('checkbox')
  const names = () => items.evaluateAll((els) => els.map((e) => e.getAttribute('aria-label')))
  await page.goto('/inbox')
  await page.getByRole('button', { name: title }).click()
  await expect.poll(names).toEqual(['one', 'two', 'three'])

  const save = saved(page)
  await mouseDrag(page, page.getByRole('button', { name: 'Reorder three', exact: true }), page.getByRole('button', { name: 'Reorder one', exact: true }))
  await expect.poll(names).toEqual(['three', 'one', 'two'])
  await save
  await page.reload()
  await page.getByRole('button', { name: title }).click()
  await expect.poll(names).toEqual(['three', 'one', 'two'])
})
