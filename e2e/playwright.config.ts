import { defineConfig, devices } from '@playwright/test'
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

// The server (e2e/server, `make e2e-server`) writes its token here.
const tokenFile = join(__dirname, '.token')
if (!existsSync(tokenFile)) throw new Error('e2e/.token is missing: start the dev server with `make e2e-server`')
const token = readFileSync(tokenFile, 'utf8').trim()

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
    trace: 'retain-on-failure',
  },
})
