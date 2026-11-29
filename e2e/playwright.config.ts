import { defineConfig, devices } from '@playwright/test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

// The server (e2e/server, `make e2e-server`) writes its token here.
const token = readFileSync(join(__dirname, '.token'), 'utf8').trim()

export default defineConfig({
  testDir: '.',
  testMatch: '*.spec.ts',
  // One test at a time: the Pi is small, and all tests share one database.
  workers: 1,
  fullyParallel: false,
  reporter: [['list']],
  use: {
    ...devices['iPhone 15'],
    // Only Chromium is installed; the Home Screen app has no browser bars, so the full screen.
    defaultBrowserType: 'chromium',
    viewport: { width: 393, height: 852 },
    baseURL: 'http://127.0.0.1:8601',
    extraHTTPHeaders: { 'Cf-Access-Jwt-Assertion': token },
  },
})
