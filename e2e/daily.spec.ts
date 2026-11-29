import { expect, test, type Page } from '@playwright/test'
import { insert, istDay, unique } from './helpers'

// A change shows on the screen before the network answers: the actions wait
// 1 s, and the screen must have changed well before that.
const FAST = 100
const NETWORK = 1000

const list = (page: Page, name: string) => page.getByRole('link', { name: new RegExp(`^${name}`) }).click()
const checkbox = (page: Page, title: string) => page.getByRole('checkbox', { name: title })

test('quick add to Inbox and Today', async ({ page }) => {
  for (const name of ['Today', 'Inbox']) {
    const title = unique(`buy milk in ${name}`)
    await page.goto('/')
    await list(page, name)
    await expect(page.getByRole('heading', { name })).toBeVisible()
    await page.getByRole('button', { name: 'New To-Do' }).click()
    await page.getByLabel('Title').fill(title)
    await page.keyboard.press('Enter')
    await expect(checkbox(page, title)).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByLabel('Title')).toBeHidden()
    await expect(checkbox(page, title)).toBeVisible()

    await page.reload()
    await expect(checkbox(page, title)).toBeVisible()
    await page.goto('/' + name.toLowerCase())
    await expect(checkbox(page, title)).toBeVisible()
  }
})

test('edit a to-do', async ({ page, request }) => {
  const title = unique('edit me')
  await insert(request, { title })
  const tomorrow = istDay(1)
  const deadline = istDay(3)

  let inflight = 0
  await page.route('**/api/todos/*/actions', async (route) => {
    await new Promise((r) => setTimeout(r, NETWORK))
    await route.continue()
  })
  page.on('request', (r) => r.url().endsWith('/actions') && inflight++)
  page.on('requestfinished', (r) => r.url().endsWith('/actions') && inflight--)
  page.on('requestfailed', (r) => r.url().endsWith('/actions') && inflight--)

  await page.goto('/inbox')
  // Not by role: while a sheet opens or closes, the card is hidden from the role tree.
  const card = page.locator(`[data-card][aria-label="To-do: ${title}"]`)
  const open = async () => {
    await page.getByRole('button', { name: title }).click()
    await expect(card).toBeVisible()
  }

  // Notes: Esc closes the card and saves them; the row shows the notes icon.
  await open()
  await card.getByLabel('Notes').fill('three points')
  await page.keyboard.press('Escape')
  await expect(page.getByRole('button', { name: title })).toContainText('notes', { timeout: FAST })

  // Reminder 05:00 tomorrow: the day first, then the time.
  await open()
  await card.getByRole('button', { name: 'When', exact: true }).click()
  const when = page.getByRole('dialog', { name: 'When?' })
  await when.getByRole('button', { name: `${tomorrow.weekday} ${tomorrow.num} ${tomorrow.month}`, exact: true }).click()
  await expect(card.getByLabel('When: Tomorrow', { exact: true })).toBeVisible({ timeout: FAST })
  await card.getByRole('button', { name: 'When: Tomorrow' }).click()
  await when.getByRole('button', { name: 'Add Reminder' }).click()
  await when.getByRole('listbox', { name: 'Hour' }).getByRole('option', { name: '05' }).click()
  await when.getByRole('listbox', { name: 'Minute' }).getByRole('option', { name: '00' }).click()
  await when.getByRole('button', { name: 'Set' }).click()
  await expect(when.getByRole('button', { name: 'Reminder 05:00, change' })).toBeVisible({ timeout: FAST })
  await when.getByRole('button', { name: 'Close' }).click()
  await expect(card.getByLabel('When: Tomorrow, reminder 05:00', { exact: true })).toBeVisible({ timeout: FAST })

  // Deadline in 3 days (a weekday name within the week).
  await card.getByRole('button', { name: 'Deadline', exact: true }).click()
  await page
    .getByRole('dialog', { name: 'Deadline' })
    .getByRole('button', { name: `${deadline.weekday} ${deadline.num} ${deadline.month}`, exact: true })
    .click()
  await expect(card.getByLabel(`Deadline ${deadline.weekday.slice(0, 3)}`, { exact: true })).toBeVisible({ timeout: FAST })

  // Move to a project: the sheet shows the new place at once.
  await card.getByRole('button', { name: 'Move' }).click()
  await page.getByRole('dialog', { name: 'Move' }).getByRole('button', { name: 'Garden' }).click()
  await card.getByRole('button', { name: 'Move' }).click()
  await expect(page.getByRole('dialog', { name: 'Move' }).getByRole('button', { name: 'Garden' })).toHaveAttribute('aria-pressed', 'true', {
    timeout: FAST,
  })
  await page.getByRole('dialog', { name: 'Move' }).getByRole('button', { name: 'Close' }).click()

  // Trash: the row goes and the bar shows at once.
  await card.getByRole('button', { name: 'Trash' }).click()
  await expect(page.getByText('Moved to Trash')).toBeVisible({ timeout: FAST })
  await expect(page.getByRole('button', { name: title })).toBeHidden({ timeout: FAST })

  // Once the server has answered every action, a reload finds it in Trash.
  await expect.poll(() => inflight, { timeout: 10_000 }).toBe(0)
  await page.unroute('**/api/todos/*/actions')
  await page.goto('/trash')
  const row = page.locator('button[data-todo]', { hasText: title })
  await expect(row).toContainText('notes')
  await expect(row).toContainText('reminder')
  await expect(row).toContainText('deadline')
  await page.goto('/inbox')
  await expect(page.getByRole('button', { name: 'Call the plumber' })).toBeVisible()
  await expect(page.getByRole('button', { name: title })).toBeHidden()
})

