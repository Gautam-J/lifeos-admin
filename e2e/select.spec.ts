import { expect, test, type Page } from '@playwright/test'
import { insert, istDay, unique } from './helpers'
import { mouseDrag } from './touch'

const row = (page: Page, title: string) => page.locator('main button[data-todo]', { hasText: title })
const bar = (page: Page) => page.getByRole('toolbar')

// … → Select, then a tap on each row.
async function select(page: Page, ...titles: string[]) {
  await page.getByRole('button', { name: 'More' }).click()
  await page.getByRole('menuitem', { name: 'Select' }).click()
  for (const t of titles) {
    await row(page, t).click()
    await expect(row(page, t)).toHaveAttribute('aria-pressed', 'true')
  }
}
async function more(page: Page, item: string) {
  await bar(page).getByRole('button', { name: 'More' }).click()
  await page.getByRole('menuitem', { name: item }).click()
}
const selecting = (page: Page) => page.getByRole('button', { name: 'Done', exact: true })

test('Mark as Done ticks the selected rows and ends selection mode', async ({ page, request }) => {
  const [a, b, c] = [unique('bulk done'), unique('bulk done'), unique('bulk done')]
  for (const title of [a, b, c]) await insert(request, { title, list: 'anytime', start_days: 0 })
  await page.goto('/today')
  await select(page, a, b)
  await more(page, 'Mark as Done')
  for (const t of [a, b]) await expect(page.getByRole('checkbox', { name: t })).toHaveAttribute('aria-checked', 'true')
  await expect(row(page, a).getByText(a)).toHaveCSS('text-decoration-line', 'line-through')
  await expect(page.getByRole('checkbox', { name: c })).toHaveAttribute('aria-checked', 'false')
  await expect(selecting(page)).toBeHidden()
  await expect(bar(page)).toBeHidden()
})

test('Move takes the selected rows to a project', async ({ page, request }) => {
  const [a, b] = [unique('bulk move'), unique('bulk move')]
  for (const title of [a, b]) await insert(request, { title })
  await page.goto('/inbox')
  await select(page, a, b)
  await bar(page).getByRole('button', { name: 'Move' }).click()
  await page.getByRole('dialog', { name: 'Move' }).getByRole('button', { name: 'Garden' }).click()
  await expect(page.getByRole('dialog', { name: 'Move' })).toBeHidden()
  await expect(row(page, a)).toHaveCount(0)
  await expect(row(page, b)).toHaveCount(0)
  await expect(selecting(page)).toBeHidden()
  await page.goto('/')
  await page.getByRole('link', { name: 'Garden' }).click()
  await expect(row(page, a)).toBeVisible()
  await expect(row(page, b)).toBeVisible()
})

test('When adds a reminder to every selected row', async ({ page, request }) => {
  const [a, b] = [unique('bulk remind'), unique('bulk remind')]
  for (const title of [a, b]) await insert(request, { title, list: 'anytime', start_days: 0 })
  await page.goto('/today')
  await select(page, a, b)
  await bar(page).getByRole('button', { name: 'When' }).click()
  const when = page.getByRole('dialog', { name: 'When?' })
  await when.getByRole('button', { name: 'Add Reminder' }).click()
  await when.getByRole('listbox', { name: 'Hour' }).getByRole('option', { name: '09' }).click()
  await when.getByRole('listbox', { name: 'Minute' }).getByRole('option', { name: '00' }).click()
  await when.getByRole('button', { name: 'Set' }).click()
  await expect(when).toBeVisible() // a reminder keeps the sheet open
  await when.getByRole('button', { name: 'Close' }).click()
  await expect(when).toBeHidden()
  await expect(selecting(page)).toBeHidden()
  for (const t of [a, b]) await expect(row(page, t)).toContainText('reminder')
})

test('When to a day shows the day at once and the rows leave Today before the server answers', async ({ page, request }) => {
  const [a, b] = [unique('bulk day'), unique('bulk day')]
  for (const title of [a, b]) await insert(request, { title, list: 'anytime', start_days: 0 })
  await page.goto('/today')
  await select(page, a, b)
  await page.route('**/api/todos/bulk', async (route) => {
    await new Promise((r) => setTimeout(r, 5000)) // a slow phone network
    await route.continue()
  })
  await bar(page).getByRole('button', { name: 'When' }).click()
  const when = page.getByRole('dialog', { name: 'When?' })
  const d = istDay(3)
  const day = when.getByRole('button', { name: `${d.weekday} ${d.num} ${d.month}`, exact: true })
  await day.click()
  await expect(when).toBeVisible() // a day keeps the sheet open for a reminder
  await expect(day).toHaveAttribute('aria-pressed', 'true', { timeout: 1000 })
  for (const t of [a, b]) await expect(row(page, t)).toHaveCount(0, { timeout: 1000 })
})

