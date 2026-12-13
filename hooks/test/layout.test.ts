import { expect, test } from 'claude-code/testing'
import type { MilestoneView, PlanMilestone, RunClock, Status } from '../../types'
import {
  bandLine,
  cut,
  formatDuration,
  headerLine,
  layoutGraph,
  layoutWithLanes,
  orderForDrawing,
  STATUS_LABEL,
  STATUS_MARK,
} from '../layout'

const m = (number: number, slug: string, dependsOn: string[] = []): PlanMilestone => ({
  number,
  slug,
  goal: `Goal of ${slug}, long enough to be cut in a pane of forty columns`,
  dependsOn,
})

const view = (over: Partial<MilestoneView>): MilestoneView => ({
  status: 'waiting',
  implMs: 0,
  verifyMs: 0,
  fixMs: 0,
  leadRounds: 0,
  verifyRounds: 0,
  wallMs: null,
  currentTool: null,
  runningAgentId: null,
  lastAgentId: null,
  ...over,
})

const len = (s: string): number => Array.from(s).length
const at = (s: string, i: number): string => Array.from(s)[i]

const CHAIN = [m(1, 'a'), m(2, 'b', ['a']), m(3, 'c', ['b'])]
const DIAMOND = [m(1, 'a'), m(2, 'b', ['a']), m(3, 'c', ['a']), m(4, 'd', ['b', 'c'])]
const CROSSING = [m(1, 'a'), m(2, 'b'), m(3, 'c', ['a']), m(4, 'd', ['a', 'b']), m(5, 'e', ['b'])]

/** Checks widths, header slugs, and that every edge is drawn into its dependent or counted as dropped. */
function checkGraph(ms: PlanMilestone[], views: Record<string, MilestoneView>, width: number) {
  const { rows, lanes } = layoutWithLanes(ms, views, width)
  const gutterWidth = len(rows[0].gutter)
  for (const row of rows) {
    expect(len(row.gutter + row.body)).toBe(width)
    expect(len(row.gutter)).toBe(gutterWidth)
  }
  for (const d of ms) {
    const hr = rows.findIndex((r) => r.isHeader && r.slug === d.slug)
    expect(hr).toBeGreaterThanOrEqual(0)
    expect(rows[hr].body.startsWith(`┌ M${d.number} ${d.slug} `)).toBe(true)
    for (const p of d.dependsOn) {
      const lane = lanes.find((l) => l.slug === p)!
      expect(lane.dependents).toContain(d.slug)
      if (lane.column === null) {
        const n = lanes.filter((l) => l.column === null && l.dependents.includes(d.slug)).length
        expect(rows[hr].body).toContain(`+${n} edges`)
        continue
      }
      const col = 2 * lane.column
      // the lane leaves its milestone's bottom row
      expect(rows[lane.startRow].key).toBe(`${p}:bottom`)
      expect(at(rows[lane.startRow].gutter, col)).toBe('┌')
      // it runs down without a gap
      for (let r = lane.startRow + 1; r < hr; r++) expect(['│', '├', '┼']).toContain(at(rows[r].gutter, col))
      // and branches into the dependent's header with an arrow
      const g = Array.from(rows[hr].gutter)
      expect(['├', '└', '┼', '┴']).toContain(g[col])
      for (let i = col + 1; i < g.length - 1; i++) expect(['─', '┼', '┴']).toContain(g[i])
      expect(g[g.length - 1]).toBe('▶')
    }
  }
  return { rows, lanes }
}

test('goal row leads with the repo when set', () => {
  const ms = [{ ...m(1, 'f'), repo: '../shared' }, m(2, 'g')]
  const goal = (slug: string) => layoutGraph(ms, {}, 60).filter((r) => r.slug === slug)[1].body
  expect(goal('f')).toContain('../shared · ')
  expect(goal('g')).not.toContain('·')
})

