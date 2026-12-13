import type { EngineInterface } from 'claude-code'

import type { Activity, ChangeState, MilestoneView, PlanMilestone, RunClock, Status } from '../types'

const STATUSES: Status[] = [
  'waiting', 'ready', 'implementing', 'implemented', 'verifying', 'failed',
  'fixing', 'passed', 'done', 'blocked', 'waiting-on-user',
]

function joinPath(root: string, path: string): string {
  if (path.startsWith('/')) return path
  return `${root.replace(/\/+$/, '')}/${path.replace(/^\.\//, '')}`
}

// A backticked path is taken whole (the templates put the worktree in
// backticks, so a path with spaces survives); elsewhere a path ends at
// whitespace or punctuation.
const QUOTED_PATH = /`(\/[^`\n]+)`/g
const ABSOLUTE_PATH = /(?:^|[\s'"(=*[:>{])(\/[^\s`'"<>()|;&,\]]+)/g
const FILE_NAME = /\.[A-Za-z0-9]{1,6}$/
const MAX_CANDIDATES = 64

/** The directories a project root may be, most likely first: each absolute
 *  path in `hints` (the session's directory, the dispatch prompts' worktree
 *  paths, newest first) and every directory above it, then the session's
 *  root, then `children` (the root's subdirectories). A session started above
 *  the project (a folder of several repositories) reaches the project only
 *  through the hints or the children: a shell `cd` does not move its root.
 *  Top-level folders (`/Users`) and file names are never candidates. */
export function candidateRoots(root: string, hints: readonly string[], children: readonly string[] = []): string[] {
  const out: string[] = []
  // The cap bounds the hints only: the root and its children always count.
  const add = (dir: string, capped = true) => {
    const d = dir.replace(/\/+$/, '')
    if (d !== '' && !out.includes(d) && (!capped || out.length < MAX_CANDIDATES)) out.push(d)
  }
  const addPath = (path: string) => {
    const parts = path.replace(/[.:*!?]+$/, '').split('/').filter((x) => x !== '')
    const leaf = parts[parts.length - 1] ?? ''
    for (let i = FILE_NAME.test(leaf) ? parts.length - 1 : parts.length; i >= 2; i--) {
      add(`/${parts.slice(0, i).join('/')}`)
    }
  }
  for (const hint of hints) {
    for (const m of hint.matchAll(QUOTED_PATH)) addPath(m[1] ?? '')
    for (const m of hint.matchAll(ABSOLUTE_PATH)) addPath(m[1] ?? '')
  }
  add(root, false)
  for (const child of children) add(joinPath(root, child), false)
  return out
}

export function parseState(text: string): ChangeState | null {
  try {
    const v = JSON.parse(text) as ChangeState | null
    return v !== null && typeof v === 'object' && v.schema === 1 ? v : null
  } catch {
    return null
  }
}

export function parseActivity(text: string): Activity {
  try {
    const v = JSON.parse(text) as Activity | null
    if (v !== null && typeof v === 'object' && v.agents !== null && typeof v.agents === 'object') return v
  } catch {
    // no activity yet
  }
  return { agents: {} }
}

/** The change being implemented (newest update among several), else the newest. */
export function pickChange(states: readonly ChangeState[]): ChangeState | null {
  const newest = (list: readonly ChangeState[]) =>
    list.reduce<ChangeState | null>((best, s) => (best === null || s.updatedAt > best.updatedAt ? s : best), null)
  return newest(states.filter(s => s.status === 'implementing')) ?? newest(states)
}

/** Over the roots in candidate order: the newest implementing change in any
 *  root, else the first root's pick. A parent repository's idle change must
 *  not hide a child repository's running one. */
export function pickAcross<T extends { state: ChangeState }>(perRoot: ReadonlyArray<readonly T[]>): T | null {
  const all = perRoot.flat()
  const running = pickChange(all.filter(f => f.state.status === 'implementing').map(f => f.state))
  if (running !== null) return all.find(f => f.state === running)!
  for (const found of perRoot) {
    const state = pickChange(found.map(f => f.state))
    if (state !== null) return found.find(f => f.state === state)!
  }
  return null
}

async function statesIn($: EngineInterface, root: string): Promise<Array<{ state: ChangeState; dir: string }>> {
  const out: Array<{ state: ChangeState; dir: string }> = []
  let names: string[]
  try {
    names = (await $.fs.list(joinPath(root, 'rpir/changes'))).filter(e => e.kind === 'dir').map(e => e.name)
  } catch {
    return out
  }
  for (const name of names) {
    const dir = joinPath(root, `rpir/changes/${name}/.local`)
    try {
      const state = parseState(await $.fs.read(`${dir}/state.json`))
      if (state !== null) out.push({ state, dir })
    } catch {
      // a change with no state yet
    }
  }
  return out
}

