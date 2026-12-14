// Per-workflow dry-run cases for tests/check-workflows.mjs.
// overrides: agent label prefix → the value that agent returns.
const roles = {
  reviewer: { agent: 'kentra-rpir:reviewer', model: 'opus' },
  prepass: { agent: 'kentra-rpir:retro', model: 'haiku' },
  reader: { agent: 'kentra-rpir:retro', model: 'sonnet' },
  retro: { agent: 'kentra-rpir:retro', model: 'opus' },
}

const specRetroArgs = {
  today: '2026-10-11', changeDir: '/p/rpir/changes/2026-10-11-demo', projectRoot: '/p',
  spec: '/p/c/spec.md', plan: '/p/c/plan.yaml', implReport: '/p/c/impl-report.md', out: '/p/c/spec-retro.md',
  template: '/plugin/templates/spec-retro.md',
  sessions: [{ id: 's1', stage: 'plan', path: '/p/s1.jsonl' }, { id: 's2', stage: 'implement', path: '/p/s2.jsonl' }],
  planningLog: '/p/c/planning-log.jsonl',
  findings: '| S1 | ponytail:ponytail-audit | medium | .:src/a.go:3 | unused helper | fixed abc1234 |\n| R1 | user | high | .:src/b.go:9 | wrong default | fixed def5678 |',
  research: { dir: '/p/c/research', index: '/p/rpir/research/index.jsonl' },
  milestones: [{ number: 1, slug: 'core', paths: ['src/core/**'], diffRange: 'a..b' }, { number: 2, slug: 'cli', paths: ['src/cli/**'], diffRange: 'b..c' }],
  roles, versions: { plugin: '0.6.0' },
  improvements: '/plugin/scripts/improvements.mjs', projectId: 'demo', changeDate: '2026-10-11',
}
const { plan: _plan, ...smallTierArgs } = specRetroArgs

const sub = id => `/p/s2/subagents/agent-${id}.jsonl`
const specRetroPrepassOverride = {
  'prepass:s2': { claudeCodeVersion: '2.1.296', milestones: [
    { slug: 'core', iterations: 0, implementers: 2, writesOutsidePaths: [], testRuns: 2, errors: 0, blocked: false, wallMs: 300000,
      agents: [
        { role: 'implementer', id: 'i1', description: 'Implement M1 core', model: 'sonnet', transcript: sub('i1'), freshTokens: 70000, agentMs: 150000 },
        { role: 'implementer', id: 'i2', description: 'Implement M1 core', model: 'sonnet', transcript: sub('i2'), freshTokens: 5000, agentMs: 50000 },
      ] },
    { slug: 'cli', iterations: 2, implementers: 1, writesOutsidePaths: [], testRuns: 3, errors: 2, blocked: false, wallMs: 900000,
      agents: [
        { role: 'implementer', id: 'i3', description: 'Implement M2 cli', model: 'sonnet', transcript: sub('i3'), freshTokens: 160000, agentMs: 300000 },
      ] },
  ], skeletons: [], orchestrator: { freshTokens: 80000, wallMs: 1500000 } },
}
const specRetroPlanningOverride = {
  'prepass:planning:s1': {
    id: 's1', stages: 'plan', planStartRef: '/p/s1.jsonl:40',
    main: { beforePlan: { freshTokens: 11111, wallMs: 60000 }, planStage: { freshTokens: 22222, wallMs: 120000 } },
    agents: [
      { role: 'workflow', part: 'before plan', runId: 'wf_run-1', description: 'research', freshTokens: 7000, workflowTokens: 7500, agentMs: 30000 },
      { role: 'workflow', part: 'plan stage', runId: 'wf_run-2', description: 'review', freshTokens: 9000, workflowTokens: 9500, agentMs: 40000 },
      { role: 'other', part: 'before plan', description: 'Explore repo', model: 'haiku', transcript: '/p/s1/subagents/agent-b1.jsonl', freshTokens: 3000, agentMs: 20000 },
      { role: 'reviewer', mode: 'full', part: 'plan stage', description: 'Review plan', model: 'opus', transcript: '/p/s1/subagents/agent-r1.jsonl', freshTokens: 40000, agentMs: 90000 },
      { role: 'spike', job: 'p1', part: 'plan stage', description: 'research p1: parser', model: 'opus', transcript: '/p/s1/subagents/agent-sp.jsonl', report: '/p/c/research/x.md', freshTokens: 50000, agentMs: 100000 },
      { role: 'lookup', part: 'plan stage', parentId: 'sp', description: 'nested lookup', model: 'haiku', transcript: '/p/s1/subagents/agent-n1.jsonl', freshTokens: 2000, agentMs: 10000 },
      { role: 'spike-reasoner', part: 'plan stage', parentId: 'sp', description: 'spike-reasoner', model: 'opus', transcript: '/p/s1/subagents/agent-a1.jsonl', freshTokens: 4000, agentMs: 15000 },
    ],
    questionRounds: 2, statusResets: [],
  },
}
const overridesAll = { ...specRetroPrepassOverride, ...specRetroPlanningOverride }
const prompt = (c, label) => c.agents.find(a => a.label === label).prompt