test('chain diamond and crossing DAG at three widths', () => {
  for (const width of [40, 60, 100]) {
    checkGraph(CHAIN, {}, width)
    checkGraph(DIAMOND, {}, width)
    const { rows } = checkGraph(CROSSING, {}, width)
    // lane a crosses lane b on c's header row: the crossing is drawn
    expect(rows.some((r) => r.gutter.includes('┼'))).toBe(true)
  }
})

test('narrow pane drops lanes and counts them', () => {
  const xs = [1, 2, 3, 4, 5, 6, 7].map((i) => m(2 + i, `x${i}`, ['r1']))
  const ys = [1, 2, 3, 4, 5].map((i) => m(9 + i, `y${i}`, ['r2']))
  const sink = m(15, 'z', [...xs, ...ys].map((d) => d.slug))
  const ms = [m(1, 'r1'), m(2, 'r2'), ...xs, ...ys, sink]
  const { rows, lanes } = checkGraph(ms, {}, 40)
  expect(len(rows[0].gutter)).toBeLessThanOrEqual(10)
  for (const row of rows) expect(len(row.body)).toBeGreaterThanOrEqual(30)
  const dropped = lanes.filter((l) => l.column === null)
  expect(dropped.length).toBeGreaterThan(0)
  const droppedEdges = dropped.reduce((n, l) => n + l.dependents.length, 0)
  let shown = 0
  for (const row of rows.filter((r) => r.isHeader)) {
    const hit = /\+(\d+) edges/.exec(row.body)
    const expected = dropped.filter((l) => l.dependents.includes(row.slug!)).length
    expect(hit ? Number(hit[1]) : 0).toBe(expected)
    shown += hit ? Number(hit[1]) : 0
  }
  expect(shown).toBe(droppedEdges)
})

test('box rows follow the view', () => {
  const ms = [m(1, 'f'), m(2, 'g', ['f'])]
  const views = {
    f: view({
      status: 'fixing', leadRounds: 2, verifyRounds: 1, implMs: 372_000, verifyMs: 42_000, fixMs: 5_000,
      currentTool: 'Bash: npm test', runningAgentId: 'a3', lastAgentId: 'a3',
    }),
    g: view({
      status: 'done', leadRounds: 1, verifyRounds: 1, implMs: 60_000, verifyMs: 30_000,
      wallMs: 3_780_000, lastAgentId: 'a5',
    }),
  }
  const rows = layoutGraph(ms, views, 60)
  const box = (slug: string) => rows.filter((r) => r.slug === slug)
  const text = (slug: string) => box(slug).map((r) => r.body).join('\n')

  expect(box('f')[0].isHeader).toBe(true)
  expect(box('f')[box('f').length - 1].key).toBe('f:bottom')
  expect(text('f')).toContain(`${STATUS_MARK.fixing} fixing (attempt 2)`)
  expect(text('f')).toContain('impl 6m12s · verify 42s · fix 5s · rounds 2/1')
  expect(text('f')).not.toContain('wall')
  expect(text('f')).toContain('▸ Bash: npm test')
  expect(box('f').some((r) => r.key === 'f:needs')).toBe(false)

  expect(text('g')).toContain('impl 1m00s · verify 30s · rounds 1/1 · wall 1h03m')
  expect(text('g')).not.toContain(' · fix ')
  expect(text('g')).not.toContain('(attempt')
  expect(text('g')).toContain('needs M1')
  expect(box('g').some((r) => r.key === 'g:tool')).toBe(false)
  expect(box('g').every((r) => r.status === 'done')).toBe(true)

  expect(new Set(rows.map((r) => r.key)).size).toBe(rows.length)
  for (const row of rows) expect(len(row.gutter + row.body)).toBe(60)
})

test('orderForDrawing sorts by depth then number', () => {
  const ordered = orderForDrawing([m(3, 'c', ['a']), m(2, 'b'), m(1, 'a')])
  expect(ordered.map((x) => x.number)).toEqual([1, 2, 3])
})

