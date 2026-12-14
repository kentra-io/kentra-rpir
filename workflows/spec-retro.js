export const meta = {
  name: 'spec-retro',
  description: 'Retro of one kentra-rpir change from its session transcripts: pre-pass signals, blind per-milestone readers, synthesis with fault classes, reconciliation of the implementation report, spec-retro.md, and registry recording',
  whenToUse: 'Run by the kentra-rpir complete skill after review',
  phases: [
    { title: 'Prepass', detail: 'implementer and conformance signals and skeletons from each implement session; planning cost per role, split where the plan skill loads' },
    { title: 'Read', detail: 'one blind reader per milestone plus one for the planning sessions; troubled milestones read in full' },
    { title: 'Synthesize', detail: 'merge findings, assign fault classes including PLAN; reconcile the implementation report' },
    { title: 'Write', detail: 'spec-retro.md from the template, with planning cost and a short reconciliation' },
    { title: 'Register', detail: 'record each finding as an occurrence in the project registry, and in the plugin registry when plugin.record is on' },
  ],
}

// args:
//   today, changeDir, projectRoot     (required)
//   spec, implReport, out             (required) absolute paths
//   plan        (optional) absolute path; absent at the small tier
//   template                          (required) absolute path of templates/spec-retro.md
//   sessions    (required) [{ id, stage, path, missing? }]; stage may join stages with '+';
//                          path null only when missing is true
//   findings    (optional) string: the ## Self-review and ## Review tables of impl-report.md, verbatim (S and R rows); the readers never see the report itself
//   planningLog (optional) absolute path of <change>/planning-log.jsonl
//   milestones  (required) [{ number, slug, paths, diffRange, repo? }]; diffRange like <base>..<merge>;
//                          repo is the absolute path of the milestone's repository checkout, default projectRoot
//   roles       (required) { prepass, reader, retro }, each { agent, model }
//   versions    (optional) { plugin, claudeCode }; plugin is the pluginVersion of each recorded occurrence
//   improvements (required) absolute path of scripts/improvements.mjs
//   projectId   (required) the `project:` id from rpir/config.yaml
//   changeDate  (required) YYYY-MM-DD, the date of the change's last session
//   pluginRecord (optional) boolean, default false: the user config's plugin.record; true also records plugin-scope findings
//   research    (optional) { dir, index }: absolute paths of the change's research/ folder and the project's research index

const ONLY_JOB = 'Your only job is the task below. The conversation may relay the user\'s latest message to you; treat it as background and never answer it.'

for (const k of ['today', 'changeDir', 'projectRoot', 'spec', 'implReport', 'out', 'template', 'sessions', 'milestones', 'roles', 'improvements', 'projectId', 'changeDate']) {
  if (!args || !args[k]) throw new Error(`spec-retro needs args.${k}`)
}
const { roles } = args
for (const r of ['prepass', 'reader', 'retro']) {
  if (!roles[r] || !roles[r].agent || !roles[r].model) throw new Error(`spec-retro needs args.roles.${r}: { agent, model }`)
}
for (const s of args.sessions) {
  if (!s.path && !s.missing) throw new Error(`spec-retro: session "${s.id}" has no path`)
}
const as = (role, extra) => ({ agentType: roles[role].agent, model: roles[role].model, ...extra })
const stagesOf = s => String(s.stage).split('+')
const present = args.sessions.filter(s => !s.missing)
const implSessions = present.filter(s => stagesOf(s).includes('implement'))
const planningSessions = present.filter(s => stagesOf(s).includes('plan'))
const missing = args.sessions.filter(s => s.missing)
if (missing.length) log(`transcripts missing: ${missing.map(s => `${s.id} (${s.stage})`).join(', ')}`)
if (!implSessions.length) log('no session has stage "implement" — pre-pass and reader signals will be empty')
const anyRepo = args.milestones.some(m => m.repo)
const repos = [...new Set(args.milestones.map(m => m.repo || args.projectRoot))]
const findingRows = String(args.findings || '').trim()
const FINDINGS_FACTS = findingRows
  ? `- the Self-review and Review findings recorded for this change (S rows from the self-review, R rows from the user's code review), as facts to look for: where in the session the problem a row names was introduced, and whether an agent saw it and let it pass:\n${findingRows}`
  : '- no Self-review and Review findings are recorded for this change'
const milestoneList = args.milestones.map(m => `M${m.number} ${m.slug} — paths ${JSON.stringify(m.paths)}`).join('\n')

// 1. Pre-pass
const sessionDir = s => s.path.replace(/\.jsonl$/, '')