test('Delete moves the selection to the Trash, and Undo brings it back', async ({ page, request }) => {
  const title = unique('bulk delete')
  await insert(request, { title })
  await page.goto('/inbox')
  await select(page, title)
  await bar(page).getByRole('button', { name: 'Delete' }).click()
  await expect(row(page, title)).toHaveCount(0)
  await expect(page.getByText('Moved 1 to Trash')).toBeVisible()
  await page.getByRole('button', { name: 'Undo' }).click()
  await expect(row(page, title)).toBeVisible()
})

test('Deadline… flags every selected row', async ({ page, request }) => {
  const [a, b] = [unique('bulk deadline'), unique('bulk deadline')]
  for (const title of [a, b]) await insert(request, { title })
  const day = istDay(3)
  await page.goto('/inbox')
  await select(page, a, b)
  await more(page, 'Deadline…')
  await page
    .getByRole('dialog', { name: 'Deadline' })
    .getByRole('button', { name: `${day.weekday} ${day.num} ${day.month}`, exact: true })
    .click()
  await expect(page.getByRole('dialog', { name: 'Deadline' })).toBeHidden()
  for (const t of [a, b]) await expect(row(page, t)).toContainText('deadline')
  await expect(selecting(page)).toBeHidden()
})

test('a refused bulk action puts the rows back and says so', async ({ page, request }) => {
  const [a, b] = [unique('bulk refused'), unique('bulk refused')]
  for (const title of [a, b]) await insert(request, { title })
  await page.route('**/api/todos/bulk', async (route) => {
    await new Promise((r) => setTimeout(r, 500))
    await route.fulfill({ status: 500, contentType: 'application/json', body: '{"error":"internal error"}' })
  })
  await page.goto('/inbox')
  await select(page, a, b)
  await more(page, 'Mark as Done')
  await expect(page.getByRole('checkbox', { name: a })).toHaveAttribute('aria-checked', 'true', { timeout: 400 })
  for (const t of [a, b]) await expect(page.getByRole('checkbox', { name: t })).toHaveAttribute('aria-checked', 'false')
  await expect(page.getByText("Couldn't save. Try again.")).toBeVisible()
})

test('a drag in selection mode changes nothing', async ({ page, request }) => {
  const [a, b] = [unique('select drag'), unique('select drag')]
  for (const title of [a, b]) await insert(request, { title })
  let reorders = 0
  page.on('request', (r) => r.url().endsWith('/api/reorder') && reorders++)
  await page.goto('/inbox')
  const mine = page.locator('main button[data-todo]', { hasText: 'select drag' })
  await expect(mine).toContainText([b, a])
  await select(page)
  await mouseDrag(page, mine.nth(1), mine.nth(0))
  await expect(mine).toContainText([b, a])
  expect(reorders).toBe(0)
})

test('closing Move or Deadline without a pick keeps the selection', async ({ page, request }) => {
  const title = unique('bulk dismiss')
  await insert(request, { title })
  await page.goto('/inbox')
  await select(page, title)
  await bar(page).getByRole('button', { name: 'Move' }).click()
  await page.getByRole('dialog', { name: 'Move' }).getByRole('button', { name: 'Close' }).click()
  await expect(page.getByRole('dialog', { name: 'Move' })).toBeHidden()
  await more(page, 'Deadline…')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('dialog', { name: 'Deadline' })).toBeHidden()
  await expect(selecting(page)).toBeVisible()
  await expect(row(page, title)).toHaveAttribute('aria-pressed', 'true')
})

test('in selection mode the whole row selects, the checkbox too, and nothing ticks', async ({ page, request }) => {
  const title = unique('bulk tap')
  await insert(request, { title })
  await page.goto('/inbox')
  const box = (await row(page, title).boundingBox())!
  expect(box.height).toBeGreaterThanOrEqual(44)
  await select(page)
  const check = page.locator('.drag-row', { hasText: title }).locator('[role=checkbox]')
  const c = (await check.boundingBox())!
  await page.mouse.click(c.x + c.width / 2, c.y + c.height / 2)
  await expect(row(page, title)).toHaveAttribute('aria-pressed', 'true')
  await expect(check).toHaveAttribute('aria-checked', 'false')
})
