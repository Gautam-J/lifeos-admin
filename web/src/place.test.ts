import { describe, expect, it } from 'vitest'
import type { Project, Sidebar } from './api'
import { completeMessage, groupByPlace, placeOf } from './place'
import type { Todo } from './types'

const project = (id: number, name: string, area_id: number | null = null, status = 'active'): Project => ({ id, name, area_id, status, icon: null, icon_color: null })
const sb: Sidebar = {
  areas: [{ id: 1, name: '🛒 Errands', icon: null, icon_color: null, projects: [project(10, 'Garden', 1)] }],
  projects: [project(30, 'Learn Spanish')],
  other_projects: [project(40, 'Old site', 1, 'done')],
  today: 0,
  inbox: 0,
}
const todo = (area_id: number | null, project_id: number | null) => ({ area_id, project_id }) as Todo

describe('placeOf', () => {
  it('names the project, else the area, else nothing', () => {
    expect(placeOf(todo(null, 10), sb)).toMatchObject({ kind: 'project', name: 'Garden' })
    expect(placeOf(todo(null, 30), sb)).toMatchObject({ kind: 'project', name: 'Learn Spanish' })
    expect(placeOf(todo(1, null), sb)).toMatchObject({ kind: 'area', name: '🛒 Errands' })
    expect(placeOf(todo(null, 40), sb)).toMatchObject({ kind: 'project', name: 'Old site' })
    expect(placeOf(todo(null, null), sb)).toBeNull()
    expect(placeOf(todo(1, null), undefined)).toBeNull()
    const withIcon: Sidebar = { ...sb, projects: [{ ...project(30, 'Learn Spanish'), icon: 'book-open', icon_color: 'orange' }] }
    expect(placeOf(todo(null, 30), withIcon)).toEqual({ kind: 'project', name: 'Learn Spanish', icon: 'book-open', icon_color: 'orange' })
  })
})

describe('groupByPlace', () => {
  const home: Sidebar = {
    areas: [
      { id: 1, name: 'A1', icon: null, icon_color: null, projects: [project(10, 'P10', 1), project(11, 'P11', 1)] },
      { id: 2, name: 'A2', icon: null, icon_color: null, projects: [project(20, 'P20', 2)] },
    ],
    projects: [project(30, 'P30')],
    other_projects: [project(40, 'Done one', null, 'done')],
    today: 0,
    inbox: 0,
  }
  const row = (id: number, area_id: number | null, project_id: number | null) => ({ id, area_id, project_id }) as Todo

  it('orders groups like Home', () => {
    const rows = [row(1, null, 30), row(2, null, 10), row(3, 2, null), row(4, null, null), row(5, 1, null), row(6, null, 10)]
    const groups = groupByPlace(rows, home)
    expect(groups.map((g) => g.key)).toEqual(['none', 'a:1', 'p:10', 'a:2', 'p:30'])
    expect(groups[2]).toMatchObject({ kind: 'project', id: 10, name: 'P10' })
    expect(groups[2].todos.map((t) => t.id)).toEqual([2, 6])
    expect(groups[1]).toMatchObject({ kind: 'area', id: 1, name: 'A1' })
    expect(groups[0]).toMatchObject({ kind: 'none' })
  })

  it('puts other projects last, in first-seen order', () => {
    const groups = groupByPlace([row(1, null, 99), row(2, null, 40), row(3, 1, null)], home)
    expect(groups.map((g) => [g.key, g.name])).toEqual([
      ['a:1', 'A1'],
      ['p:99', 'Project'],
      ['p:40', 'Done one'],
    ])
  })

  it('carries the icon and its colour for areas, projects and other projects', () => {
    const icon = { icon: 'wallet', icon_color: 'green' }
    const sb: Sidebar = {
      ...home,
      areas: [{ ...home.areas[0], ...icon, projects: [{ ...home.areas[0].projects[0], ...icon }] }],
      projects: [{ ...home.projects[0], ...icon }],
      other_projects: [{ ...home.other_projects[0], ...icon }],
    }
    const groups = groupByPlace([row(1, 1, null), row(2, null, 10), row(3, null, 30), row(4, null, 40)], sb)
    expect(groups.map((g) => g.key)).toEqual(['a:1', 'p:10', 'p:30', 'p:40'])
    for (const g of groups) expect(g).toMatchObject(icon)
  })
})

describe('completeMessage', () => {
  it('names the open to-dos and the repeating ones, as the server completes both', () => {
    expect(completeMessage(0, 0)).toBe('Complete the project?')
    expect(completeMessage(1, 0)).toBe('Complete the project and its 1 open to-do?')
    expect(completeMessage(3, 1)).toBe('Complete the project and its 3 open to-dos and 1 repeating to-do?')
    expect(completeMessage(0, 2)).toBe('Complete the project and its 2 repeating to-dos?')
  })
})