const LAYOUT = dir => `Transcript layout: the session's subagent transcripts, nested ones included, sit flat in ${dir}/subagents/agent-<id>.jsonl. Beside each is agent-<id>.meta.json, e.g. {"agentType":"kentra-rpir:implementer","description":"Implement M2 parser","model":"opus"}; parentAgentId is present only for an agent another subagent dispatched. A Workflow-tool run has a journal ${dir}/workflows/<runId>.json (runId like wf_<id>) with keys including workflowName, startTime (epoch milliseconds), durationMs, totalTokens (the Workflow tool's own count), agentCount and status; the run's agents sit in ${dir}/subagents/workflows/<runId>/agent-<id>.jsonl with a .meta.json each, and are part of that run, not listed one by one. An agent resumed with SendMessage (a SendMessage tool_use whose input.to is its id) continues in the same transcript file. An agent's first user message is its dispatch prompt.
Roles:
- implementer: dispatched by the main session (no parentAgentId), description \`Implement M<n> <slug>\`, prompt line 1 "You are implementing milestone M<n> \`<slug>\` of the change "<title>"."; its hand-backs carry STATUS: DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT or BLOCKED. Each further iteration (a failed milestone check or guidance from the orchestrator) is a SendMessage resume of the same implementer; a fresh \`Implement M<n> <slug>\` dispatch replaces an unreachable one. The orchestrator runs the milestone check itself, in its own transcript. A milestone \`conformance-fixes\` or \`conformance-fixes-<repo>\` is built the same way.
- conformance: agentType kentra-rpir:conformance, description \`Conformance <repo>\`, prompt line 1 "You are checking the conformance of the change "<title>" in <repo>."; one per repository, after the last milestone.
- research job: description \`research <job id>: <report name>\`, agentType ending lookup (fact job), spike (premise) or researcher (survey); a fact job's prompt has no "Report:" line and its report is <research dir>/<report name>.md, written by the main session, while spike and researcher prompts carry a "Report: write it to <path>" line. A lookup or spike-reasoner nested in a job has parentAgentId = the job's agent.
- reviewer: agentType ending reviewer, description \`Review <name>\`; prompt line 1 contains "a full review" or "a diff review".
- anything else: other.`

const FRESH_TOKENS = 'Fresh tokens are the sum of usage.input_tokens + usage.cache_creation_input_tokens + usage.output_tokens over assistant messages, counting each message.id once, from its last transcript line (a message spans several lines and its output_tokens grows across them). Time (agentMs, wallMs) runs from the first to the last timestamp of the transcript or transcripts concerned.'

const PREPASS_SCHEMA = {
  type: 'object',
  properties: {
    claudeCodeVersion: { type: 'string' },
    compactions: { type: 'number' },
    orchestrator: { type: 'object', properties: { freshTokens: { type: 'number' }, wallMs: { type: 'number' } } },
    milestones: { type: 'array', items: { type: 'object', properties: {
      slug: { type: 'string' },
      iterations: { type: 'number' },
      implementers: { type: 'number' },
      writesOutsidePaths: { type: 'array', items: { type: 'string' } },
      testRuns: { type: 'number' },
      errors: { type: 'number' },
      blocked: { type: 'boolean' },
      wallMs: { type: 'number' },
      agents: { type: 'array', items: { type: 'object', properties: {
        role: { type: 'string', enum: ['implementer', 'other'] },
        id: { type: 'string' }, description: { type: 'string' }, parentId: { type: 'string' }, model: { type: 'string' },
        transcript: { type: 'string' }, freshTokens: { type: 'number' }, agentMs: { type: 'number' },
      }, required: ['role', 'transcript'] } },
    }, required: ['slug', 'iterations', 'implementers', 'writesOutsidePaths', 'testRuns', 'errors', 'blocked'] } },
    conformance: { type: 'array', items: { type: 'object', properties: {
      id: { type: 'string' }, description: { type: 'string' }, repo: { type: 'string' }, model: { type: 'string' },
      transcript: { type: 'string' }, freshTokens: { type: 'number' }, agentMs: { type: 'number' },
    }, required: ['description', 'transcript'] } },
    skeletons: { type: 'array', items: { type: 'object', properties: {
      slug: { type: 'string' },
      events: { type: 'array', items: { type: 'object', properties: { ref: { type: 'string' }, event: { type: 'string' } }, required: ['ref', 'event'] } },
    }, required: ['slug', 'events'] } },
  },
  required: ['milestones', 'skeletons'],
}

