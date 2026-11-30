import { describe, expect, it } from 'vitest'
import type { Project, Sidebar } from './api'
import { placeOf } from './place'
import type { Todo } from './types'

const project = (id: number, name: string, area_id: number | null = null, status = 'active'): Project => ({ id, name, area_id, status })
const sb: Sidebar = {
  areas: [{ id: 1, name: '🛒 Errands', emoji: '🛒', projects: [project(10, 'Garden', 1)] }],
  projects: [project(30, 'Learn Spanish')],
  other_projects: [project(40, 'Old site', 1, 'done')],
  today: 0,
  inbox: 0,
}
const todo = (area_id: number | null, project_id: number | null) => ({ area_id, project_id }) as Todo

describe('placeOf', () => {
  it('names the project, else the area, else nothing', () => {
    expect(placeOf(todo(null, 10), sb)).toBe('Garden')
    expect(placeOf(todo(null, 30), sb)).toBe('Learn Spanish')
    expect(placeOf(todo(1, null), sb)).toBe('🛒 Errands')
    expect(placeOf(todo(null, 40), sb)).toBe('Old site')
    expect(placeOf(todo(null, null), sb)).toBeNull()
    expect(placeOf(todo(1, null), undefined)).toBeNull()
  })
})
