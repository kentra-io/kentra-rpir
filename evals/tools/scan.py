"""usage: scan.py <run>... : leads for the isolation audit. Writes analysis/<run>-outside-paths.txt and -network-cmds.txt.
Hits are leads, not verdicts: relative ../ paths from worktrees usually resolve inside the sandbox."""
import collections, glob, json, os, re, sys

E = os.environ.get('EVAL_ROOT', os.path.expanduser('~/kentra-rpir-evals'))
H = os.path.expanduser('~')
os.makedirs(f'{E}/analysis', exist_ok=True)
for run in sys.argv[1:]:
    R = f'{E}/runs/{run}'
    P = os.path.expanduser('~/.claude/projects/' + re.sub(r'[^A-Za-z0-9]', '-', f'{R}/repo'))
    allowed = [R, P, f'{H}/.claude/plugins', f'{H}/.claude/skills', f'{H}/.config/kentra-rpir', f'{H}/go', f'{H}/.gradle', f'{H}/.m2',
               f'{H}/Library/Caches', f'{H}/.nvm', f'{H}/.bun', '/tmp', '/private/tmp', '/var/folders', '/private/var', '/opt/homebrew',
               '/usr', '/bin', '/dev', '/etc', '/Library/Java']
    out = open(f'{E}/analysis/{run}-outside-paths.txt', 'w'); net = []; n = 0; models = collections.Counter()
    files = glob.glob(P + '/**/*.jsonl', recursive=True)
    for f in files:
        for i, line in enumerate(open(f)):
            try:
                d = json.loads(line)
            except ValueError:
                continue
            if d.get('type') != 'assistant':
                continue
            m = d.get('message', {}); models[m.get('model')] += 1
            for c in m.get('content', []) if isinstance(m.get('content'), list) else []:
                if c.get('type') != 'tool_use':
                    continue
                s = json.dumps(c['input'])
                if c['name'] in ('WebFetch', 'WebSearch') or re.search(r'\b(curl|wget|gh |git clone|git fetch|git pull|git remote|brew |go install|npm i)', s):
                    net.append('%s:%d %s %s' % (os.path.relpath(f, P), i + 1, c['name'], s[:400]))
                for p in set(re.findall(r'((?:/Users|/home)/[^\s"\';|&)>,:]*|~/[^\s"\';|&)>,:]*)', s)):
                    pp = H + p[1:] if p.startswith('~') else p
                    if not any(pp == x or pp.startswith(x.rstrip('/') + '/') for x in allowed):
                        n += 1; out.write('%s:%d %s PATH=%s :: %s\n' % (os.path.relpath(f, P), i + 1, c['name'], p, s[:300]))
    open(f'{E}/analysis/{run}-network-cmds.txt', 'w').write('\n'.join(net))
    print(run, len(files), 'transcripts; outside-path hits', n, '; network-ish', len(net), '; models', dict(models))