const PLANNING_SCHEMA = {
  type: 'object',
  properties: {
    id: { type: 'string' },
    stages: { type: 'string' },
    planStartRef: { type: 'string' },
    main: { type: 'object', properties: {
      beforePlan: { type: 'object', properties: { freshTokens: { type: 'number' }, wallMs: { type: 'number' } } },
      planStage: { type: 'object', properties: { freshTokens: { type: 'number' }, wallMs: { type: 'number' } } },
    } },
    agents: { type: 'array', items: { type: 'object', properties: {
      role: { type: 'string', enum: ['reviewer', 'lookup', 'spike', 'researcher', 'spike-reasoner', 'workflow', 'other'] },
      runId: { type: 'string' },
      mode: { type: 'string', enum: ['full', 'diff'] },
      job: { type: 'string' }, parentId: { type: 'string' },
      part: { type: 'string', enum: ['before plan', 'plan stage'] },
      description: { type: 'string' }, model: { type: 'string' }, transcript: { type: 'string' }, report: { type: 'string' },
      freshTokens: { type: 'number' }, workflowTokens: { type: 'number' }, agentMs: { type: 'number' },
    }, required: ['role', 'part'] } },
    questionRounds: { type: 'number' },
    statusResets: { type: 'array', items: { type: 'object', properties: {
      from: { type: 'string' }, to: { type: 'string' }, ref: { type: 'string' },
    } } },
  },
  required: ['id', 'planStartRef', 'agents', 'questionRounds', 'statusResets'],
}

phase('Prepass')
const prepassResults = await parallel([
  ...implSessions.map(s => () => agent(`${ONLY_JOB}

Extract signals from an implementation session. The orchestrator transcript is ${s.path}.

${LAYOUT(sessionDir(s))}

Milestones:
${milestoneList}

For each milestone, list every agent of it (role, id, description, parentId, model, transcript path, freshTokens, agentMs) and count:
- iterations: the SendMessage resumes of its implementers
- implementers: its fresh \`Implement M<n> <slug>\` dispatches, a replacement included
- errors and non-zero exits, and test runs, across its agents and the orchestrator's check runs for it
Also list files written outside its paths. Mark it blocked when no "Merge M<n>" merge (git merge --no-ff … -m "Merge M<n> …") happened. wallMs runs across its agents' transcripts. ${FRESH_TOKENS} For the orchestrator transcript itself, give orchestrator.freshTokens and orchestrator.wallMs. List every conformance agent in \`conformance\` (id, description, repo, model, transcript path, freshTokens, agentMs). Record the Claude Code version (the "version" field on transcript lines) and the number of compact_boundary markers.

Then write a skeleton timeline per milestone: one event per dispatch, resume, hand-back (with its STATUS), orchestrator check run (with its pass or fail), error, retry, user message and merge, each with its ref <file>:<line>.

Use jq and grep through Bash; read leniently and skip lines you cannot parse. You are done when every milestone listed above has counts and a skeleton.`,
    as('prepass', { label: `prepass:${s.id}`, phase: 'Prepass', schema: PREPASS_SCHEMA }))),
  ...planningSessions.map(s => () => agent(`${ONLY_JOB}

Extract planning-cost metrics from a planning session. This session's id is "${s.id}" and its stages are "${s.stage}" — copy them verbatim into your report's \`id\` and \`stages\` fields. The main transcript is ${s.path}.

${LAYOUT(sessionDir(s))}

The plan stage starts where the plan skill first loads: a Skill tool_use whose input.skill is "kentra-rpir:plan", or a user message holding <command-name>/kentra-rpir:plan</command-name>. Give that line as planStartRef (<file>:<line>). Work before it is "before plan"; the rest is "plan stage". When the plan skill never loads, everything is plan stage and planStartRef is ''. When the implement (kentra-rpir:implement), self-review (kentra-rpir:self-review), review (kentra-rpir:review) or complete (kentra-rpir:complete) skill loads later in the same session, planning ends there: leave out everything after it.

Report:
- main: the main transcript's own freshTokens and wallMs on each side of planStartRef (beforePlan, planStage)
- agents: every subagent dispatched in planning, with role, mode (reviewer: full or diff), job (a research job's id), parentId, part, description, model, transcript path, report (a spike's or researcher's path from its prompt's "Report:" line; for a fact job <research dir>/<report name>.md from the report name in its description${args.research?.dir ? `, the research dir being ${args.research.dir}` : ''}), freshTokens and agentMs. ${FRESH_TOKENS}
- Workflow-tool runs: report each run started during planning as one agent entry with role "workflow", runId, description = its workflowName, part by line order: the main transcript's Workflow tool_result that names the runId comes before the plan skill's load line ("before plan") or after it ("plan stage"); when no line names it, compare the journal's startTime, in epoch milliseconds, with the load line's ISO timestamp converted to epoch milliseconds (jq: sub("[.][0-9]+Z$";"Z") | fromdateiso8601 * 1000), freshTokens = the fresh-token sum over the agent transcripts in subagents/workflows/<runId>/, workflowTokens = the journal's totalTokens, agentMs = its durationMs. Runs that started after the implement, self-review, review or complete skill loaded are left out like everything else. Do not list a run's own agents separately.
- questionRounds: an assistant turn that calls AskUserQuestion, or whose last text ends in a question, followed by a user message — one round per such exchange
- statusResets: every \`status:\` edit to spec.md or plan.yaml that moves backwards in draft → agreed → planned → implementing → in-review → done, each as { from, to, ref: "<file>:<line>" }

Use jq and grep through Bash; read leniently and skip lines you cannot parse. You are done when every agent in subagents/ and every journal in workflows/ that started before the end of planning is accounted for.`,
    as('prepass', { label: `prepass:planning:${s.id}`, phase: 'Prepass', schema: PLANNING_SCHEMA }))),
])
const prepasses = prepassResults.slice(0, implSessions.length)
const planningPrepasses = prepassResults.slice(implSessions.length)