const twoFindings = {
  outcome: 'ok', went_well: [],
  findings: [
    { id: 'F1', class: 'SPEC', summary: 's1', decisive_ref: '/p/s2.jsonl:1', made_sense: 'm', severity: 'high', scope: 'project', count: 1, wallMinutes: 5, tokens: 1000, userInterventions: 0 },
    { id: 'F2', class: 'SKILL', summary: 's2', decisive_ref: '/p/s2.jsonl:2', made_sense: 'm', severity: 'low', scope: 'plugin', count: 2, wallMinutes: 0, tokens: 0, userInterventions: 1 },
  ],
}
const registryExpect = withPlugin => ({
  'register prompt has the project command and F1': (_, c) => prompt(c, 'register').includes('improvements.mjs" record --scope project') && prompt(c, 'register').includes('F1'),
  ...(withPlugin ? {} : { 'register prompt has neither the plugin command nor F2': (_, c) => !prompt(c, 'register').includes('--scope plugin') && !prompt(c, 'register').includes('F2') }),
  'no remediate agent': (_, c) => !c.agents.some(a => a.label === 'remediate'),
  'writer prompt has neither Remediation nor Actions': (_, c) => !/Remediation|Actions/.test(prompt(c, 'write')),
})

export const fixtures = {
  'spec-retro': {
    'two milestones, one troubled': {
      args: specRetroArgs,
      overrides: specRetroPrepassOverride,
      expect: {
        'implement pre-pass labels are `prepass:s2` only': (_, c) => c.agents.filter(a => a.label.startsWith('prepass:') && !a.label.startsWith('prepass:planning:')).map(a => a.label).join() === 'prepass:s2',
        'one reader per milestone': (_, c) => c.agents.filter(a => a.label.startsWith('read:') && a.label !== 'read:planning').length === 2,
        'troubled milestone read in full': (_, c) => prompt(c, 'read:cli').includes('MODE: full'),
        'full mode reads the implementer\'s dispatch prompt and resumes': (_, c) => { const p = prompt(c, 'read:cli'); return p.includes('dispatch prompt') && p.includes('resume') },
        'several implementers with no iteration and clean signals is skimmed': (_, c) => prompt(c, 'read:core').includes('MODE: skim'),
        'skim reads the check runs at their skeleton refs': (_, c) => prompt(c, 'read:core').includes('read the transcript at its ref'),
        'readers never see impl-report': (_, c) => c.agents.filter(a => a.label.startsWith('read:')).every(a => !a.prompt.includes('impl-report.md')),
        'reconciliation reads impl-report': (_, c) => prompt(c, 'reconcile').includes('/p/c/impl-report.md'),
        'reconcile prompt carries the pre-pass iterations': (_, c) => { const p = prompt(c, 'reconcile'); return p.includes('"iterations":2') && p.includes('"iterations":0') && p.includes('| # | Slug | Outcome | Iterations | Merge commit |') },
        'writer targets the out path': (_, c) => prompt(c, 'write').includes('/p/c/spec-retro.md'),
        'models follow roles': (_, c) => c.agents.find(a => a.label === 'read:cli').model === 'sonnet' && c.agents.find(a => a.label === 'synthesis').model === 'opus',
        'no prompt mentions self-review.js': (_, c) => c.agents.every(a => !a.prompt.includes('self-review.js')),
        'spec-retro reads the findings': (_, c) => { const p = prompt(c, 'synthesis'); return p.includes('Self-review and Review findings') && p.includes('/p/c/impl-report.md') && p.includes('S1') && p.includes('R1') && c.agents.filter(a => a.label.startsWith('read:')).every(a => a.prompt.includes('Self-review and Review findings') && a.prompt.includes('S1')) },
      },
    },
    'per-repo diffRange': {
      args: { ...specRetroArgs, milestones: [
        { number: 1, slug: 'core', paths: ['src/**'], diffRange: 'a..b', repo: '/w/api' },
        { number: 2, slug: 'cli', paths: ['src/**'], diffRange: 'b..c', repo: '/w/web' }] },
      overrides: specRetroPrepassOverride,
      expect: {
        'each reader diffs its own repository': (_, c) => prompt(c, 'read:core').includes('git -C /w/api diff a..b') && prompt(c, 'read:cli').includes('git -C /w/web diff b..c'),
        'neither reader names the other repository': (_, c) => !prompt(c, 'read:core').includes('/w/web') && !prompt(c, 'read:cli').includes('/w/api'),
        'writer facts pair each range with its repository': (_, c) => prompt(c, 'write').includes('/w/api: a..b, /w/web: b..c'),
        'reconciliation logs both repositories': (_, c) => { const p = prompt(c, 'reconcile'); return p.includes('git -C /w/api log') && p.includes('git -C /w/web log') },
      },
    },
    'nested implementer and spike job': {
      args: specRetroArgs,
      overrides: overridesAll,
      expect: {
        'read:core names both implementer transcripts': (_, c) => { const p = prompt(c, 'read:core'); return p.includes(sub('i1')) && p.includes(sub('i2')) },
        'core tokens are the implementer sum': r => { const m = r.implementation.milestones.find(x => x.slug === 'core'); return m.tokens.implementers === 75000 && m.freshTokens === 75000 },
        'core carries iterations and implementers': r => { const m = r.implementation.milestones.find(x => x.slug === 'core'); return m.iterations === 0 && m.implementers === 2 },
        'no milestone stat names a lead, verifier or wait': r => r.implementation.milestones.every(m => ![...Object.keys(m), ...Object.keys(m.tokens)].some(k => /lead|verif|wait/i.test(k))),
        'writer prompt names no lead or verifier': (_, c) => { const p = prompt(c, 'write'); return !['leadRounds', 'verifyRounds', 'Lead M', 'Verify M'].some(x => p.includes(x)) },
        'research jobs counted': r => JSON.stringify(r.planning[0].researchJobs) === JSON.stringify({ fact: 0, premise: 1, survey: 0 }),
        'reviews counted': r => r.planning[0].reviews.full === 1 && r.planning[0].reviews.diff === 0,
        'research reports collected': r => r.planning[0].reports.join() === '/p/c/research/x.md',
        'main session rows on both sides of the plan skill': r => { const rows = r.planning[0].rows; const b = rows.find(x => x.part === 'before plan' && x.role === 'main session'); const p = rows.find(x => x.part === 'plan stage' && x.role === 'main session'); return b.freshTokens === 11111 && b.time === 60000 && p.freshTokens === 22222 },
        'one spike row with count 1': r => { const x = r.planning[0].rows.find(y => y.role === 'spike'); return x && x.count === 1 && x.freshTokens === 50000 },
        'nested lookup row, separate from the fact-job lookup': r => { const rows = r.planning[0].rows; return rows.find(x => x.role === 'lookup · nested').count === 1 && !rows.some(x => x.role === 'lookup · fact job') },
        'spike-reasoner row': r => { const rows = r.planning[0].rows; return rows.filter(x => x.role === 'spike-reasoner').length === 1 && rows.find(x => x.role === 'spike-reasoner').count === 1 && !rows.some(x => x.role === 'advisor') },
        'reviewer row is full': r => r.planning[0].rows.some(x => x.role === 'reviewer · full' && x.count === 1),
        'writer prompt has the before-plan main session tokens': (_, c) => prompt(c, 'write').includes('11111'),
        'writer prompt has the tier and the role models': (_, c) => { const p = prompt(c, 'write'); return p.includes('tier standard') && p.includes('implementer: sonnet') && p.includes('spike-reasoner: opus') },
      },
    },
    'implement pre-pass reads the new roles': {
      args: specRetroArgs,
      overrides: overridesAll,
      expect: {
        'prompt names implementers, conformance, parentAgentId and the subagents dir': (_, c) => { const p = prompt(c, 'prepass:s2'); return p.includes('Implement M') && p.includes('Conformance') && p.includes('parentAgentId') && p.includes('/p/s2/subagents/') && !p.includes('Lead M') && !p.includes('Verify M') },
        'prompt no longer says implementer dispatches': (_, c) => !prompt(c, 'prepass:s2').includes('implementer dispatches'),
        'layout example is an Implement M implementer resumed with SendMessage': (_, c) => { const p = prompt(c, 'prepass:s2'); return p.includes('"description":"Implement M2 parser"') && /Implement M<n>[^\n]*SendMessage resume/.test(p) },
        'synthesis prompt mentions confidence': (_, c) => prompt(c, 'synthesis').includes('confidence'),
        'pre-pass asks for the cost fields': (_, c) => { const p = prompt(c, 'prepass:s2'); return p.includes('iterations') && p.includes('freshTokens') && p.includes('wallMs') },
      },
    },
    'implementer per milestone and conformance': {
      args: specRetroArgs,
      overrides: {
        ...specRetroPlanningOverride,
        'prepass:s2': { claudeCodeVersion: '2.1.296', milestones: [
          { slug: 'core', iterations: 2, implementers: 1, writesOutsidePaths: [], testRuns: 3, errors: 0, blocked: false, wallMs: 400000,
            agents: [{ role: 'implementer', id: 'i1', description: 'Implement M1 core', model: 'opus', transcript: sub('i1'), freshTokens: 90000, agentMs: 400000 }] },
          { slug: 'cli', iterations: 0, implementers: 1, writesOutsidePaths: [], testRuns: 1, errors: 0, blocked: false, wallMs: 100000,
            agents: [{ role: 'implementer', id: 'i2', description: 'Implement M2 cli', model: 'opus', transcript: sub('i2'), freshTokens: 20000, agentMs: 100000 }] },
        ], conformance: [{ id: 'c1', description: 'Conformance .', repo: '.', model: 'opus', transcript: sub('c1'), freshTokens: 25000, agentMs: 70000 }],
        skeletons: [], orchestrator: { freshTokens: 30000, wallMs: 600000 } },
      },
      expect: {
        'core counts two iterations': r => r.implementation.milestones.find(m => m.slug === 'core').iterations === 2,
        'core tokens are its implementer\'s': r => { const m = r.implementation.milestones.find(x => x.slug === 'core'); return m.tokens.implementers === 90000 && m.freshTokens === 90000 },
        'conformance agent and its cost': r => r.implementation.conformance.agents === 1 && r.implementation.conformance.freshTokens === 25000 && r.implementation.conformance.wallMs === 70000,
        'core with two iterations is read in full': (_, c) => prompt(c, 'read:core').includes('MODE: full'),
        'synthesis lists the conformance transcript': (_, c) => prompt(c, 'synthesis').includes(sub('c1')),
        'writer gets the conformance cost': (_, c) => prompt(c, 'write').includes('"conformance":{"agents":1'),
      },
    },
    'planning pre-pass per planning session': {
      args: specRetroArgs,
      overrides: overridesAll,
      expect: {
        'exactly one planning prepass, on the prepass model': (_, c) => c.agents.filter(a => a.label.startsWith('prepass:planning:')).length === 1 && c.agents.find(a => a.label === 'prepass:planning:s1').model === 'haiku',
        'prompt names the plan skill and the subagents dir': (_, c) => { const p = prompt(c, 'prepass:planning:s1'); return p.includes('kentra-rpir:plan') && p.includes('/p/s1/subagents/') },
        'prompt names the workflow journals and their agents': (_, c) => { const p = prompt(c, 'prepass:planning:s1'); return p.includes('/p/s1/workflows/') && p.includes('/p/s1/subagents/workflows/') },
        'workflow rows in both parts with workflow tokens': (r) => { const rows = r.planning[0].rows; const b = rows.find(x => x.part === 'before plan' && x.role === 'workflow'); const p = rows.find(x => x.part === 'plan stage' && x.role === 'workflow'); return b && b.count === 1 && b.freshTokens === 7000 && b.workflowTokens === 7500 && p && p.count === 1 },
        'planning schema allows the workflow role': (_, c) => c.agents.find(a => a.label === 'prepass:planning:s1').schema.properties.agents.items.properties.role.enum.includes('workflow'),
        'workflow agents are not research jobs or reviews': r => JSON.stringify(r.planning[0].researchJobs) === JSON.stringify({ fact: 0, premise: 1, survey: 0 }) && r.planning[0].reviews.full === 1 && r.planning[0].reviews.diff === 0,
      },
    },
    'planning reader runs in full': {
      args: specRetroArgs,
      overrides: overridesAll,
      expect: {
        'read:planning exists': (_, c) => c.agents.some(a => a.label === 'read:planning'),
        'prompt includes MODE: full': (_, c) => prompt(c, 'read:planning').includes('MODE: full'),
        'prompt includes the planning log path': (_, c) => prompt(c, 'read:planning').includes('/p/c/planning-log.jsonl'),
        'prompt includes the research dir and index': (_, c) => { const p = prompt(c, 'read:planning'); return p.includes('/p/c/research') && p.includes('/p/rpir/research/index.jsonl') },
        'prompt never mentions impl-report.md': (_, c) => !prompt(c, 'read:planning').includes('impl-report.md'),
        'look-for list says experiments or a spike-reasoner': (_, c) => { const p = prompt(c, 'read:planning'); return p.includes('experiments or a spike-reasoner on a normal premise') && !p.includes('a spike on a normal premise') },
      },
    },
    'PLAN class offered': {
      args: specRetroArgs,
      overrides: specRetroPrepassOverride,
      expect: {
        'synthesis prompt includes PLAN:': (_, c) => prompt(c, 'synthesis').includes('PLAN:'),
        'synthesis gets the implementation cost': (_, c) => prompt(c, 'synthesis').includes('Implementation cost'),
      },
    },
    'research verdicts flow from reader through synthesis to the result': {
      args: specRetroArgs,
      overrides: {
        ...overridesAll,
        'read:planning': { milestone: 'planning', mode: 'full', timeline: [], findings: [], went_well: [], research: [{ report: '/p/c/research/x.md', kind: 'premise', verdict: 'verified' }] },
        synthesis: { outcome: 'ok', findings: [], went_well: [], research: [{ report: '/p/c/research/x.md', kind: 'premise', verdict: 'verified', restsOn: 'docs', heldUp: 'held', evidence: 'e' }] },
      },
      expect: {
        'synthesis prompt lists the planning reader\'s research': (_, c) => prompt(c, 'synthesis').includes('/p/c/research/x.md'),
        'result and writer carry the research list': (r, c) => r.research.length === 1 && prompt(c, 'write').includes('"heldUp":"held"'),
      },
    },
    'small tier: no plan file': {
      args: smallTierArgs,
      overrides: overridesAll,
      expect: {
        'runs and the milestone reader says there is no plan file': (_, c) => prompt(c, 'read:core').includes('no plan file'),
        'writer gets tier small': (_, c) => prompt(c, 'write').includes('tier small'),
      },
    },
    'reconciliation lists only non-confirmed claims': {
      args: specRetroArgs,
      overrides: {
        ...overridesAll,
        reconcile: { claims: [
          { claim: 'Claim A confirmed', verdict: 'confirmed', evidence: 'e1' },
          { claim: 'Claim B confirmed', verdict: 'confirmed', evidence: 'e2' },
          { claim: 'Claim C contradicted', verdict: 'contradicted', evidence: 'e3' },
        ] },
      },
      expect: {
        'write prompt includes the contradicted claim text': (_, c) => prompt(c, 'write').includes('Claim C contradicted'),
        'write prompt includes the confirmed count': (_, c) => prompt(c, 'write').includes('2 other claims were confirmed'),
        'write prompt excludes confirmed claims\' text': (_, c) => {
          const p = prompt(c, 'write')
          return !p.includes('Claim A confirmed') && !p.includes('Claim B confirmed')
        },
      },
    },
    'missing transcript is tolerated': {
      args: { ...specRetroArgs, sessions: [...specRetroArgs.sessions, { id: 's3', stage: 'implement', path: null, missing: true }] },
      overrides: overridesAll,
      expect: {
        'write prompt lists the missing session': (_, c) => prompt(c, 'write').includes('s3: implement (transcript missing)'),
      },
    },
    'every implement session missing: readers get "no transcript"': {
      args: { ...specRetroArgs, sessions: [specRetroArgs.sessions[0], { id: 's2', stage: 'implement', path: null, missing: true }] },
      overrides: overridesAll,
      expect: {
        'milestone reader prompt says no transcript': (_, c) => prompt(c, 'read:core').includes('no transcript'),
      },
    },
    'throws when every blind reader returns null': {
      args: specRetroArgs,
      overrides: { ...overridesAll, 'read:': null },
      throws: /every blind reader returned no result/,
    },
    'throws when synthesis returns null': {
      args: specRetroArgs,
      overrides: { ...overridesAll, synthesis: null },
      throws: /synthesis returned no result/,
    },
    'throws when reconciliation returns null': {
      args: specRetroArgs,
      overrides: { ...overridesAll, reconcile: null },
      throws: /reconciliation returned no result/,
    },
    'registry stage records project findings only by default': {
      args: specRetroArgs,
      overrides: { ...overridesAll, synthesis: twoFindings },
      expect: registryExpect(false),
    },
    'registry stage records plugin findings when pluginRecord is on': {
      args: { ...specRetroArgs, pluginRecord: true },
      overrides: { ...overridesAll, synthesis: twoFindings },
      expect: {
        ...registryExpect(true),
        'register prompt has the plugin command and F2': (_, c) => prompt(c, 'register').includes('improvements.mjs" record --scope plugin') && prompt(c, 'register').includes('F2'),
      },
    },
    'a project scope without findings still gets a Record call and an empty array when pluginRecord is off': {
      args: specRetroArgs,
      overrides: { ...overridesAll, synthesis: { ...twoFindings, findings: [twoFindings.findings[1]] } },
      expect: {
        'register prompt has the project Record command with the ids': (_, c) => prompt(c, 'register').includes('improvements.mjs" record --scope project') && prompt(c, 'register').includes('--project-id "demo" --change "'),
        'register prompt pipes [] and has no plugin scope': (_, c) => prompt(c, 'register').includes('pipe `[]`') && !prompt(c, 'register').includes('--scope plugin'),
      },
    },
    'a null register agent does not throw': {
      args: specRetroArgs,
      overrides: { ...overridesAll, synthesis: twoFindings, register: null },
      expect: { 'registry is null': r => r.registry === null },
    },
    'throws when the writer returns null': {
      args: specRetroArgs,
      overrides: { ...overridesAll, write: null },
      throws: /writer returned no result/,
    },
    'throws when a role is missing': {
      args: { ...specRetroArgs, roles: { prepass: roles.prepass, reader: roles.reader } },
      throws: /args\.roles\.retro/,
    },
    'throws when a session has no path': {
      args: { ...specRetroArgs, sessions: [{ id: 's1', stage: 'plan' }, { id: 's2', stage: 'implement', path: '/p/c/sessions/s2.jsonl' }] },
      throws: /session "s1" has no path/,
    },
    'implementation cost reaches the writer': {
      args: specRetroArgs,
      overrides: overridesAll,
      expect: {
        'writer gets the implementation cost': (_, c) => { const p = prompt(c, 'write'); return p.includes('Implementation cost') && p.includes('160000') && p.includes('1500000') },
        'returns the implementation cost': r => r.implementation && r.implementation.milestones.length === 2 && r.implementation.orchestrator.freshTokens === 80000,
      },
    },
    'two implement sessions sum a shared milestone\'s cost': {
      args: { ...specRetroArgs, sessions: [...specRetroArgs.sessions, { id: 's3', stage: 'implement', path: '/p/s3.jsonl' }] },
      overrides: {
        ...overridesAll,
        'prepass:s3': { milestones: [
          { slug: 'cli', iterations: 1, implementers: 1, writesOutsidePaths: [], testRuns: 1, errors: 0, blocked: false, wallMs: 400000,
            agents: [{ role: 'implementer', id: 'i9', description: 'Implement M2 cli', transcript: '/p/s3/subagents/agent-i9.jsonl', freshTokens: 60000 }] },
        ], skeletons: [] },
      },
      expect: {
        'cli cost sums across both sessions': r => {
          const cli = r.implementation.milestones.find(m => m.slug === 'cli')
          return cli.iterations === 3 && cli.implementers === 2
            && cli.tokens.implementers === 220000 && cli.freshTokens === 220000 && cli.wallMs === 1300000
        },
      },
    },
    'a pre-pass with no cost fields leaves the milestone unmeasured, not zero': {
      args: specRetroArgs,
      overrides: {
        'prepass:s2': { claudeCodeVersion: '2.1.296', milestones: [
          { slug: 'core', iterations: 1, implementers: 1, writesOutsidePaths: [], testRuns: 2, errors: 0, blocked: false },
          { slug: 'cli', iterations: 2, implementers: 1, writesOutsidePaths: [], testRuns: 3, errors: 2, blocked: false },
        ], skeletons: [] },
        'prepass:planning:s1': { id: 's1', planStartRef: '', agents: [], questionRounds: 0, statusResets: [] },
      },
      expect: {
        'milestone cost is null, not zero': r => r.implementation.milestones.every(m => m.freshTokens === null && m.wallMs === null && m.tokens.implementers === null),
        'conformance cost is null, not zero': r => r.implementation.conformance.agents === 0 && r.implementation.conformance.freshTokens === null && r.implementation.conformance.wallMs === null,
        'orchestrator cost is null, not zero': r => r.implementation.orchestrator.freshTokens === null && r.implementation.orchestrator.wallMs === null,
        'planning main-session rows are null, not zero': r => r.planning[0].rows.filter(x => x.role === 'main session').length === 2 && r.planning[0].rows.every(x => x.freshTokens === null && x.time === null),
      },
    },
  },
}