for (const [name, todo] of [
  ['Inbox', {}],
  ['Today', { list: 'anytime', start_days: 0 }],
] as const) {
  test(`tick in ${name}`, async ({ page, request }) => {
    const title = unique(`tick in ${name}`)
    await insert(request, { title, ...todo })
    await page.goto('/' + name.toLowerCase())
    await checkbox(page, title).click()
    await expect(checkbox(page, title)).toHaveAttribute('aria-checked', 'true')
    await expect(page.getByText(title, { exact: true })).toHaveCSS('text-decoration-line', 'line-through')

    // Leave and come back: it is in the Logbook, not in the list.
    await page.getByRole('link', { name: 'Back' }).click()
    await list(page, name)
    await expect(checkbox(page, title)).toBeHidden()
    await page.getByRole('link', { name: 'Back' }).click()
    await list(page, 'Logbook')
    await expect(checkbox(page, title)).toHaveAttribute('aria-checked', 'true')
  })
}

test('cancel from the card', async ({ page, request }) => {
  const title = unique('cancel me')
  await insert(request, { title })
  await page.goto('/inbox')
  await page.getByRole('button', { name: title }).click()
  await page.getByRole('button', { name: 'Cancel to-do' }).click()
  await expect(checkbox(page, `${title}, canceled`)).toHaveAttribute('aria-checked', 'mixed')
  await page.keyboard.press('Escape')
  await page.getByRole('link', { name: 'Back' }).click()
  await list(page, 'Logbook')
  await expect(checkbox(page, `${title}, canceled`)).toHaveAttribute('aria-checked', 'mixed')
})

test('upcoming', async ({ page, request }) => {
  const reminded = unique('reminder tomorrow')
  const due = unique('deadline in 3 days')
  await insert(request, { title: reminded, list: 'anytime', start_days: 1, remind: '09:00' })
  await insert(request, { title: due, list: 'anytime', due_days: 3 })
  await page.goto('/upcoming')
  const tomorrow = istDay(1)
  const later = istDay(3)
  await expect(page.getByRole('region', { name: `${tomorrow.num} Tomorrow`, exact: true }).getByRole('checkbox', { name: reminded })).toBeVisible()
  await expect(page.getByRole('region', { name: `${later.num} ${later.weekday}`, exact: true }).getByRole('checkbox', { name: due })).toBeVisible()
})

test('live change', async ({ page, request }) => {
  const title = unique('from another writer')
  // The stream answers once it is subscribed: a change after that reaches the page.
  const stream = page.waitForResponse('**/api/events')
  await page.goto('/inbox')
  await stream
  await expect(checkbox(page, 'Call the plumber')).toBeVisible()
  await insert(request, { title })
  await expect(checkbox(page, title)).toBeVisible({ timeout: 2000 })
})