// Unmeasured cost stays null (not 0): a field no pre-pass reported is unknown,
// not zero. Adds only the operands that are numbers; null + null stays null.
const addCost = (a, b) => (typeof a === 'number' || typeof b === 'number') ? (typeof a === 'number' ? a : 0) + (typeof b === 'number' ? b : 0) : null

const signals = new Map()
const skeletons = new Map()
for (const p of prepasses.filter(Boolean)) {
  for (const m of p.milestones || []) {
    const prev = signals.get(m.slug)
    signals.set(m.slug, prev ? {
      ...prev,
      iterations: prev.iterations + m.iterations,
      implementers: prev.implementers + m.implementers,
      writesOutsidePaths: [...prev.writesOutsidePaths, ...m.writesOutsidePaths],
      testRuns: prev.testRuns + m.testRuns,
      errors: prev.errors + m.errors,
      blocked: prev.blocked && m.blocked,
      agents: [...prev.agents, ...(m.agents || [])],
      wallMs: addCost(prev.wallMs, m.wallMs),
    } : { ...m, agents: m.agents || [], wallMs: addCost(undefined, m.wallMs) })
  }
  for (const sk of p.skeletons || []) skeletons.set(sk.slug, [...(skeletons.get(sk.slug) || []), ...sk.events])
}
const conformanceAgents = prepasses.filter(Boolean).flatMap(p => p.conformance || [])
const claudeCodeVersion = prepasses.find(p => p?.claudeCodeVersion)?.claudeCodeVersion || args.versions?.claudeCode || 'unknown'

const roleTokens = (agents, role) => (agents || []).filter(a => a.role === role).reduce((t, a) => addCost(t, a.freshTokens), null)

const implementation = {
  milestones: args.milestones.map(m => {
    const s = signals.get(m.slug) || {}
    const tokens = { implementers: roleTokens(s.agents, 'implementer') }
    return {
      number: m.number, slug: m.slug, iterations: s.iterations || 0, implementers: s.implementers || 0,
      tokens, freshTokens: tokens.implementers, wallMs: s.wallMs ?? null,
    }
  }),
  conformance: {
    agents: conformanceAgents.length,
    freshTokens: conformanceAgents.reduce((t, a) => addCost(t, a.freshTokens), null),
    wallMs: conformanceAgents.reduce((t, a) => addCost(t, a.agentMs), null),
  },
  orchestrator: prepasses.filter(Boolean).reduce((o, p) => ({
    freshTokens: addCost(o.freshTokens, p.orchestrator?.freshTokens),
    wallMs: addCost(o.wallMs, p.orchestrator?.wallMs),
  }), { freshTokens: null, wallMs: null }),
}

const troubled = s => !s || s.blocked || s.iterations > 0 || s.errors > 0 || s.writesOutsidePaths.length > 0 || s.testRuns === 0

const PARTS = ['before plan', 'plan stage']
const ROLE_LABELS = ['reviewer · full', 'reviewer · diff', 'lookup · fact job', 'lookup · nested', 'spike', 'researcher', 'spike-reasoner', 'workflow', 'other']
const roleLabel = a => a.role === 'reviewer' ? (a.mode === 'diff' ? 'reviewer · diff' : 'reviewer · full')
  : a.role === 'workflow' ? 'workflow'
  : a.role === 'lookup' ? (a.parentId ? 'lookup · nested' : 'lookup · fact job')
  : a.role
