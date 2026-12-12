import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register, Timer } from 'claude-code'

import type { ChangeState, Status } from '../types'
import { bandLine, headerLine, layoutGraph } from './layout'
import { headerSlugs, isArrowScroll, nextSelection } from './nav'
import { countByStatus, isRunning, loadRun, milestonesOf, runClock, viewsOf } from './state'

const PANE = 'rpir-graph'
const TITLE = 'kentra-rpir'
/** Engine keybinding action the band's button borrows (spec P7). */
const TOGGLE_ACTION: string | undefined = 'app:toggleDiffPreSession'

const selectionAtom = atom({ plugin: 'kentra-rpir', key: 'selection' } as const, null)
const paneAtom = atom({ plugin: 'kentra-rpir', key: 'isPaneOpen' } as const, false)

let ticker: Timer | null = null
let last: ChangeState | null = null
let hasAutoOpened = false

const qualifiesForTicker = (state: ChangeState | null): boolean =>
  state !== null && (state.status === 'implementing' || Object.values(state.agents).some(isRunning))

function ensureTicker($: EngineInterface): void {
  if (ticker !== null) return
  ticker = $.clock.every(1000, () => { void tick($) })
}

async function tick($: EngineInterface): Promise<void> {
  // Reloaded here: with no pane drawn, no render would update `last`.
  last = (await loadRun($))?.state ?? null
  if (!qualifiesForTicker(last)) {
    ticker?.cancel()
    ticker = null
    return
  }
  $.ui.invalidate('ui.render')
}

/** Loads the run, remembers it for the ticker, and opens the pane unasked once while an implementation is going. */
async function refresh($: EngineInterface): Promise<void> {
  const run = await loadRun($)
  last = run?.state ?? null
  if (qualifiesForTicker(last)) ensureTicker($)
  if (last === null || hasAutoOpened || last.status !== 'implementing') return
  if (Object.values(last.milestones).every(m => m.status === 'done')) return
  hasAutoOpened = true
  await autoOpen($)
}

/** M1's rule: decide from the engine's record of open panes, which
 *  survives a module reload; isPaneOpen is only a cache of the outcome.
 *  A pane waiting undrawn (isPlaced false) counts as not open, so the
 *  person's open places it instead of closing it (spec req 19). */
async function togglePane($: EngineInterface): Promise<'opened' | 'closed'> {
  const isUp = (await $.ui.panes()).some(pane => pane.id === PANE && pane.isPlaced)
  if (isUp) {
    await $.ui.close({ id: PANE })
    await update($, paneAtom, () => false)
    return 'closed'
  }
  const opened = await $.ui.open({ id: PANE, title: TITLE })
  await update($, paneAtom, () => opened.isPlaced)
  return 'opened'
}

/** The unasked open when an implementation is first seen: placed from 144 columns,
 *  waits undrawn below that (no inline fallback drawn by the mod). */
async function autoOpen($: EngineInterface): Promise<void> {
  try {
    if ((await $.ui.panes()).some(pane => pane.id === PANE)) return
    const opened = await $.ui.open({ id: PANE, title: TITLE })
    await update($, paneAtom, () => opened.isPlaced)
  } catch {
    // no surface: the band and /rpir-graph still work
  }
}

async function openTranscript($: EngineInterface, state: ChangeState, slug: string, agentId: string | null): Promise<void> {
  if (agentId === null) {
    $.ui.toast(`M${state.milestones[slug]?.number ?? '?'} has not been dispatched yet`)
    return
  }
  await $.ui.view({ agentId })
}

