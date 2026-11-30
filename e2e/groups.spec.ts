import { expect, test } from '@playwright/test'
import { unique } from './helpers'

test('Anytime groups the rows under their area, whose header opens it', async ({ page }) => {
  await page.goto('/anytime')
  const errands = page.getByRole('region', { name: '🛒 Errands', exact: true })
  await expect(errands.getByRole('heading', { name: '🛒 Errands' })).toBeVisible()
  const row = errands.locator('button[data-todo]', { hasText: 'Pay electricity bill' })
  await expect(row).toBeVisible()
  await expect(row).not.toContainText('Errands') // the header names it
  await errands.getByRole('link', { name: '🛒 Errands' }).click()
  await expect(page).toHaveURL(/\/area\/\d+$/)
  await expect(page.getByRole('heading', { name: '🛒 Errands', level: 1 })).toBeVisible()
})

test('Someday groups the rows under their area', async ({ page, request }) => {
  const title = unique('someday by area')
  const sidebar = await (await request.get('/api/sidebar')).json()
  const area = sidebar.areas.find((a: { name: string }) => a.name === '🛒 Errands')
  const created = await request.post('/api/todos', { data: { title, notes: '', target: { kind: 'someday' } } })
  const { todo } = await created.json()
  expect((await request.post(`/api/todos/${todo.id}/actions`, { data: { type: 'move', to: 'area', id: area.id } })).status()).toBe(200)

  await page.goto('/someday')
  const errands = page.getByRole('region', { name: '🛒 Errands', exact: true })
  await expect(errands.getByRole('link', { name: '🛒 Errands' })).toBeVisible()
  await expect(errands.locator('button[data-todo]', { hasText: title })).not.toContainText('Errands')
  // The unlinked to-do comes first, under no header.
  await expect(page.locator('main button[data-todo]').first()).toContainText('Learn the guitar')
})
