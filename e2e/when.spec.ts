import { expect, test, type Page } from '@playwright/test'
import { insert, istDay, unique } from './helpers'

const open = async (page: Page, title: string) => {
  await page.getByRole('button', { name: title }).click()
  const card = page.locator(`[data-card][aria-label="To-do: ${title}"]`)
  await expect(card).toBeVisible()
  await card.getByRole('button', { name: /^When/ }).click()
  return card
}
const answered = (page: Page, type: string) => page.waitForResponse((r) => r.url().endsWith('/actions') && r.request().postDataJSON()?.type === type)

test('a day keeps the sheet open', async ({ page, request }) => {
  const title = unique('when stays')
  await insert(request, { title })
  const tomorrow = istDay(1)
  await page.goto('/inbox')
  const card = await open(page, title)
  const when = page.getByRole('dialog', { name: 'When?' })
  const day = when.getByRole('button', { name: `${tomorrow.weekday} ${tomorrow.num} ${tomorrow.month}`, exact: true })
  await day.click()
  await expect(when).toBeVisible()
  await expect(day).toHaveAttribute('aria-pressed', 'true')

  await when.getByRole('button', { name: 'Add Reminder' }).click()
  await when.getByRole('listbox', { name: 'Hour' }).getByRole('option', { name: '09' }).click()
  await when.getByRole('listbox', { name: 'Minute' }).getByRole('option', { name: '00' }).click()
  const set = answered(page, 'remind')
  await when.getByRole('button', { name: 'Set' }).click()
  await set
  await when.getByRole('button', { name: 'Close' }).click()
  await expect(when).toBeHidden()
  await expect(card.getByLabel('When: Tomorrow, reminder 09:00', { exact: true })).toBeVisible()

  await page.goto('/upcoming') // scheduled, it left the Inbox
  await page.reload()
  await page.getByRole('button', { name: title }).click()
  await expect(page.getByLabel('When: Tomorrow, reminder 09:00', { exact: true })).toBeVisible()
})

test('Someday closes the sheet', async ({ page, request }) => {
  const title = unique('when someday')
  await insert(request, { title })
  await page.goto('/inbox')
  const card = await open(page, title)
  await page.getByRole('dialog', { name: 'When?' }).getByRole('button', { name: 'Someday' }).click()
  await expect(page.getByRole('dialog', { name: 'When?' })).toBeHidden()
  await expect(card.getByLabel('When: Someday', { exact: true })).toBeVisible()
})