const planning = planningPrepasses.map((p, i) => p && { p, s: planningSessions[i] }).filter(Boolean).map(({ p, s }) => {
  const agents = p.agents || []
  const rows = []
  for (const part of PARTS) {
    const main = part === 'before plan' ? p.main?.beforePlan : p.main?.planStage
    rows.push({ part, role: 'main session', count: null, freshTokens: main?.freshTokens ?? null, time: main?.wallMs ?? null })
    for (const label of ROLE_LABELS) {
      const group = agents.filter(a => a.part === part && roleLabel(a) === label)
      if (!group.length) continue
      rows.push({
        part, role: label, count: group.length,
        freshTokens: group.reduce((t, a) => addCost(t, a.freshTokens), null),
        workflowTokens: group.reduce((t, a) => addCost(t, a.workflowTokens), null),
        time: group.reduce((t, a) => addCost(t, a.agentMs), null),
      })
    }
  }
  return {
    id: p.id || s.id, stages: p.stages || s.stage, planStartRef: p.planStartRef, rows,
    reviews: { full: agents.filter(a => a.role === 'reviewer' && a.mode !== 'diff').length, diff: agents.filter(a => a.role === 'reviewer' && a.mode === 'diff').length },
    researchJobs: { fact: agents.filter(a => a.role === 'lookup' && !a.parentId).length, premise: agents.filter(a => a.role === 'spike').length, survey: agents.filter(a => a.role === 'researcher').length },
    reports: agents.map(a => a.report).filter(Boolean),
    questionRounds: p.questionRounds, statusResets: p.statusResets,
  }
})

const models = [...new Set([
  ...[...prepasses, ...planningPrepasses].filter(Boolean).flatMap(p => [...(p.milestones || []).flatMap(m => m.agents || []), ...(p.conformance || []).map(a => ({ ...a, role: 'conformance' })), ...(p.agents || [])]).filter(a => a.model).map(a => `${a.role}: ${a.model}`),
  ...Object.entries(roles).map(([k, v]) => `retro ${k}: ${v.model}`),
])].join(', ')
const implementationJson = JSON.stringify(implementation)

// 2. Blind readers
const READ_SCHEMA = {
  type: 'object',
  properties: {
    milestone: { type: 'string' },
    mode: { type: 'string', enum: ['full', 'skim'] },
    timeline: { type: 'array', items: { type: 'object', properties: { ref: { type: 'string' }, event: { type: 'string' }, decisive: { type: 'boolean' } }, required: ['ref', 'event'] } },
    findings: { type: 'array', items: { type: 'object', properties: {
      summary: { type: 'string' },
      decisive_ref: { type: 'string' },
      wrong_belief: { type: 'string' },
      symptom_ref: { type: 'string' },
      evidence: { type: 'array', items: { type: 'object', properties: { ref: { type: 'string' }, quote: { type: 'string' } }, required: ['ref', 'quote'] } },
    }, required: ['summary', 'evidence'] } },
    went_well: { type: 'array', items: { type: 'string' } },
    research: { type: 'array', items: { type: 'object', properties: {
      report: { type: 'string' }, kind: { type: 'string' }, verdict: { type: 'string' }, confidence: { type: 'string' }, restsOn: { type: 'string' }, note: { type: 'string' },
    }, required: ['report'] } },
  },
  required: ['milestone', 'mode', 'timeline', 'findings', 'went_well'],
}

phase('Read')
const planningDirs = planningSessions.map(sessionDir).join(' or ') || '(no planning session)'
const implDirs = implSessions.map(sessionDir).join(' or ') || '(no implement session)'

const planningRead = () => agent(`${ONLY_JOB}

MODE: full

You are a blind reader for the planning sessions (the plan stage) of the change in ${args.changeDir}. You have not seen what the implementing agents said about their own work, and you must not look for it — do not open the implementation report in the change folder. The research reports are readable.

${LAYOUT(planningDirs)}

Read:
- the planning log first, and the planning transcripts in place where the log is not enough: ${args.planningLog || '(no planning log given)'}${planningSessions.length ? `; transcripts ${planningSessions.map(x => x.path).join(', ')}` : ''}
- the spec: ${args.spec}, with its Premises table and its <!-- writer-gaps --> comment
${args.plan ? `- the plan: ${args.plan}, with its \`# premises:\` and \`# writerGaps:\` blocks` : '- no plan file: a small-tier change'}
${args.research?.dir ? `- the research reports: ${args.research.dir}` : ''}
${args.research?.index ? `- the research index: ${args.research.index}` : ''}
- the planning cost: ${JSON.stringify(planning)}
${FINDINGS_FACTS}

Look for:
- work before the plan skill that belonged in the stage, or was wasted
- Workflow-tool runs before the plan skill and what they cost
- research sized wrong; research re-run though the index held a settled row at the same version; experiments or a spike-reasoner on a normal premise
- a spec Premises row that disagrees with its report's Conclusion; a Conclusion resting only on a vendor benchmark or secondary summary; a refuted or unverified premise not taken to the user
- a gap the joint review should have caught; a substantive edit with no diff review
- status resets; questions the user had to ask

