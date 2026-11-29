import { expect, test, type Route } from '@playwright/test'
import { insert, unique } from './helpers'

// Each way the server can refuse: the connection drops, or it answers 500.
const refusals = {
  'a dropped connection': (route: Route) => route.abort(),
  'a 500': (route: Route) => route.fulfill({ status: 500, contentType: 'application/json', body: '{"error":"internal error"}' }),
}

for (const [name, refuse] of Object.entries(refusals)) {
  test(`a refused tick goes back and says so: ${name}`, async ({ page, request }) => {
    const title = unique('refused tick')
    await insert(request, { title })
    // The refusal comes after a pause, so the tick can be seen first.
    await page.route('**/api/todos/*/actions', async (route) => {
      await new Promise((r) => setTimeout(r, 500))
      await refuse(route)
    })
    await page.goto('/inbox')
    const box = page.getByRole('checkbox', { name: title })
    await box.click()
    await expect(box).toHaveAttribute('aria-checked', 'true', { timeout: 400 })
    await expect(box).toHaveAttribute('aria-checked', 'false')
    await expect(page.getByText("Couldn't save. Try again.")).toBeVisible()
  })
}
