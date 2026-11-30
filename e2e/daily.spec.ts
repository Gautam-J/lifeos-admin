import { expect, test, type Page } from '@playwright/test'
import { addDays, dateBadge, longDate, todayIST, upcomingGroup } from '../web/src/dates'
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
    await expect(page.locator('section[aria-label="New To-Do"]')).toBeHidden()
    await expect(checkbox(page, title)).toBeVisible()
    await expect(page.getByRole('button', { name: 'New To-Do' })).toBeVisible()

    await page.reload()
    await expect(checkbox(page, title)).toBeVisible()
    await page.goto('/' + name.toLowerCase())
    await expect(checkbox(page, title)).toBeVisible()
  }
})

test('edit a to-do', async ({ page, request }) => {
  const title = unique('edit me')
  // In Upcoming, whose rows show their area: that is where a Move shows on the row.
  await insert(request, { title, list: 'anytime', start_days: 5 })
  const tomorrow = istDay(1)
  const deadline = istDay(3)
  const today = todayIST(new Date())

  let delay = NETWORK
  await page.route('**/api/todos/*/actions', async (route) => {
    await new Promise((r) => setTimeout(r, delay))
    await route.continue()
  })
  const answered = (type: string) => page.waitForResponse((r) => r.url().endsWith('/actions') && r.request().postDataJSON()?.type === type)

  await page.goto('/upcoming')
  // Not by role: while a sheet opens or closes, the card is hidden from the role tree.
  const card = page.locator(`[data-card][aria-label="To-do: ${title}"]`)
  const row = page.locator('button[data-todo]', { hasText: title })
  const open = async () => {
    await row.click()
    await expect(card).toBeVisible()
  }

  // Notes: Esc closes the card and saves them; the row shows the notes icon.
  await open()
  await card.getByLabel('Notes').fill('three points')
  await page.keyboard.press('Escape')
  await expect(row).toContainText('notes', { timeout: FAST })

  // Reminder 05:00 tomorrow: the day first, then the time (the sheet stays open after the day).
  await open()
  await card.getByRole('button', { name: /^When/ }).click()
  const when = page.getByRole('dialog', { name: 'When?' })
  await when.getByRole('button', { name: `${tomorrow.weekday} ${tomorrow.num} ${tomorrow.month}`, exact: true }).click()
  await expect(card.getByLabel('When: Tomorrow', { exact: true })).toBeVisible({ timeout: FAST })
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
  await expect(card.getByLabel(`Deadline ${longDate(addDays(today, 3), today)}, 3 days left`, { exact: true })).toBeVisible({ timeout: FAST })

  // Move to project Garden. The card shows no project, so the card is
  // closed to see it on the row. Esc waits for the sheet to finish closing,
  // which takes time: the answer is held 2.5 s here so it still comes after.
  delay = 2500
  const moved = answered('move')
  await card.getByRole('button', { name: 'Move' }).click()
  await page.getByRole('dialog', { name: 'Move' }).getByRole('button', { name: 'Garden' }).click()
  await expect(page.getByRole('dialog', { name: 'Move' })).toBeHidden()
  await page.keyboard.press('Escape')
  await expect(row).toContainText('Garden', { timeout: FAST })
  delay = NETWORK

  // Trash: the row goes and the bar shows at once.
  const trashed = answered('trash')
  await open()
  await card.getByRole('button', { name: 'Trash' }).click()
  await expect(page.getByText('Moved to Trash')).toBeVisible({ timeout: FAST })
  await expect(row).toBeHidden({ timeout: FAST })

  // Once the server has answered the last actions, a reload finds it in Trash.
  await Promise.all([moved, trashed])
  await page.unroute('**/api/todos/*/actions')
  await page.goto('/trash')
  await expect(row).toContainText('notes')
  await expect(row).toContainText('reminder')
  await expect(row).toContainText('deadline')
  await page.goto('/upcoming')
  await expect(page.getByRole('heading', { name: 'Upcoming' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Water the plants' })).toBeVisible()
  await expect(row).toBeHidden()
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
    await expect(page.getByRole('heading', { name })).toBeVisible()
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
  // A day, the rest of the month or a month, a month, and Later (6 years on).
  const rows = [1, 10, 60, 6 * 365 + 2].map((days) => ({ days, title: unique(`in ${days} days`) }))
  for (const r of rows) await insert(request, { title: r.title, list: 'anytime', start_days: r.days })
  await page.goto('/upcoming')
  const tomorrow = istDay(1)
  const later = istDay(3)
  await expect(page.getByRole('region', { name: `${tomorrow.num} Tomorrow`, exact: true }).getByRole('checkbox', { name: reminded })).toBeVisible()
  await expect(page.getByRole('region', { name: `${later.num} ${later.weekday}`, exact: true }).getByRole('checkbox', { name: due })).toBeVisible()

  const today = todayIST(new Date())
  const groups = rows.map((r) => ({ ...r, date: addDays(today, r.days), group: upcomingGroup(addDays(today, r.days), today) }))
  for (const g of groups) {
    const heading = g.group.kind === 'day' ? `${g.group.num} ${g.group.label}` : g.group.label
    await expect(page.getByRole('region', { name: heading, exact: true }).getByRole('checkbox', { name: g.title })).toBeVisible()
  }
  // The groups in date order, and each row outside the day groups with its date badge.
  const shown = await page.locator('main section[aria-label]').evaluateAll((els) => els.map((e) => e.getAttribute('aria-label')))
  const at = groups.map((g) => shown.indexOf(g.group.kind === 'day' ? `${g.group.num} ${g.group.label}` : g.group.label))
  expect(at).toEqual([...at].sort((a, b) => a - b))
  for (const g of groups.slice(1)) {
    await expect(page.locator('button[data-todo]', { hasText: g.title })).toContainText(dateBadge(g.date, g.group.kind)!)
  }
  expect(groups[3].group.kind).toBe('later')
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

test('quick add stays on top', async ({ page }) => {
  const [first, second] = [unique('first'), unique('second')]
  await page.goto('/inbox')
  for (const title of [first, second]) {
    await page.getByRole('button', { name: 'New To-Do' }).click()
    await page.getByLabel('Title').fill(title)
    await page.keyboard.press('Enter')
    await expect(page.locator('section[aria-label="New To-Do"]')).toBeHidden()
  }
  const top = () => page.getByRole('checkbox').first()
  await expect(top()).toHaveAccessibleName(second)
  await page.reload()
  await expect(top()).toHaveAccessibleName(second)
  await expect(page.getByRole('checkbox').nth(1)).toHaveAccessibleName(first)
})
