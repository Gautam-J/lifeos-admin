import type { APIRequestContext, Page } from '@playwright/test'

// A title that no other test or run uses.
const run = Date.now().toString(36)
let n = 0
export const unique = (name: string) => `${name} ${run}-${++n}`

export const WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
export const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

// The day `days` after today in Asia/Kolkata, never the machine's date.
export function istDay(days = 0) {
  const d = new Date(Date.now() + 5.5 * 3600e3 + days * 86400e3)
  return { weekday: WEEKDAYS[d.getUTCDay()], num: d.getUTCDate(), month: MONTHS[d.getUTCMonth()] }
}

// Adds a to-do the way another writer would (the helper of e2e/server).
export async function insert(
  request: APIRequestContext,
  todo: { title: string; list?: string; start_days?: number; due_days?: number; remind?: string },
) {
  const r = await request.post('/e2e/insert', { data: todo })
  if (r.status() !== 201) throw new Error(`insert: ${r.status()} ${await r.text()}`)
}

// Resolves once a drop's order is saved.
export const saved = (page: Page) => page.waitForResponse((r) => r.url().endsWith('/api/reorder') && r.status() === 204)