Fill \`research\` with one entry per research report: report path, kind (fact, premise or survey), verdict, confidence, what its Conclusion rests on, and a note.

Report milestone as "planning". Every claim cites <file>:<line> and a short verbatim quote. Note what went well. You are done when the timeline is written and every finding has evidence.`,
  as('reader', { label: 'read:planning', phase: 'Read', schema: READ_SCHEMA }))

const reads = await parallel([
  ...args.milestones.map(m => () => {
    const s = signals.get(m.slug)
    const mode = troubled(s) ? 'full' : 'skim'
    const agentList = s?.agents?.length
      ? s.agents.map(x => ({ role: x.role, description: x.description, transcript: x.transcript }))
      : (implSessions.length ? implSessions.map(x => x.path) : 'no transcript')
    return agent(`${ONLY_JOB}

MODE: ${mode}

You are a blind reader for milestone M${m.number} ${m.slug} of the change in ${args.changeDir}. You have not seen what the implementing agents said about their own work, and you must not look for it — do not open the implementation report in the change folder. The research reports are readable.

${LAYOUT(implDirs)}

Read:
- the spec: ${args.spec}
- ${args.plan ? `the plan: ${args.plan} (milestone ${m.slug})` : `no plan file: a small-tier change, the spec is the whole contract; the milestone's paths are ${JSON.stringify(m.paths)}`}
- the diff: \`git -C ${m.repo || args.projectRoot} diff ${m.diffRange}\`
- the signals: ${JSON.stringify(s || 'none — the pre-pass found nothing for this milestone')}
- the skeleton timeline: ${JSON.stringify(skeletons.get(m.slug) || [])}
- the milestone's agents (role, description, transcript): ${JSON.stringify(agentList)}
${FINDINGS_FACTS}
${args.planningLog ? `- the planning log, when a finding may trace back to the spec or plan: ${args.planningLog}` : ''}

${mode === 'full'
      ? `Read the transcripts in full. Read the implementer's dispatch prompt and each SendMessage resume message to it; a wrong belief often starts there. Write the timeline. For every failure, retry or deviation, find the decisive point: the earliest step where an agent acted on a wrong belief, working back from the first visible symptom. When a finding traces to a premise, cite the research report the spec's Premises row links${args.research?.dir ? ` (reports are in ${args.research.dir})` : ''}.`
      : `The signals look clean. Read the skeleton and the diff. For each orchestrator check run in the skeleton, read the transcript at its ref: the command, its exit status and about 20 lines of its output, not the whole transcript. Confirm the check ran the named tests and the diff does what the criteria say. A passing check can still be a lucky pass. Read in full only if something does not add up.`}

Every claim cites <file>:<line> and a short verbatim quote. Note what went well. You are done when the timeline is written and every finding has evidence.`,
      as('reader', { label: `read:${m.slug}`, phase: 'Read', schema: READ_SCHEMA }))
  }),
  planningRead,
])

const nullReads = args.milestones.filter((m, i) => !reads[i])
if (nullReads.length) log(`no read for: ${nullReads.map(m => m.slug).join(', ')}`)
if (nullReads.length === args.milestones.length) throw new Error('spec-retro: every blind reader returned no result')

// 3. Synthesis and reconciliation, in parallel
const SYNTH_SCHEMA = {
  type: 'object',
  properties: {
    outcome: { type: 'string' },
    findings: { type: 'array', items: { type: 'object', properties: {
      id: { type: 'string' },
      class: { type: 'string', enum: ['SPEC', 'PLAN', 'SKILL', 'PROCESS', 'ENV', 'MODEL'] },
      summary: { type: 'string' },
      decisive_ref: { type: 'string' },
      made_sense: { type: 'string' },
      severity: { type: 'string', enum: ['high', 'medium', 'low'] },
      scope: { type: 'string', enum: ['project', 'plugin'] },
      count: { type: 'number' },
      wallMinutes: { type: 'number' },
      tokens: { type: 'number' },
      userInterventions: { type: 'number' },
      milestones: { type: 'array', items: { type: 'string' } },
    }, required: ['id', 'class', 'summary', 'decisive_ref', 'made_sense', 'severity', 'scope', 'count', 'wallMinutes', 'tokens', 'userInterventions'] } },
    went_well: { type: 'array', items: { type: 'string' } },
    research: { type: 'array', items: { type: 'object', properties: {
      report: { type: 'string' }, kind: { type: 'string' }, verdict: { type: 'string' }, confidence: { type: 'string' }, restsOn: { type: 'string' },
      heldUp: { type: 'string', enum: ['held', 'contradicted', 'not tested'] }, evidence: { type: 'string' },
    }, required: ['report', 'heldUp', 'evidence'] } },
  },
  required: ['outcome', 'findings', 'went_well'],
}
const RECON_SCHEMA = {
  type: 'object',
  properties: {
    claims: { type: 'array', items: { type: 'object', properties: {
      claim: { type: 'string' },
      verdict: { type: 'string', enum: ['confirmed', 'contradicted', 'unsupported'] },
      evidence: { type: 'string' },
    }, required: ['claim', 'verdict', 'evidence'] } },
  },
  required: ['claims'],
}