/** Colour of a status's box (spec requirement 13). Exported for the wiring test. */
export function styleOf(status: Status | null): { color?: string; dimColor?: boolean } {
  switch (status) {
    case 'implementing':
    case 'verifying':
    case 'fixing':
    case 'implemented': return { color: '#5FAFFF' }
    case 'passed':
    case 'done': return { color: 'success' }
    case 'waiting': return { dimColor: true }
    case 'failed':
    case 'waiting-on-user': return { color: 'warning' }
    case 'blocked': return { color: 'error' }
    default: return {}
  }
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    await $.command.register({ name: PANE, description: 'Toggle the kentra-rpir milestone graph pane' })
    const result = await next(e)
    try {
      await refresh($)
    } catch {
      // the pane never breaks the session
    }
    return result
  })

  on('command.run', { command: PANE }, async $ => {
    const done = await togglePane($)
    return { text: `Milestone graph pane ${done}.` }
  })

  on('ui.close', { id: PANE }, async ($, e, next) => {
    await update($, paneAtom, () => false)
    return next(e)
  })

  on('turn.complete', async ($, e, next) => {
    if (e.agentId === undefined) {
      try {
        await refresh($)
        $.ui.invalidate('ui.render')
      } catch {
        // the pane never breaks a turn
      }
    }
    return next(e)
  })

  on('ui.scroll', { component: 'Pane', requestId: PANE }, async ($, e, next) => {
    if (!isArrowScroll({ origin: e.origin.kind, by: e.by, pointer: e.pointer })) return next(e)
    const run = await loadRun($)
    if (run === null) return next(e)
    const slug = nextSelection(headerSlugs(milestonesOf(run.state)), await read($, selectionAtom), e.by > 0 ? 1 : -1)
    if (slug === null) return next(e)
    await update($, selectionAtom, () => slug)
    const key = `m-${slug}`
    // Not awaited: the test kit has no ui.focus implementation, and an
    // awaited rejection would make the engine skip this hook (spike E1).
    void $.ui.focus({ requestId: PANE, key })
      .then(() => $.ui.scroll({ to: { key }, in: PANE }))
      .catch(() => undefined)
    return {}
  })

  on('ui.focus', { component: 'Pane', requestId: PANE }, async ($, e, next) => {
    const result = await next(e)
    const element = e.element
    if (e.origin.kind === 'person' && result.deny === undefined && element?.startsWith('m-')) {
      await update($, selectionAtom, () => element.slice(2))
    }
    return result
  })

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const { Box, Text, Button } = $.ui.resolve(e)
    const run = await loadRun($)
    last = run?.state ?? null
    if (qualifiesForTicker(last)) ensureTicker($)
    if (run === null) {
      return (
        <Box flexDirection="column">
          <Text dimColor>No implement run found.</Text>
          <Text dimColor>The pane draws rpir/changes/&lt;change&gt;/.local/state.json.</Text>
        </Box>
      )
    }
    const { state, activity } = run
    const now = await $.clock.now()
    const width = Math.max(40, e.props.bodyColumns)
    const views = viewsOf(state, activity, now)
    const rows = layoutGraph(milestonesOf(state), views, width)
    return (
      <Box flexDirection="column">
        <Text dimColor wrap="truncate-end">
          {headerLine(state.title || state.change, countByStatus(views), runClock(state, now), width)}
        </Text>
        {rows.map(row => (
          <Box key={row.key} flexDirection="row">
            {row.gutter !== '' && <Text dimColor wrap="truncate-end">{row.gutter}</Text>}
            {row.isHeader && row.slug !== null ? (
              <Button
                key={`m-${row.slug}`}
                plain
                onPress={() => {
                  const v = views[row.slug!]
                  void openTranscript($, state, row.slug!, v?.runningAgentId ?? v?.lastAgentId ?? null)
                }}
              >
                <Text {...styleOf(row.status)}>{row.body}</Text>
              </Button>
            ) : (
              <Text {...styleOf(row.status)} wrap="truncate-end">{row.body}</Text>
            )}
          </Box>
        ))}
      </Box>
    )
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    const run = await loadRun($)
    if (run === null || e.props.hasSurvey) return next(e)
    const { Box, Text, Button } = $.ui.resolve(e)
    const views = viewsOf(run.state, run.activity, await $.clock.now())
    const width = Math.max(20, e.props.bodyColumns - 10)
    return (
      <Box flexDirection="row">
        <Text dimColor wrap="truncate-end">{bandLine(milestonesOf(run.state), views, width)} </Text>
        <Button
          key="rpir-toggle"
          label="graph"
          {...(TOGGLE_ACTION === undefined ? {} : { action: TOGGLE_ACTION })}
          onPress={() => { void togglePane($) }}
        />
      </Box>
    )
  })
}
