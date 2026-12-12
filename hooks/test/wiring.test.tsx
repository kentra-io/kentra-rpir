import { expect, test } from 'claude-code/testing'

import type { Status } from '../../types'
import { styleOf } from '../register'
import {
  agent, chain, MAIN_TURN, milestone, PANE_PROPS, RUN_GRAPH, setupKit, START, stateFiles, stateOf,
} from './fixtures'

const PLUGIN = 'kentra-rpir'
const PANE = 'rpir-graph'
const SURFACES = ['terminal', 'desktop'] as const
const mount = ($: Parameters<Parameters<typeof test>[1]>[0], surface: string) =>
  $.ui.mount({ plugin: PLUGIN, surface, component: 'Pane', props: PANE_PROPS, requestId: PANE } as never)

test('rpir-graph toggles the pane', async ($, on) => {
  const kit = setupKit(on, stateFiles(chain()))
  const first = await $.command.run(RUN_GRAPH as never)
  expect(String((first as { text?: unknown }).text)).toMatch(/opened/)
  expect(kit.panes.get(PANE)).toBe(true)
  const second = await $.command.run(RUN_GRAPH as never)
  expect(String((second as { text?: unknown }).text)).toMatch(/closed/)
  expect(kit.panes.has(PANE)).toBe(false)
})

test('pane draws header rows as Buttons and the title and counts', async ($, on) => {
  setupKit(on, stateFiles(chain(['implementing', 'waiting', 'waiting'])))
  for (const surface of SURFACES) {
    const ui = await mount($, surface)
    for (const slug of ['a', 'b', 'c']) expect((await ui.find({ key: `m-${slug}` }))?.type).toBe('Button')
    expect(await ui.find({ type: 'Text', text: /Demo change/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /1 implementing · 2 waiting/ })).toBeDefined()
    await ui.unmount()
  }
})

test('multi-repo state shows each milestone repository', async ($, on) => {
  const state = chain()
  state.milestones['a']!.repo = '../shared'
  state.milestones['b']!.repo = 'app'
  state.milestones['c']!.repo = '.'
  setupKit(on, stateFiles(state))
  const ui = await mount($, 'terminal')
  expect(await ui.find({ type: 'Text', text: /\.\.\/shared · Goal 1/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /app · Goal 2/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /│ Goal 3/ })).toBeDefined()
  await ui.unmount()
})

test('unknown schema and no change draw nothing but the hint', async ($, on) => {
  setupKit(on, stateFiles({ ...chain(), schema: 2 }))
  for (const surface of SURFACES) {
    const ui = await mount($, surface)
    expect(await ui.find({ type: 'Text', text: /No implement run found\./ })).toBeDefined()
    expect(await ui.find({ key: 'm-a' })).toBeUndefined()
    await ui.unmount()
  }
})

test('narrow terminal: unasked open waits, once, and a closed pane stays closed', async ($, on) => {
  const kit = setupKit(on, stateFiles(chain(['implementing', 'waiting', 'waiting'])))
  kit.placesOnOpen = false
  await $.session.start(START as never)
  expect(kit.opened).toEqual([PANE])
  expect(kit.panes.get(PANE)).toBe(false)
  expect(kit.states.get('isPaneOpen') ?? false).toBe(false)

  kit.placesOnOpen = true
  const reply = await $.command.run(RUN_GRAPH as never)
  expect(kit.opened).toEqual([PANE, PANE])
  expect(kit.panes.get(PANE)).toBe(true)
  expect(kit.states.get('isPaneOpen')).toBe(true)
  expect(String((reply as { text?: unknown }).text)).toMatch(/opened/)

  await $.command.run(RUN_GRAPH as never)
  await $.turn.complete(MAIN_TURN as never)
  expect(kit.opened).toEqual([PANE, PANE])
})

test('timer runs only while the change is implementing', async ($, on) => {
  const kit = setupKit(on, stateFiles(chain(['implementing', 'waiting', 'waiting'])))
  await $.session.start(START as never)
  const start = kit.invalidations()
  for (let i = 0; i < 3; i += 1) await kit.clock.advance(1000)
  expect(kit.invalidations() - start).toBeGreaterThanOrEqual(2)

  Object.assign(kit.files, stateFiles({ ...chain(['done', 'done', 'done']), status: 'done' }))
  await kit.clock.advance(1000)
  const after = kit.invalidations()
  for (let i = 0; i < 3; i += 1) await kit.clock.advance(1000)
  expect(kit.invalidations()).toBe(after)
})

test('header click opens the running agent, else the last, else toasts', async ($, on) => {
  const state = stateOf({
    milestones: {
      a: milestone(1, { status: 'verifying', agents: ['L1', 'V1'] }),
      b: milestone(2, { status: 'implemented', agents: ['L2'] }),
      c: milestone(3),
    },
    agents: {
      L1: agent('a', { startedAt: '2026-12-01T10:00:00Z', stoppedAt: '2026-12-01T10:00:20Z' }),
      V1: agent('a', { role: 'verifier', startedAt: '2026-12-01T10:00:30Z' }),
      L2: agent('b', { startedAt: '2026-12-01T10:00:00Z', stoppedAt: '2026-12-01T10:00:20Z' }),
    },
  })
  const kit = setupKit(on, stateFiles(state))
  const ui = await mount($, 'terminal')
  await ui.press({ key: 'm-a' })
  await ui.press({ key: 'm-b' })
  await ui.press({ key: 'm-c' })
  expect(kit.viewed).toEqual(['V1', 'L2'])
  expect(kit.toasts.join()).toMatch(/M3 has not been dispatched yet/)
  await ui.unmount()
})

test('styleOf colours', () => {
  const BLUE = { color: '#5FAFFF' }
  const expected: Record<Status, { color?: string; dimColor?: boolean }> = {
    implementing: BLUE, verifying: BLUE, fixing: BLUE, implemented: BLUE,
    passed: { color: 'success' }, done: { color: 'success' },
    waiting: { dimColor: true }, ready: {},
    failed: { color: 'warning' }, 'waiting-on-user': { color: 'warning' }, blocked: { color: 'error' },
  }
  expect(Object.keys(expected)).toHaveLength(11)
  for (const [status, style] of Object.entries(expected)) expect(styleOf(status as Status)).toEqual(style)
  expect(styleOf(null)).toEqual({})
})
