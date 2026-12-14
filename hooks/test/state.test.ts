import { expect, test } from 'claude-code/testing'

import type { Engine } from 'claude-code/testing'

import type { Status } from '../../types'
import { bandLine, formatDuration as fd, headerLine, STATUS_LABEL, STATUS_MARK } from '../layout'
import {
  candidateRoots, countByStatus, milestonesOf, parseActivity, parseState, pickAcross, pickChange, runClock, viewsOf,
} from '../state'
import { agent, chain, milestone, MAIN_TURN, PANE_PROPS, RUN_GRAPH, setupKit, START, stateFiles, stateOf } from './fixtures'

const PLUGIN = 'kentra-rpir'
const PANE = 'rpir-graph'
const SURFACES = ['terminal', 'desktop'] as const
const STATUSES: Status[] = [
  'waiting', 'ready', 'implementing', 'implemented', 'failed',
  'fixing', 'done', 'blocked', 'waiting-on-user',
]
const esc = (t: string) => t.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
const mount = ($: Engine, surface: string) =>
  $.ui.mount({ plugin: PLUGIN, surface, component: 'Pane', props: PANE_PROPS, requestId: PANE } as never)


test('draws every status from state.json', async ($, on) => {
  const milestones: ReturnType<typeof stateOf>['milestones'] = {}
  const expected: Array<{ status: Status; times: string | null }> = []
  STATUSES.forEach((status, i) => {
    const started = !['waiting', 'ready', 'waiting-on-user'].includes(status)
    const ms = started ? { implementing: (i + 1) * 61_000, fixing: (i + 1) * 3_000 } : { implementing: 0, fixing: 0 }
    const iterations = started ? (i % 3) + 1 : 0
    const done = status === 'done'
    milestones[`s${i}`] = milestone(i + 1, {
      status, ms, iterations,
      ...(done ? { startedAt: '2026-12-01T09:00:00Z', doneAt: '2026-12-01T10:00:00Z' } : {}),
    })
    expected.push({
      status,
      times: started ? `impl ${fd(ms.implementing)} · fix ${fd(ms.fixing)} · iterations ${iterations}` +
        (done ? ` · wall ${fd(3_600_000)}` : '') : null,
    })
  })
  setupKit(on, stateFiles(stateOf({ milestones })))
  for (const surface of SURFACES) {
    const ui = await mount($, surface)
    for (const { status, times } of expected) {
      expect(await ui.find({ type: 'Text', text: new RegExp(`│ ${esc(STATUS_MARK[status])} ${esc(STATUS_LABEL[status])}`) })).toBeDefined()
      if (times !== null) expect(await ui.find({ type: 'Text', text: new RegExp(esc(times)) })).toBeDefined()
    }
    await ui.unmount()
  }
})

test('running agent shows its last tool', async ($, on) => {
  const state = stateOf({
    milestones: { a: milestone(1, { status: 'implementing', agents: ['L1'] }) },
    agents: { L1: agent('a', { startedAt: '2026-12-01T10:00:00Z' }) },
  })
  setupKit(on, stateFiles(state, { agents: { L1: { tool: 'Bash', summary: 'go test ./...', at: '2026-12-01T10:00:05Z' } } }))
  for (const surface of SURFACES) {
    const ui = await mount($, surface)
    expect(await ui.find({ type: 'Text', text: /▸ Bash: go test \.\/\.\.\./ })).toBeDefined()
    await ui.unmount()
  }
})

test('no transcript reads', async ($, on) => {
  const state = stateOf({
    milestones: { a: milestone(1, { status: 'implementing', agents: ['L1'] }) },
    agents: { L1: agent('a', { startedAt: '2026-12-01T10:00:00Z' }) },
  })
  const kit = setupKit(on, stateFiles(state))
  let reads = 0
  on('session.messages', () => { reads += 1; throw new Error('transcript read') })
  await $.session.start(START as never)
  const ui = await mount($, 'terminal')
  expect(await ui.find({ type: 'Text', text: /M1 a/ })).toBeDefined()
  await $.command.run(RUN_GRAPH as never)
  await kit.clock.advance(1500)
  await $.turn.complete(MAIN_TURN as never)
  expect(await ui.find({ type: 'Text', text: /● implementing/ })).toBeDefined()
  expect(reads).toBe(0)
  await ui.unmount()
})

test('parseState accepts schema 1 only; parseActivity falls back to empty', () => {
  expect(parseState(JSON.stringify(stateOf()))?.change).toBe('demo')
  expect(parseState(JSON.stringify({ ...stateOf(), schema: 2 }))).toBeNull()
  expect(parseState('not json')).toBeNull()
  expect(parseActivity('nope')).toEqual({ agents: {} })
  expect(parseActivity('{"agents":{"x":{"tool":"Bash","summary":"s","at":""}}}').agents['x']?.tool).toBe('Bash')
})

