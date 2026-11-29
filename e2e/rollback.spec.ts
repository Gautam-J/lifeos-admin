import { expect, test } from '@playwright/test'
import { insert, unique } from './helpers'

test('a refused tick goes back and says so', async ({ page, request }) => {
  const title = unique('refused tick')
  await insert(request, { title })
  // The refusal comes after a pause, so the tick can be seen first.
  await page.route('**/api/todos/*/actions', async (route) => {
    await new Promise((r) => setTimeout(r, 500))
    await route.abort()
  })
  await page.goto('/inbox')
  const box = page.getByRole('checkbox', { name: title })
  await box.click()
  await expect(box).toHaveAttribute('aria-checked', 'true', { timeout: 400 })
  await expect(box).toHaveAttribute('aria-checked', 'false')
  await expect(page.getByText("Couldn't save. Try again.")).toBeVisible()
})
