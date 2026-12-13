"""usage: runstats.py <run>... : wall time, cost, build/review split, agents by role and model, review findings, diff size."""
import collections, datetime, glob, json, os, re, subprocess, sys

E = os.environ.get('EVAL_ROOT', os.path.expanduser('~/kentra-rpir-evals'))


def transcripts(R):
    d = os.path.expanduser('~/.claude/projects/' + re.sub(r'[^A-Za-z0-9]', '-', f'{R}/repo'))
    return glob.glob(d + '/**/*.jsonl', recursive=True)


for run in sys.argv[1:]:
    R = f'{E}/runs/{run}'
    git = lambda *a: subprocess.run(['git', '-C', f'{R}/repo', *a], capture_output=True, text=True).stdout.strip()
    start, end = (int(open(f'{R}/logs/{f}').read()) for f in ('start', 'end'))
    cost = None
    for line in open(f'{R}/logs/main.jsonl'):
        if '"type":"result"' in line:
            cost = json.loads(line).get('total_cost_usd')
    impl = git('log', '-1', '--format=%ct', 'impl-done')
    impl = int(impl) if impl else None
    print(f'== {run}: wall {(end - start) / 60:.0f} min, cost ${cost}')
    if impl:
        print(f'   build {(impl - start) / 60:.0f} min, review loop {(end - impl) / 60:.0f} min')

    # Cost split at impl-done by price-weighted tokens (input 1, cache write 1.25, cache read 0.1, output 5).
    w = collections.Counter(); roles = collections.Counter(); seen = set()
    for f in transcripts(R):
        first = True
        for line in open(f):
            try:
                d = json.loads(line)
            except ValueError:
                continue
            if d.get('type') != 'assistant' or 'timestamp' not in d:
                continue
            m = d['message']; u = m.get('usage') or {}
            if first and '/subagents/' in f:
                roles[m.get('model')] += 1; first = False
            if (m.get('id'), f) in seen:
                continue
            seen.add((m.get('id'), f))
            t = datetime.datetime.fromisoformat(d['timestamp'].replace('Z', '+00:00')).timestamp()
            w['build' if impl is None or t < impl else 'loop'] += (u.get('input_tokens', 0) + 1.25 * u.get('cache_creation_input_tokens', 0)
                                                                   + 0.1 * u.get('cache_read_input_tokens', 0) + 5 * u.get('output_tokens', 0))
    if cost and impl and sum(w.values()):
        b = w['build'] / sum(w.values())
        print(f'   cost split (estimate): build ${cost * b:.1f}, review loop ${cost * (1 - b):.1f}')
    agents = collections.Counter()
    for f in transcripts(R):
        for line in open(f):
            if '"name":"Agent"' in line:
                for m in re.finditer(r'"subagent_type":\s*"([^"]+)",\s*"model":\s*"([^"]+)"', line):
                    agents[m.groups()] += 1
    print('   agents dispatched (type, model):', dict(agents))

    fj = glob.glob(f'{R}/repo/.worktrees/*/**/audit/findings.jsonl', recursive=True) or glob.glob(f'{R}/repo/**/audit/findings.jsonl', recursive=True)
    if fj:
        per = collections.defaultdict(collections.Counter); cats = collections.Counter(); add = rem = 0
        for line in open(fj[0]):
            if line.strip():
                d = json.loads(line)
                per[d['round']][d['severity']] += 1; per[d['round']][d['settlement']] += 1; cats[d.get('category')] += 1
                add += int(d.get('added') or 0); rem += int(d.get('removed') or 0)
        for k in sorted(per, key=str):
            print(f'   round {k}: {dict(per[k])}')
        print(f'   categories {dict(cats)}; review lines +{add} -{rem}')
    root = git('rev-list', '--max-parents=0', 'HEAD').splitlines()[-1]
    for tag in ('impl-done', 'refined'):
        if git('rev-parse', '-q', '--verify', tag):
            print(f'   diff at {tag}: {git("diff", "--shortstat", root, tag)}')