test('pickChange prefers the implementing change, newest first', () => {
  expect(pickChange([])).toBeNull()
  const old = stateOf({ change: 'old', status: 'done', updatedAt: '2026-12-03T00:00:00Z' })
  const a = stateOf({ change: 'a', updatedAt: '2026-12-01T00:00:00Z' })
  const b = stateOf({ change: 'b', updatedAt: '2026-12-02T00:00:00Z' })
  expect(pickChange([old, a, b])?.change).toBe('b')
  expect(pickChange([old, stateOf({ change: 'c', status: 'planning', updatedAt: '2026-12-01T00:00:00Z' })])?.change).toBe('old')
})

test('pickAcross: an implementing change in a later root beats an earlier root without one', () => {
  expect(pickAcross([])).toBeNull()
  const epic = { state: stateOf({ change: 'epic', status: 'agreed', updatedAt: '2026-12-13T12:00:00Z' }) }
  const child = { state: stateOf({ change: 'child', updatedAt: '2026-12-13T11:00:00Z' }) }
  const later = { state: stateOf({ change: 'later', updatedAt: '2026-12-13T11:30:00Z' }) }
  expect(pickAcross([[epic], [], [child]])?.state.change).toBe('child')
  expect(pickAcross([[epic], [child], [later]])?.state.change).toBe('later')
  const done = { state: stateOf({ change: 'done', status: 'done', updatedAt: '2026-12-14T00:00:00Z' }) }
  expect(pickAcross([[epic], [done]])?.state.change).toBe('epic')
})

test('viewsOf: a running agent adds its open phase; a stopped one does not', () => {
  const now = Date.parse('2026-12-01T10:01:00Z')
  const ms = { implementing: 5_000, fixing: 0 }
  const base = stateOf({
    milestones: { a: milestone(1, { status: 'implementing', ms, agents: ['L1'] }) },
    agents: { L1: agent('a', { startedAt: '2026-12-01T10:00:00Z' }) },
  })
  const running = viewsOf(base, { agents: { L1: { tool: 'Edit', summary: '', at: '' } } }, now)['a']!
  expect(running.runningAgentId).toBe('L1')
  expect(running.implMs).toBe(65_000)
  expect(running.currentTool).toBe('Edit')

  const stopped = { ...base, agents: { L1: agent('a', { startedAt: '2026-12-01T10:00:00Z', stoppedAt: '2026-12-01T10:00:30Z' }) } }
  const v = viewsOf(stopped, { agents: { L1: { tool: 'Edit', summary: 'x', at: '' } } }, now)['a']!
  expect(v.runningAgentId).toBeNull()
  expect(v.lastAgentId).toBe('L1')
  expect(v.implMs).toBe(5_000)
  expect(v.currentTool).toBeNull()

  // resumed: stoppedAt older than startedAt means running again
  const resumed = { ...base, agents: { L1: agent('a', { startedAt: '2026-12-01T10:00:50Z', stoppedAt: '2026-12-01T10:00:30Z' }) } }
  expect(viewsOf(resumed, { agents: {} }, now)['a']!.implMs).toBe(15_000)
})

const NESTED = '/code/workspace/repo-a'

test('candidateRoots: each hint path and its parents, then the root, then the children', () => {
  expect(candidateRoots('/code/workspace', [`work in \`${NESTED}/.worktrees/w\`.`], ['a'])).toEqual([
    `${NESTED}/.worktrees/w`, `${NESTED}/.worktrees`, NESTED, '/code/workspace', '/code/workspace/a',
  ])
  // A path with spaces in backticks stays whole; a file name and top-level folders are no candidates.
  expect(candidateRoots('/r', ['in `/a b/proj/x`', 'read /p/q/prompts/m1-x.impl.1.md.'])).toEqual([
    '/a b/proj/x', '/a b/proj', '/p/q/prompts', '/p/q', '/r',
  ])
  // The cap never drops the root or its children.
  const many = Array.from({ length: 40 }, (_, i) => `/h${i}/a/b`).join(' ')
  const roots = candidateRoots('/r', [many], ['c'])
  expect(roots.slice(-2)).toEqual(['/r', '/r/c'])
})


test('blocked change', () => {
  const state = parseState(JSON.stringify({ ...chain(['done', 'blocked', 'waiting']), status: 'blocked' }))!
  const now = Date.parse('2026-12-01T10:00:10Z')
  const views = viewsOf(state, { agents: {} }, now)
  for (const w of [80, 30]) {
    expect(headerLine(state.title, countByStatus(views), runClock(state, now), w, state.status).endsWith('· blocked')).toBe(true)
    expect(bandLine(milestonesOf(state), views, w, state.status).endsWith('· blocked')).toBe(true)
  }
})
