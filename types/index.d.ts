export type Status =
  | 'waiting' | 'ready' | 'implementing' | 'implemented' | 'failed'
  | 'fixing' | 'done' | 'blocked' | 'waiting-on-user'

/** One milestone of the change; dependsOn holds slugs. */
export type PlanMilestone = { number: number; slug: string; goal: string; dependsOn: string[]; repo?: string }

/** The fields of the CLI's state.json the pane reads. */
export type ChangeState = {
  schema: number
  change: string
  title: string
  status: string
  updatedAt: string
  milestones: Record<string, {
    number: number; goal: string; repo: string; dependsOn: string[]; status: Status
    iterations: number
    ms: { implementing: number; fixing: number }
    startedAt: string; doneAt: string; blockedReason: string; agents: string[]
  }>
  agents: Record<string, {
    milestone: string; role: 'implementer'; rounds: number
    startedAt: string; stoppedAt: string; outcome: string
  }>
}
/** activity.json: each agent's last tool call. */
export type Activity = { agents: Record<string, { tool: string; summary: string; at: string }> }

/** Per-milestone numbers the layout draws. */
export type MilestoneView = {
  status: Status
  implMs: number
  fixMs: number
  iterations: number
  wallMs: number | null   // startedAt → doneAt; null until done
  currentTool: string | null
  runningAgentId: string | null
  lastAgentId: string | null
}

/** The run's clock for the pane header and band: `running` while any
 *  agent runs (elapsed counts to now); otherwise `done` when every
 *  milestone is done, else `idle` (elapsed stops at the state's last update). */
export type RunClock = { phase: 'running' | 'idle' | 'done'; elapsedMs: number }

/** One row of the drawn graph: gutter (lane characters) + body. */
export type Row = {
  key: string
  gutter: string
  body: string
  slug: string | null       // the box this row belongs to, if any
  isHeader: boolean         // the box's header line, drawn as a Button
  status: Status | null
}

declare module 'claude-code' {
  interface PluginState {
    'kentra-rpir': {
      selection: string | null
      isPaneOpen: boolean
    }
  }
}
