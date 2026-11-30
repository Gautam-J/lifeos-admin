import { expect, test } from '@playwright/test'

// Chromium cannot show the iOS keyboard; these guard the focus that the keyboard follows.
test('Quick Find focuses the search field', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('link', { name: 'Quick Find' }).click()
  await expect(page.getByRole('searchbox', { name: 'Quick Find' })).toBeFocused()
})

test('Home + → New To-Do focuses the new to-do title', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'New', exact: true }).click()
  await page.getByRole('dialog', { name: 'New' }).getByRole('button', { name: /^New To-Do/ }).click()
  await expect(page.getByLabel('Title')).toBeFocused()
})