let projectRoot: string | null = null

/** The picked change's state and activity, read from disk each call; null when none is found. */
export async function loadRun($: EngineInterface): Promise<{ state: ChangeState; activity: Activity } | null> {
  try {
    const root = await $.session.root()
    const hints: string[] = []
    try {
      hints.push(await $.session.cwd())
    } catch {
      // the root alone
    }
    let children: string[] = []
    try {
      children = (await $.fs.list(root)).filter(e => e.kind === 'dir' && !e.name.startsWith('.')).map(e => e.name)
    } catch {
      // no listing: the root and the cwd only
    }
    const candidates = candidateRoots(root, hints, children)
    if (projectRoot !== null) candidates.unshift(projectRoot)
    const perRoot = await Promise.all(
      candidates.map(async root => (await statesIn($, root)).map(f => ({ ...f, root }))),
    )
    const picked = pickAcross(perRoot)
    projectRoot = picked?.root ?? null
    if (picked === null) return null
    let activity: Activity = { agents: {} }
    try {
      activity = parseActivity(await $.fs.read(`${picked.dir}/activity.json`))
    } catch {
      // no activity yet
    }
    return { state: picked.state, activity }
  } catch {
    return null
  }
}

export function isRunning(a: ChangeState['agents'][string]): boolean {
  return a.startedAt !== '' && (a.stoppedAt === '' || Date.parse(a.stoppedAt) < Date.parse(a.startedAt))
}

export function viewsOf(state: ChangeState, activity: Activity, now: number): Record<string, MilestoneView> {
  const views: Record<string, MilestoneView> = {}
  for (const [slug, m] of Object.entries(state.milestones)) {
    const runningAgentId = m.agents.find(id => state.agents[id] !== undefined && isRunning(state.agents[id]!)) ?? null
    const running = runningAgentId === null ? null : state.agents[runningAgentId]!
    const act = runningAgentId === null ? undefined : activity.agents[runningAgentId]
    const ms = { ...m.ms }
    // The open phase is not in ms until the milestone leaves it.
    if (running !== null) {
      const live = now - Date.parse(running.startedAt)
      if ((m.status === 'implementing' || m.status === 'fixing') && running.role === 'lead') ms[m.status] += live
      else if (m.status === 'verifying' && running.role === 'verifier') ms.verifying += live
    }
    views[slug] = {
      status: m.status,
      implMs: ms.implementing,
      verifyMs: ms.verifying,
      fixMs: ms.fixing,
      leadRounds: m.leadRounds,
      verifyRounds: m.verifyRounds,
      wallMs: m.status === 'done' && m.startedAt !== '' && m.doneAt !== '' ? Date.parse(m.doneAt) - Date.parse(m.startedAt) : null,
      currentTool: act === undefined ? null : act.summary === '' ? act.tool : `${act.tool}: ${act.summary}`,
      runningAgentId,
      lastAgentId: m.agents[m.agents.length - 1] ?? null,
    }
  }
  return views
}

export function milestonesOf(state: ChangeState): PlanMilestone[] {
  return Object.entries(state.milestones).map(([slug, m]) => ({
    slug, number: m.number, goal: m.goal, dependsOn: m.dependsOn,
    ...(m.repo !== '' && m.repo !== '.' ? { repo: m.repo } : {}),
  }))
}

export function countByStatus(views: Record<string, MilestoneView>): Record<Status, number> {
  const counts = Object.fromEntries(STATUSES.map(s => [s, 0])) as Record<Status, number>
  for (const v of Object.values(views)) counts[v.status] += 1
  return counts
}

export function runClock(state: ChangeState, now: number): RunClock {
  const isRunningNow = Object.values(state.agents).some(isRunning)
  const list = Object.values(state.milestones)
  const phase = isRunningNow ? 'running' : list.length > 0 && list.every(m => m.status === 'done') ? 'done' : 'idle'
  const starts = list.map(m => Date.parse(m.startedAt)).filter(t => !Number.isNaN(t))
  const elapsedMs = starts.length === 0 ? 0 : Math.max(0, (isRunningNow ? now : Date.parse(state.updatedAt)) - Math.min(...starts))
  return { phase, elapsedMs }
}
