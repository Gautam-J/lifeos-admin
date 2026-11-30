import { expect, test } from '@playwright/test'
import { insert, unique } from './helpers'

// Area names carry their emoji (as on live): it shows once, never again from the emoji column.
test('Home shows the area once', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('a[href^="/area/"]', { hasText: 'Errands' })).toHaveText('🛒 Errands')
})

test('the area page heading shows it once', async ({ page }) => {
  await page.goto('/')
  await page.locator('a[href^="/area/"]', { hasText: 'Errands' }).click()
  await expect(page.getByRole('heading', { name: '🛒 Errands', exact: true })).toBeVisible()
})

test('the Move sheet shows it once', async ({ page, request }) => {
  const title = unique('move emoji')
  await insert(request, { title })
  await page.goto('/inbox')
  await page.getByRole('button', { name: title }).click()
  await page.getByRole('button', { name: 'Move' }).click()
  const row = page.getByRole('dialog', { name: 'Move' }).getByRole('button', { name: 'Errands' })
  await expect(row).toHaveText('🛒 Errands')
})
