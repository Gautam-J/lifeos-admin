import { describe, expect, it } from 'vitest'
import html from '../index.html?raw'
import manifest from '../public/manifest.webmanifest?raw'

const sources = import.meta.glob<string>(['./**/*.{ts,tsx}', '!./**/*.test.*'], { query: '?raw', import: 'default', eager: true })

describe('palette', () => {
  it('has no hex colour outside styles.css', () => {
    const found = Object.entries(sources).flatMap(([file, text]) => (text.match(/#[0-9a-fA-F]{3,8}(?![0-9a-fA-F])/g) ?? []).map((m) => `${file}: ${m}`))
    expect(found).toEqual([])
  })

  it('paints the browser chrome and the install splash with bg0', () => {
    expect(html).toContain('#1d2021')
    expect(manifest).toContain('#1d2021')
  })
})
