import type { Locator, Page } from '@playwright/test'

type Point = { x: number; y: number }
const center = async (l: Locator): Promise<Point> => {
  const b = (await l.boundingBox())!
  return { x: b.x + b.width / 2, y: b.y + b.height / 2 }
}

// Playwright's touchscreen only taps, so a finger is CDP touch events.
async function finger(page: Page, moves: (touch: (type: string, p?: Point) => Promise<void>) => Promise<void>) {
  const cdp = await page.context().newCDPSession(page)
  await moves(async (type, p) => {
    await cdp.send('Input.dispatchTouchEvent', { type, touchPoints: p ? [p] : [] })
  })
  await cdp.detach()
}

// A long press on from, then a slow move onto to and a lift, as on the iPhone.
export async function longPressDrag(page: Page, from: Locator, to: Locator) {
  const [a, b] = [await center(from), await center(to)]
  await finger(page, async (touch) => {
    await touch('touchStart', a)
    await page.waitForTimeout(400)
    for (let i = 1; i <= 10; i++) {
      await touch('touchMove', { x: a.x + ((b.x - a.x) * i) / 10, y: a.y + ((b.y - a.y) * i) / 10 })
      await page.waitForTimeout(20)
    }
    await touch('touchEnd')
  })
}

// A quick flick up from the middle of from by dy pixels, with no pause: a scroll.
export async function swipeUp(page: Page, from: Locator, dy: number) {
  const a = await center(from)
  await finger(page, async (touch) => {
    await touch('touchStart', a)
    for (let i = 1; i <= 5; i++) await touch('touchMove', { x: a.x, y: a.y - (dy * i) / 5 })
    await touch('touchEnd')
  })
}

// A mouse drag of from onto to, past the 5 px that start a drag.
export async function mouseDrag(page: Page, from: Locator, to: Locator) {
  const [a, b] = [await center(from), await center(to)]
  await page.mouse.move(a.x, a.y)
  await page.mouse.down()
  await page.mouse.move(a.x, a.y - 10, { steps: 2 })
  await page.mouse.move(b.x, b.y, { steps: 10 })
  await page.mouse.up()
}
