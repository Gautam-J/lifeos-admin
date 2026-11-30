import { expect, test, type Page } from '@playwright/test'
import { addDays, MONTHS, todayIST, upcomingGroup, WEEKDAYS } from '../web/src/dates'
import { insert, istDay, unique } from './helpers'

const row = (page: Page, title: string) => page.locator('main button[data-todo]', { hasText: title })
const card = (page: Page) => page.locator('[data-card]')
const repeatLine = (page: Page) => card(page).getByRole('button', { name: /^Repeat every/ })
// The region of Upcoming that holds a date.
function region(page: Page, date: string) {
  const g = upcomingGroup(date, todayIST(new Date()))
  return page.getByRole('region', { name: g.kind === 'day' ? `${g.num} ${g.label}` : g.label, exact: true })
}
const dm = (d: string) => `${Number(d.slice(8))} ${MONTHS[Number(d.slice(5, 7)) - 1]}`

async function lineMenu(page: Page, item: string) {
  await repeatLine(page).click()
  await page.getByRole('menuitem', { name: item }).click()
}

test('make a to-do repeat, pause, resume, copy early and stop it', async ({ page, request }) => {
  const [title, other] = [unique('repeat me'), unique('stays in the inbox')]
  for (const t of [title, other]) await insert(request, { title: t })
  const today = todayIST(new Date())
  const days = (3 - WEEKDAYS.indexOf(istDay(0).weekday) + 7) % 7 || 7 // the coming Wednesday
  const wed = addDays(today, days)
  const day = istDay(days)

  await page.goto('/inbox')
  await row(page, title).click()
  await card(page).getByRole('button', { name: 'Repeat' }).click()
  const sheet = page.getByRole('dialog', { name: 'Repeat' })
  await expect(sheet.getByRole('button', { name: 'Every week' })).toBeVisible()
  // On: Wednesday only (the default is today's weekday).
  await sheet.getByRole('button', { name: `On ${istDay(0).weekday}` }).click()
  await sheet.getByRole('button', { name: 'On Wednesday' }).click()
  if (istDay(0).weekday !== 'Wednesday') await sheet.getByRole('button', { name: `On ${istDay(0).weekday}` }).click()
  await expect(sheet.getByRole('button', { name: 'On Wednesday' })).toHaveAttribute('aria-pressed', 'true')
  await sheet.getByRole('button', { name: 'Back' }).click()
  await expect(sheet.getByRole('button', { name: 'On Wednesday' })).toBeVisible()
  // Next: the coming Wednesday; a pick goes back to the rule.
  await sheet.getByRole('button', { name: /^Next/ }).click()
  await sheet.getByRole('button', { name: `${day.weekday} ${day.num} ${day.month}`, exact: true }).click()
  await sheet.getByRole('button', { name: 'Add Reminder' }).click()
  await sheet.getByRole('listbox', { name: 'Hour' }).getByRole('option', { name: '09' }).click()
  await sheet.getByRole('listbox', { name: 'Minute' }).getByRole('option', { name: '00' }).click()
  await sheet.getByRole('button', { name: 'Set' }).click()
  await expect(sheet.getByRole('button', { name: 'Reminder 09:00, change' })).toBeVisible()
  await sheet.getByRole('button', { name: 'Save' }).click()
  await expect(sheet).toBeHidden()
  await expect(card(page)).toHaveCount(0) // the to-do became the template: its card closes
  await expect(row(page, title)).toHaveCount(0) // and it leaves the Inbox
  await row(page, other).click() // the screen still takes taps
  await expect(card(page)).toBeVisible()
  await page.keyboard.press('Escape')

  // Upcoming: the projection under that Wednesday, with the blue ↻ and the bell.
  await page.goto('/upcoming')
  const projected = region(page, wed).locator('button[data-todo]', { hasText: title }).filter({ hasText: 'Repeating' })
  await expect(projected).toContainText('Repeating')
  await expect(projected).toContainText('reminder')
  await projected.click()
  await expect(repeatLine(page)).toHaveText(`Repeat every week on Wednesday – ${dm(wed)}, ${dm(addDays(wed, 7))}, ${dm(addDays(wed, 14))}, …`)
  await expect(card(page).getByRole('toolbar').getByRole('button')).toHaveText(['Move']) // the bar holds Move only

  // Esc closes the menu first, then the card.
  await repeatLine(page).click()
  await page.keyboard.press('Escape')
  await expect(page.getByRole('menu')).toHaveCount(0)
  await expect(card(page)).toBeVisible()

  // Pause: it moves to Paused, last; Resume: back under its day.
  await lineMenu(page, 'Pause')
  await page.keyboard.press('Escape')
  const paused = page.getByRole('region', { name: 'Paused', exact: true })
  await expect(paused.locator('button[data-todo]', { hasText: title })).toBeVisible()
  await expect(page.locator('main section[aria-label]').last()).toHaveAttribute('aria-label', 'Paused')
  await paused.locator('button[data-todo]', { hasText: title }).click()
  await lineMenu(page, 'Resume')
  await page.keyboard.press('Escape')
  await expect(projected).toBeVisible()
  await expect(paused).toHaveCount(0)

  // Create Next Copy: the copy (grey ↻) under that day, the template a week on.
  await projected.click()
  await lineMenu(page, 'Create Next Copy')
  await page.keyboard.press('Escape')
  const copy = region(page, wed).locator('button[data-todo]', { hasText: title }).filter({ hasText: 'repeat copy' })
  await expect(copy).toBeVisible()
  await expect(projected).toHaveCount(0)
  await expect(region(page, addDays(wed, 7)).locator('button[data-todo]', { hasText: title }).filter({ hasText: 'Repeating' })).toBeVisible()

  // The copy's line opens the template (F24: before Stop).
  await copy.click()
  await card(page).getByRole('link', { name: 'Repeats every week on Wednesday' }).click()
  await expect(page).toHaveURL(/\/t\/\d+$/)
  await expect(repeatLine(page)).toContainText(`Repeat every week on Wednesday – ${dm(addDays(wed, 7))}`)

  // Stop asks first; the template goes, the copy stays.
  await lineMenu(page, 'Stop')
  const confirm = page.getByRole('dialog', { name: 'Stop Repeating' })
  await confirm.getByRole('button', { name: 'Stop' }).click()
  await expect(confirm).toBeHidden()
  await page.goto('/upcoming')
  await expect(copy).toBeVisible()
  await expect(page.locator('main button[data-todo]', { hasText: title }).filter({ hasText: 'Repeating' })).toHaveCount(0)
})

test('the seeded template shows in Upcoming and is not selectable', async ({ page }) => {
  await page.goto('/upcoming')
  const bins = row(page, 'Take out the bins')
  await expect(bins).toContainText('Repeating')
  await page.getByRole('button', { name: 'More' }).click()
  await page.getByRole('menuitem', { name: 'Select' }).click()
  await bins.click()
  await expect(bins).not.toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByRole('toolbar')).toBeHidden()
})
