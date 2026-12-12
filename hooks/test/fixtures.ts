import { mock } from 'claude-code/testing'
import type { On } from 'claude-code'

import type { Activity, ChangeState, Status } from '../../types'

type M = ChangeState['milestones'][string]
type A = ChangeState['agents'][string]

export const milestone = (number: number, over: Partial<M> = {}): M => ({
  number, goal: `Goal ${number}`, repo: '', dependsOn: [], status: 'waiting', leadRounds: 0, verifyRounds: 0,
  ms: { implementing: 0, verifying: 0, fixing: 0 }, startedAt: '', doneAt: '', blockedReason: '', agents: [], ...over,
})

export const agent = (milestoneSlug: string, over: Partial<A> = {}): A => ({
  milestone: milestoneSlug, role: 'lead', rounds: 1, startedAt: '', stoppedAt: '', outcome: '', ...over,
})

export const stateOf = (over: Partial<ChangeState> = {}): ChangeState => ({
  schema: 1, change: 'demo', title: 'Demo change', status: 'implementing', updatedAt: '2026-12-01T10:00:00Z',
  milestones: {}, agents: {}, ...over,
})

/** A three-milestone chain a → b → c with nothing started. */
export const chain = (statuses: Status[] = ['waiting', 'waiting', 'waiting']): ChangeState => stateOf({
  milestones: {
    a: milestone(1, { status: statuses[0]! }),
    b: milestone(2, { status: statuses[1]!, dependsOn: ['a'] }),
    c: milestone(3, { status: statuses[2]!, dependsOn: ['b'] }),
  },
})

/** Serves files by path suffix through fs.list / fs.read, with the session root at /repo. */
export function serve(on: On, files: Record<string, string | undefined>): void {
  on('session.root', () => ({ value: '/repo' }))
  on('fs.list', (_$, e) => ({
    value: [...new Set(Object.keys(files).filter(k => e.path.endsWith('/rpir/changes') && k.startsWith('rpir/changes/'))
      .map(k => k.split('/')[2]!))].map(name => ({ name, kind: 'dir' as const, size: 0, mtimeMs: 0, isLink: false })),
  }))
  on('fs.read', (_$, e) => {
    const hit = Object.keys(files).find(k => e.path === k || e.path.endsWith(`/${k}`))
    const text = hit === undefined ? undefined : files[hit]
    if (text === undefined) throw new Error(`ENOENT: ${e.path}`)
    return { value: text }
  })
}

export const stateFiles = (state: ChangeState, activity?: Activity, change = 'demo'): Record<string, string> => ({
  [`rpir/changes/${change}/.local/state.json`]: JSON.stringify(state),
  ...(activity === undefined ? {} : { [`rpir/changes/${change}/.local/activity.json`]: JSON.stringify(activity) }),
})

export type Kit = {
  clock: ReturnType<typeof mock.clock>
  files: Record<string, string | undefined>
  opened: string[]
  /** Open pane ids → isPlaced, answering ui.panes. */
  panes: Map<string, boolean>
  /** What the next ui.open answers: false = waiting (terminal too narrow). */
  placesOnOpen: boolean
  invalidations: () => number
  viewed: string[]
  toasts: string[]
  /** Latest value written to each of the plugin's $.state keys. */
  states: Map<string, unknown>
}

export function setupKit(on: On, files: Record<string, string | undefined>): Kit {
  let invalidations = 0
  const kit: Kit = {
    clock: mock.clock(on, { now: Date.parse('2026-12-01T10:00:10Z') }),
    files, opened: [], panes: new Map(), placesOnOpen: true, viewed: [], toasts: [],
    invalidations: () => invalidations, states: new Map(),
  }
  on('state.set', async (_$, e, next) => {
    const result = await next(e)
    if (e.plugin === 'kentra-rpir') kit.states.set(e.key, e.value)
    return result
  })
  serve(on, files)
  on('command.register', () => ({ value: undefined }) as never)
  on('ui.panes', () => ({
    value: [...kit.panes].map(([id, isPlaced]) => ({ id, title: 'kentra-rpir', isShown: isPlaced, isFocused: false, isPlaced })),
  }))
  on('ui.open', (_$, e) => {
    kit.opened.push(e.id)
    kit.panes.set(e.id, kit.placesOnOpen)
    return {
      value: kit.placesOnOpen
        ? { isPlaced: true }
        : { isPlaced: false, reason: 'unasked pane waits below 144 columns (now 100)' },
    }
  })
  on('ui.close', (_$, e) => { kit.panes.delete(e.id); return { value: undefined } })
  on('ui.invalidate', () => { invalidations += 1; return { value: undefined } })
  on('ui.toast', (_$, e) => { kit.toasts.push(JSON.stringify(e)); return { value: undefined } })
  on('ui.view', (_$, e) => { kit.viewed.push(String((e as { agentId?: string }).agentId)); return { value: undefined } as never })
  on('turn.complete', (_$, e) => ({ text: e.answer }))
  on('session.start', async (_$, e) => ({ cwd: e.cwd }))
  return kit
}

export const PANE_PROPS = {
  title: 'kentra-rpir', isFocused: false, bodyColumns: 80, placement: 'dock',
  scroll: { offset: 0, bodyRows: 80 }, view: {},
} as const
export const START = { cwd: '/repo', surface: 'terminal', isInteractive: true } as const
export const RUN_GRAPH = {
  command: 'rpir-graph', args: '', origin: { kind: 'composer' }, presentation: { isFullscreen: true, columns: 160 },
} as const
export const MAIN_TURN = { answer: 'ok', durationMs: 1, isAborted: false, turnId: 'main-1', reason: 'answer' } as const
