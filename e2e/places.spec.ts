import { expect, test, type Page } from '@playwright/test'
import { unique } from './helpers'

// Home's + and its menu.
async function newPlace(page: Page, kind: 'Area' | 'Project', name: string, area?: string) {
  await page.goto('/')
  await page.getByRole('button', { name: 'New', exact: true }).click()
  await page.getByRole('dialog', { name: 'New' }).getByRole('button', { name: new RegExp(`^New ${kind}`) }).click()
  const sheet = page.getByRole('dialog', { name: `New ${kind}` })
  await expect(sheet.getByLabel('Name')).toBeFocused()
  await sheet.getByLabel('Name').fill(name)
  if (area) await sheet.getByRole('button', { name: area }).click()
  await sheet.getByRole('button', { name: 'Create' }).click()
  await expect(page.getByRole('heading', { name })).toBeVisible()
}

async function menu(page: Page, item: string) {
  await page.getByRole('button', { name: 'More' }).click()
  await page.getByRole('menuitem', { name: item }).click()
}

test('create, rename, complete and delete an area and a project', async ({ page }) => {
  const area = unique('🌱 Garden Two')
  await newPlace(page, 'Area', area)
  await page.goto('/')
  await expect(page.locator('section[aria-label]').last()).toHaveAttribute('aria-label', area)

  // Rename: the title becomes a field at once.
  await page.getByRole('link', { name: area }).click()
  const renamed = unique('🌱 Yard')
  await menu(page, 'Rename')
  await expect(page.getByLabel('Name')).toBeFocused()
  await page.getByLabel('Name').fill(renamed)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { name: renamed })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('heading', { name: renamed })).toBeVisible()

  const fence = unique('Fence')
  await newPlace(page, 'Project', fence, renamed)
  await page.goto('/')
  await expect(page.locator(`section[aria-label="${renamed}"]`).getByRole('link', { name: fence })).toBeVisible()

  // A to-do in the project, then Complete Project.
  await page.getByRole('link', { name: fence }).click()
  const todo = unique('build it')
  await page.getByRole('button', { name: 'New To-Do' }).click()
  await page.getByLabel('Title').fill(todo)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('checkbox', { name: todo })).toBeVisible()
  await menu(page, 'Complete Project')
  const confirm = page.getByRole('dialog', { name: 'Complete Project' })
  await expect(confirm).toContainText('Complete the project and its 1 open to-do?')
  await confirm.getByRole('button', { name: 'Complete' }).click()
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByRole('link', { name: fence })).toHaveCount(0)
  await page.goto('/logbook')
  await expect(page.locator('button[data-todo]', { hasText: todo })).toContainText(fence)

  // The area now holds only a done project: it can go.
  await page.goto('/')
  await page.getByRole('link', { name: renamed }).click()
  await menu(page, 'Delete Area')
  await page.getByRole('dialog', { name: 'Delete Area' }).getByRole('button', { name: 'Delete' }).click()
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByRole('link', { name: renamed })).toHaveCount(0)
  await page.goto('/inbox')
  await page.locator('button[data-todo]', { hasText: 'Buy stamps' }).click()
  await page.locator('[data-card][aria-label="To-do: Buy stamps"]').getByRole('button', { name: 'Move' }).click()
  const move = page.getByRole('dialog', { name: 'Move' })
  await expect(move.getByRole('button', { name: '💼 Work' })).toBeVisible()
  await expect(move.getByRole('button', { name: renamed })).toHaveCount(0)
})

test('an area with a project is not deleted', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('link', { name: '🛒 Errands' }).click()
  await menu(page, 'Delete Area')
  await page.getByRole('dialog', { name: 'Delete Area' }).getByRole('button', { name: 'Delete' }).click()
  await expect(page.getByText(/2 active projects/)).toBeVisible()
  await expect(page.getByRole('heading', { name: '🛒 Errands' })).toBeVisible()
  await page.goto('/')
  await expect(page.getByRole('link', { name: '🛒 Errands' })).toBeVisible()
})

test('Move… puts a project in another area', async ({ page }) => {
  const p = unique('Shelf')
  await newPlace(page, 'Project', p)
  await menu(page, 'Move…')
  await page.getByRole('dialog', { name: 'Move' }).getByRole('button', { name: '💼 Work' }).click()
  await page.goto('/')
  await expect(page.locator('section[aria-label="💼 Work"]').getByRole('link', { name: p })).toBeVisible()
})

test('a refused new area shows the server\'s reason', async ({ page }) => {
  await page.route('**/api/areas', (r) =>
    r.fulfill({ status: 400, contentType: 'application/json', body: '{"error":"invalid: area 9 does not exist"}' }),
  )
  await page.goto('/')
  await page.getByRole('button', { name: 'New', exact: true }).click()
  await page.getByRole('dialog', { name: 'New' }).getByRole('button', { name: /^New Area/ }).click()
  const sheet = page.getByRole('dialog', { name: 'New Area' })
  await sheet.getByLabel('Name').fill('x')
  await sheet.getByRole('button', { name: 'Create' }).click()
  await expect(page.getByText('invalid: area 9 does not exist')).toBeVisible()
})

test.describe('at desktop width', () => {
  test.use({ viewport: { width: 1280, height: 800 }, isMobile: false, hasTouch: false })

  test('+ New at the foot of the sidebar creates an area and a project', async ({ page }) => {
    const area = unique('🏢 Office')
    const project = unique('Desk')
    await newPlace(page, 'Area', area)
    await newPlace(page, 'Project', project, area)
    await expect(page.locator(`aside section[aria-label="${area}"]`).getByRole('link', { name: project })).toBeVisible()
  })
})