test('formatDuration cut headerLine bandLine', () => {
  expect(formatDuration(0)).toBe('0s')
  expect(formatDuration(42_000)).toBe('42s')
  expect(formatDuration(372_000)).toBe('6m12s')
  expect(formatDuration(3_780_000)).toBe('1h03m')

  expect(cut('abcdefgh', 5)).toBe('abcd…')
  expect(len(cut('abcdefgh', 5))).toBe(5)
  expect(cut('abc', 5)).toBe('abc')
  expect(cut('two\nlines', 20)).toBe('two lines')

  const counts: Record<Status, number> = {
    waiting: 3, ready: 0, implementing: 1, implemented: 0, verifying: 1, failed: 0,
    fixing: 0, passed: 0, done: 2, blocked: 0, 'waiting-on-user': 0,
  }
  const title = 'A very long change title that would never fit beside the counts in a narrow pane'
  const header = headerLine(title, counts, { phase: 'running', elapsedMs: 125_000 }, 80)
  expect(header).not.toContain('\n')
  expect(len(header)).toBeLessThanOrEqual(80)
  expect(header).toContain('…')
  expect(header).toContain('2 done · 1 verifying · 1 implementing · 3 waiting')
  expect(header).toBe('A very long change … — 2 done · 1 verifying · 1 implementing · 3 waiting — 2m05s')
  expect(header.endsWith('2m05s')).toBe(true)
  expect(len(headerLine(title, counts, { phase: 'running', elapsedMs: 125_000 }, 40))).toBeLessThanOrEqual(40)

  const ms = [m(1, 'a'), m(2, 'b'), m(3, 'c', ['a']), m(4, 'd', ['b']), m(5, 'e', ['c', 'd'])]
  const views = {
    a: view({ status: 'done' }),
    b: view({ status: 'done' }),
    c: view({ status: 'verifying' }),
    d: view({ status: 'implementing' }),
    e: view({ status: 'waiting' }),
  }
  expect(bandLine(ms, views, 100)).toBe('rpir: 2 done · M3 verifying · M4 implementing')
  const narrow = bandLine(ms, views, 20)
  expect(len(narrow)).toBeLessThanOrEqual(20)
  expect(narrow).not.toContain('\n')
  expect(narrow.endsWith('…')).toBe(true)
})

test('hand-off status lines', () => {
  const ms = [m(1, 'p'), m(2, 'q'), m(3, 'r'), m(4, 's')]
  const views = {
    p: view({ status: 'implemented', leadRounds: 1 }),
    q: view({ status: 'waiting-on-user', leadRounds: 1, verifyRounds: 1 }),
    r: view({ status: 'passed', leadRounds: 1, verifyRounds: 1 }),
    s: view({ status: 'failed', leadRounds: 1, verifyRounds: 1 }),
  }
  const expected: Record<string, string> = {
    p: '◌ implemented · awaiting verify',
    q: '? waiting on user',
    r: '◑ passed · awaiting merge',
    s: '✗ failed · awaiting fix',
  }
  expect(STATUS_LABEL.implemented).toBe('implemented · awaiting verify')
  expect(STATUS_LABEL['waiting-on-user']).toBe('waiting on user')
  expect(STATUS_LABEL.passed).toBe('passed · awaiting merge')
  expect(STATUS_LABEL.failed).toBe('failed · awaiting fix')
  expect(STATUS_LABEL.implementing).toBe('implementing')
  for (const width of [60, 40]) {
    const rows = layoutGraph(ms, views, width)
    for (const row of rows) expect(len(row.gutter + row.body)).toBe(width)
    for (const slug of Object.keys(expected)) {
      const row = rows.find((r) => r.key === `${slug}:status`)!
      expect(row.gutter).toBe('')
      expect(row.body).toBe(`│ ${expected[slug].padEnd(width - 4)} │`)
    }
  }
  // a box narrow enough to cut the label keeps its width and ends the label with …
  const tight = layoutWithLanes(
    [m(1, 'r1'), ...[2, 3, 4, 5, 6].map((i) => m(i, `x${i}`, ['r1'])), m(7, 'p', ['x2', 'x3', 'x4', 'x5', 'x6'])],
    { p: view({ status: 'implemented', leadRounds: 1 }) },
    40,
  ).rows
  const prow = tight.find((r) => r.key === 'p:status')!
  expect(len(prow.gutter + prow.body)).toBe(40)
  expect(prow.body.startsWith('│ ◌ implemented')).toBe(true)
  if (len(prow.body) - 4 < len(expected.p)) expect(prow.body).toContain('…')
})

