import { describe, expect, it } from 'vitest'
import fixture from '../../testdata/actions.json'
import { applyAction } from './actions'
import type { Action, Todo } from './types'

type Case = { name: string; now: string; before: Todo; action: Action; after?: Todo; error?: boolean }

const instant = (s: string | null) => (s === null ? null : Date.parse(s))
// Instants are compared as numbers, never as strings.
const norm = (t: Todo) => ({ ...t, remind_at: instant(t.remind_at), done_at: instant(t.done_at), created_at: instant(t.created_at) })

describe('applyAction fixture', () => {
  for (const c of fixture as unknown as Case[]) {
    it(c.name, () => {
      const now = new Date(c.now)
      const before = structuredClone(c.before)
      if (c.error) {
        expect(() => applyAction(c.before, c.action, now)).toThrow()
      } else {
        expect(norm(applyAction(c.before, c.action, now))).toEqual(norm(c.after!))
      }
      expect(c.before).toEqual(before) // the input is never mutated, errors included
    })
  }
})