phase('Synthesize')
const readsJson = JSON.stringify(reads.filter(Boolean))
const planningResearch = reads[reads.length - 1]?.research || []
const [synthesis, reconciliation] = await parallel([
  () => agent(`${ONLY_JOB}

Merge the blind readers' findings for the change in ${args.changeDir} into one list. Your main input is the Self-review and Review findings in ${args.implReport}, given below: ${findingRows ? 'match each S or R row to the readers\' transcript evidence, or keep it as its own finding with a fault class, and keep its id (S1, R1) in the merged finding\'s text so the trail is visible' : 'none are recorded for this change'}. Merge duplicates; keep every distinct finding. Give each an id (F1, F2, …) and one fault class:
- SPEC: the spec was ambiguous or wrong, including a premise a research report settled wrongly
- PLAN: the plan was ambiguous, wrong, or could not be built as written (a missing step, file, directory, type or pin)
- SKILL: a skill, agent definition or prompt was missing, wrong or harmful
- PROCESS: the workflow itself — a handoff, a verification step, the order of steps
- ENV: tools, dependencies, sandbox, flaky infrastructure
- MODEL: the model failed with adequate context in front of it
For each, say how the action made sense to the agent at the time, given what was in its context. Ask how, not why.
Give each finding a scope: \`plugin\` when the fix belongs in a kentra-rpir skill, agent, workflow, template or script; \`project\` when it belongs in the project's own files (AGENTS.md, conventions, CI, config, code).
Give each finding its cost: \`count\` is its instances within this change; \`wallMinutes\`, \`tokens\` (fresh tokens) and \`userInterventions\` are what it cost, estimated from the readers' evidence and the cost JSON, 0 when not measurable.
Write the outcome in two or three sentences from the orchestrator's check results in the readers' evidence and the conformance findings in the conformance transcripts — not from any report.
Conformance transcripts, to read for their findings: ${conformanceAgents.length ? conformanceAgents.map(a => `${a.description}: ${a.transcript}`).join(', ') : 'none found'}.

Self-review and Review findings in ${args.implReport}:
${findingRows || '(none recorded)'}
Readers' output (JSON): ${readsJson}
Planning cost (JSON): ${JSON.stringify(planning)}
Implementation cost (JSON): ${implementationJson}
Research reports the planning reader listed (JSON): ${JSON.stringify(planningResearch)}

Also fill \`research\`: one entry per research report in that list — report, kind, verdict, confidence, what it rests on, whether it held up (held, contradicted or not tested) judged against the milestone readers' evidence, and the evidence.

You are done when every reader finding and every S and R row is in exactly one merged finding.`,
    as('retro', { label: 'synthesis', phase: 'Synthesize', schema: SYNTH_SCHEMA })),
  () => agent(`${ONLY_JOB}

Check every claim in the implementation report ${args.implReport} against the blind readers' evidence below and, where that is silent, against the transcripts and ${repos.map(r => `\`git -C ${r} log\``).join(', ')}. A claim is a statement of fact: an outcome, a count, a test passing, a decision, a concern settled. Verdict per claim: confirmed, contradicted or unsupported, with evidence.

Readers' output (JSON): ${readsJson}
Implementation counts from the pre-pass (JSON): ${implementationJson}
The report's Milestones table is \`| # | Slug | Outcome | Iterations | Merge commit |\`, Outcome being merged, blocked or dropped. Check its Iterations column against the pre-pass iterations above.

You are done when every claim in the report has a verdict.`,
    as('retro', { label: 'reconcile', phase: 'Synthesize', schema: RECON_SCHEMA })),
])

if (!synthesis) throw new Error('spec-retro: synthesis returned no result')
if (!reconciliation) throw new Error('spec-retro: reconciliation returned no result')

const contradicted = reconciliation.claims.filter(c => c.verdict === 'contradicted')
const notConfirmed = reconciliation.claims.filter(c => c.verdict !== 'confirmed')
const confirmedCount = reconciliation.claims.length - notConfirmed.length

// 4. Write
const written = await agent(`${ONLY_JOB}

Write ${args.out} following the template ${args.template}. Fill every section from the JSON below; do not add findings of your own. A null field in it was not measured: write — for it. Write nothing else.

Header facts: change ${args.changeDir}; commits ${args.milestones.map(m => anyRepo ? `${m.repo || args.projectRoot}: ${m.diffRange}` : m.diffRange).join(', ')}; tier ${args.plan ? 'standard' : 'small'}; models ${models}; kentra-rpir ${args.versions?.plugin || 'unknown'}; Claude Code ${claudeCodeVersion}; sessions ${args.sessions.map(s => s.missing ? `${s.id}: ${s.stage} (transcript missing)` : `${s.id}: ${s.stage}`).join(', ')}.
${missing.length ? `Missing transcripts — list these in Open questions too: ${missing.map(s => `${s.id}: ${s.stage} (transcript missing)`).join(', ')}` : ''}

Readers (timelines): ${readsJson}
Planning cost (JSON): ${JSON.stringify(planning)}
workflowTokens is the Workflow tool's own count, shown beside fresh tokens for workflow rows, not added into them.
Research (JSON): ${JSON.stringify(synthesis.research || [])}
Implementation cost (JSON): ${implementationJson}
Synthesis: ${JSON.stringify(synthesis)}
Reconciliation (only the contradicted and unsupported claims; ${confirmedCount} other claims were confirmed): ${JSON.stringify(notConfirmed)}

You are done when ${args.out} has every template section filled.`,
  as('retro', { label: 'write', phase: 'Write' }))

if (!written) throw new Error('spec-retro: the writer returned no result')

// 5. Register
const REGISTER_SCHEMA = {
  type: 'object',
  properties: {
    nodeMissing: { type: 'boolean' },
    scopes: { type: 'array', items: { type: 'object', properties: {
      scope: { type: 'string', enum: ['project', 'plugin'] },
      recorded: { type: 'number' },
      regressed: { type: 'array', items: { type: 'string' } },
    }, required: ['scope', 'recorded', 'regressed'] } },
  },
  required: ['nodeMissing', 'scopes'],
}

phase('Register')
const cli = `node "${args.improvements}"`
const changeName = args.changeDir.split('/').filter(Boolean).pop()
const key = `--project-id "${args.projectId}" --change "${changeName}"`
const registerScopes = {
  project: { list: `${cli} list --scope project --project "${args.projectRoot}"`, record: `${cli} record --scope project --project "${args.projectRoot}" ${key}` },
  plugin: { list: `${cli} list --scope plugin`, record: `${cli} record --scope plugin ${key}` },
}
const scopeSections = ['project', 'plugin']
  .filter(sc => sc === 'project' || args.pluginRecord === true)
  .map(sc => ({ sc, findings: synthesis.findings.filter(f => f.scope === sc) }))
  .map(g => g.findings.length
    ? `Scope ${g.sc}
Findings (JSON): ${JSON.stringify(g.findings)}
List: ${registerScopes[g.sc].list}
Record: ${registerScopes[g.sc].record}`
    : `Scope ${g.sc}
No findings: skip List and pipe \`[]\` into Record, which clears this change's earlier occurrences.
Record: ${registerScopes[g.sc].record}`)

