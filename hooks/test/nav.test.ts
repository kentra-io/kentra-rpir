import { expect, mock, test } from 'claude-code/testing'
import type { On } from 'claude-code'

import { isArrowScroll, nextSelection } from '../nav'
import { chain, serve, stateFiles } from './fixtures'

const PANE = 'rpir-graph'
const FILES = stateFiles(chain())

function setup(on: On): Map<string, unknown> {
  const states = new Map<string, unknown>()
  on('state.set', async (_$, e, next) => {
    const result = await next(e)
    if (e.plugin === 'kentra-rpir') states.set(e.key, e.value)
    return result
  })
  const panes = new Map<string, boolean>()
  mock.clock(on, { now: 1_000_000 })
  on('session.id', () => ({ value: 'S1' }))
  serve(on, FILES)
  on('ui.panes', () => ({
    value: [...panes].map(([id, isPlaced]) => ({ id, title: 'kentra-rpir', isShown: isPlaced, isFocused: false, isPlaced })),
  }))
  on('ui.open', (_$, e) => { panes.set(e.id, true); return { value: { isPlaced: true } } })
  on('ui.invalidate', () => ({ value: undefined }))
  return states
}

function personFocus(element: string) {
  return { component: 'Pane', requestId: PANE, plugin: 'kentra-rpir', element, origin: { kind: 'person' } } as never
}

const selectionOf = (states: Map<string, unknown>): unknown => states.get('selection') ?? null

test('nextSelection and isArrowScroll', () => {
  const slugs = ['a', 'b', 'c']
  expect(nextSelection(slugs, 'a', 1)).toBe('b')
  expect(nextSelection(slugs, 'b', 1)).toBe('c')
  expect(nextSelection(slugs, 'c', 1)).toBe('c')
  expect(nextSelection(slugs, 'b', -1)).toBe('a')
  expect(nextSelection(slugs, 'a', -1)).toBe('a')
  expect(nextSelection(slugs, null, 1)).toBe('a')
  expect(nextSelection(slugs, null, -1)).toBe('c')
  expect(nextSelection([], null, 1)).toBeNull()
  expect(isArrowScroll({ origin: 'person', by: 1 })).toBe(true)
  expect(isArrowScroll({ origin: 'person', by: -1 })).toBe(true)
  expect(isArrowScroll({ origin: 'person', by: 1, pointer: { column: 5, row: 3 } })).toBe(false)
  expect(isArrowScroll({ origin: 'person', by: 20 })).toBe(false)
  expect(isArrowScroll({ origin: 'plugin', by: 1 })).toBe(false)
})

test('ui.scroll routing', async ($, on) => {
  const states = setup(on)
  const passed: number[] = []
  on('ui.scroll', (_$, e) => {
    if (e.origin.kind === 'person') passed.push(e.by)
    return {}
  })
  on('ui.focus', { plugin: '*' }, () => ({}))
  await $.ui.focus(personFocus('m-b'))
  expect(selectionOf(states)).toBe('b')

  const base = { component: 'Pane', requestId: PANE, bodyRows: 20, contentRows: 71, origin: { kind: 'person' } } as const
  const arrow = await $.ui.scroll({ ...base, offset: 1, by: 1 } as never)
  expect(arrow).toEqual({})
  expect(passed).toEqual([])
  expect(selectionOf(states)).toBe('c')

  await $.ui.scroll({ ...base, offset: 1, by: 1, pointer: { column: 5, row: 3 } } as never) // wheel tick
  await $.ui.scroll({ ...base, offset: 20, by: 20 } as never) // PageDown
  await $.ui.scroll({ ...base, offset: 0, by: -71 } as never) // Home
  await $.ui.scroll({ ...base, offset: 51, by: 71 } as never) // End
  expect(passed).toEqual([1, 20, -71, 71])
  expect(selectionOf(states)).toBe('c')
})

test('ui.focus routing', async ($, on) => {
  const states = setup(on)
  const landed: (string | undefined)[] = []
  on('ui.focus', { plugin: '*' }, (_$, e) => {
    landed.push(e.element)
    return {}
  })
  await $.ui.focus(personFocus('m-a'))
  expect(selectionOf(states)).toBe('a')
  const result = await $.ui.focus(personFocus('m-c'))
  expect(result).toEqual({})
  expect(landed).toEqual(['m-a', 'm-c'])
  expect(selectionOf(states)).toBe('c')
})
