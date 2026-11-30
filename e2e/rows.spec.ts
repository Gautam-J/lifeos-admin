import { expect, test, type Page } from '@playwright/test'
import { insert, unique } from './helpers'

const row = (page: Page, title: string) => page.locator('button[data-todo]', { hasText: title })

test('a row names its project, except on the project page', async ({ page }) => {
  await page.goto('/today')
  await expect(row(page, 'Draft the agenda')).toContainText('Launch site')
  await page.goto('/')
  await page.getByRole('link', { name: 'Launch site' }).click()
  await expect(page.getByRole('heading', { name: 'Launch site' })).toBeVisible()
  await expect(row(page, 'Draft the agenda')).toBeVisible()
  await expect(row(page, 'Draft the agenda')).not.toContainText('Launch site')
})

test('a deadline in 2 days says 2d left', async ({ page, request }) => {
  const title = unique('due in 2 days')
  await insert(request, { title, list: 'anytime', due_days: 2 })
  await page.goto('/upcoming')
  await expect(row(page, title)).toContainText('2d left')
})

test('a to-do also in Today has a star, except in Today', async ({ page }) => {
  await page.goto('/anytime')
  await expect(row(page, 'Pay electricity bill').locator('[data-today]')).toBeVisible()
  await page.goto('/today')
  await expect(row(page, 'Pay electricity bill')).toBeVisible()
  await expect(row(page, 'Pay electricity bill').locator('[data-today]')).toHaveCount(0)
})

test('a Someday box is dashed', async ({ page }) => {
  await page.goto('/someday')
  const box = page.getByRole('checkbox', { name: 'Learn the guitar' }).locator('[data-someday]')
  await expect(box).toHaveCSS('border-top-style', 'dashed')
})