const registered = await agent(`${ONLY_JOB}

Record the findings below into the improvement registries.

First run \`node -e 'process.exit(+process.versions.node.split(".")[0] < 18 ? 1 : 0)'\`. If it fails (node is missing or older), run nothing else and return nodeMissing: true with no scopes.

Otherwise, for each scope below:
1. Run its List command and read the classes. A scope without findings has no List command.
2. Match each finding to an existing class when it is the same problem with the same fix, and use that class's \`id\`. Otherwise give a new class: \`title\`, \`problem\`, \`fix\`, \`complexity\` (S, M or L).
3. Pipe one JSON array for the scope into one Record call on stdin (a heredoc is fine). One element per finding, with these fields: project "${args.projectId}"; change "${changeName}"; findingId, the finding's id; findingRef "${args.out}"; date "${args.changeDate}"; pluginVersion "${args.versions?.plugin || 'unknown'}"; count, wallMinutes, tokens, userInterventions and severity, copied from the finding; and either \`id\` or the new class's fields.

Return, per scope, the number of occurrences recorded and the ids of classes whose status is \`regressed\` in Record's output.

${scopeSections.join('\n\n')}

You are done when each scope above had exactly one Record call that exited 0.`,
  as('retro', { label: 'register', phase: 'Register', schema: REGISTER_SCHEMA }))
const registry = registered ? { nodeMissing: registered.nodeMissing, scopes: registered.scopes } : null

return {
  out: args.out,
  findings: synthesis.findings,
  contradicted,
  registry,
  pluginRecord: Boolean(args.pluginRecord),
  planning,
  implementation,
  research: synthesis.research || [],
}
