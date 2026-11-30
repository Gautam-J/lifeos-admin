import { expect, test, type Locator, type Page } from '@playwright/test'
import { saved } from './helpers'
import { longPressDrag, mouseDrag } from './touch'

// Home's areas, and the projects of an area, as shown.
const areas = (page: Page) => page.locator('aside section').evaluateAll((els) => els.map((e) => e.getAttribute('aria-label')))
const projects = (area: Locator) => area.locator('a[href^="/project/"]').allTextContents()
const region = (page: Page, name: string) => page.getByRole('region', { name, exact: true })

test('an area drags above another, with its projects', async ({ page }) => {
  await page.goto('/')
  await expect.poll(() => areas(page)).toEqual(['🛒 Errands', '💼 Work'])

  const save = saved(page)
  await mouseDrag(page, region(page, '💼 Work').getByRole('link', { name: '💼 Work' }), region(page, '🛒 Errands').getByRole('link', { name: '🛒 Errands' }))
  await expect.poll(() => areas(page)).toEqual(['💼 Work', '🛒 Errands'])
  await expect(page).toHaveURL(/\/$/) // the drop does not open the area
  await save
  await page.reload()
  await expect.poll(() => areas(page)).toEqual(['💼 Work', '🛒 Errands'])
  expect(await projects(region(page, '💼 Work'))).toEqual(['Launch site'])
})

test('a project drags above its sibling in the same area', async ({ page }) => {
  await page.goto('/')
  const errands = region(page, '🛒 Errands')
  await expect.poll(() => projects(errands)).toEqual(['Compost', 'Garden'])

  const save = saved(page)
  await mouseDrag(page, errands.getByRole('link', { name: 'Garden' }), errands.getByRole('link', { name: 'Compost' }))
  await expect.poll(() => projects(errands)).toEqual(['Garden', 'Compost'])
  await expect(page).toHaveURL(/\/$/)
  await save
  await page.reload()
  await expect.poll(() => projects(errands)).toEqual(['Garden', 'Compost'])
})

test('a project does not drop into another area', async ({ page, request }) => {
  let reorders = 0
  page.on('request', (r) => r.url().endsWith('/api/reorder') && reorders++)
  await page.goto('/')
  const [errands, work] = [region(page, '🛒 Errands'), region(page, '💼 Work')]
  await expect(errands.getByRole('link', { name: 'Garden' })).toBeVisible()
  const before = await projects(errands)

  await mouseDrag(page, errands.getByRole('link', { name: 'Garden' }), work.getByRole('link', { name: 'Launch site' }))
  await expect(page).toHaveURL(/\/$/)
  await expect.poll(() => projects(errands)).toEqual(before) // it snaps back
  expect(await projects(work)).toEqual(['Launch site'])
  expect(reorders).toBe(0)
  const sidebar = await (await request.get('/api/sidebar')).json()
  const area = sidebar.areas.find((a: { projects: { name: string }[] }) => a.projects.some((p) => p.name === 'Garden'))
  expect(area.name).toBe('🛒 Errands')
})

test('a long press drags a project, and does not open it', async ({ page }) => {
  await page.goto('/')
  const errands = region(page, '🛒 Errands')
  await expect(errands.getByRole('link', { name: 'Garden' })).toBeVisible()
  const [first, second] = await projects(errands)

  const save = saved(page)
  await longPressDrag(page, errands.getByRole('link', { name: second }), errands.getByRole('link', { name: first }))
  await expect.poll(() => projects(errands)).toEqual([second, first])
  await expect(page).toHaveURL(/\/$/)
  await save
})