test('blocked box shows the blocked mark', () => {
  const rows = layoutGraph([m(1, 'k')], { k: view({ status: 'blocked', leadRounds: 1 }) }, 60)
  const row = rows.find((r) => r.key === 'k:status')!
  expect(row.body).toContain('⊘ blocked')
  expect(row.body).not.toContain('awaiting')
  expect(STATUS_MARK.blocked).toBe('⊘')
  expect(len(STATUS_MARK.blocked)).toBe(1)
  expect(len(row.body)).toBe(60)
})

test('header running idle done', () => {
  const counts: Record<Status, number> = {
    waiting: 3, ready: 0, implementing: 1, implemented: 0, verifying: 1, failed: 0,
    fixing: 0, passed: 0, done: 2, blocked: 0, 'waiting-on-user': 0,
  }
  const title = 'A very long change title that would never fit beside the counts in a narrow pane'
  const cases: Array<[RunClock, string]> = [
    [{ phase: 'running', elapsedMs: 125_000 }, '2m05s'],
    [{ phase: 'idle', elapsedMs: 83_000 }, '1m23s · idle'],
    [{ phase: 'done', elapsedMs: 300_000 }, '5m00s · done'],
  ]
  for (const [clock, tail] of cases) {
    const header = headerLine(title, counts, clock, 80)
    expect(len(header)).toBeLessThanOrEqual(80)
    expect(header).not.toContain('\n')
    expect(header.endsWith(` — ${tail}`)).toBe(true)
    expect(header).toContain('2 done · 1 verifying · 1 implementing · 3 waiting')
    expect(len(headerLine(title, counts, clock, 40))).toBeLessThanOrEqual(40)
  }
  expect(headerLine(title, counts, { phase: 'running', elapsedMs: 125_000 }, 80).endsWith('idle')).toBe(false)
})

test('band lists hand-offs and idle', () => {
  const ms = [m(1, 'a'), m(2, 'b', ['a']), m(3, 'c', ['a']), m(4, 'd', ['b', 'c']), m(5, 'e')]
  const busy = {
    a: view({ status: 'done' }),
    b: view({ status: 'verifying' }),
    c: view({ status: 'implemented' }),
    d: view({ status: 'waiting' }),
    e: view({ status: 'blocked' }),
  }
  expect(bandLine(ms.slice(0, 4), busy, 100)).toBe('rpir: 1 done · M2 verifying · M3 implemented')
  // not-started milestones are left out, blocked ones listed
  expect(bandLine(ms, busy, 100)).toBe('rpir: 1 done · M5 blocked · M2 verifying · M3 implemented')
  const quiet = { ...busy, b: view({ status: 'implemented' }) }
  expect(bandLine(ms.slice(0, 4), quiet, 100)).toBe('rpir: 1 done · M2 implemented · M3 implemented · idle')
  const handOffs = {
    a: view({ status: 'passed' }), b: view({ status: 'failed' }),
    c: view({ status: 'waiting-on-user' }), d: view({ status: 'ready' }),
  }
  expect(bandLine(ms.slice(0, 4), handOffs, 100)).toBe('rpir: 0 done · M1 passed · M2 failed · M3 waiting-on-user · idle')
  expect(len(bandLine(ms.slice(0, 4), quiet, 20))).toBeLessThanOrEqual(20)
})
