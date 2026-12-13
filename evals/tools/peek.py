"""usage: peek.py <run>... : last orchestrator messages and tool calls, git progress and tags per run."""
import json, os, subprocess, sys, time

E = os.environ.get('EVAL_ROOT', os.path.expanduser('~/kentra-rpir-evals'))
for run in sys.argv[1:]:
    R = f'{E}/runs/{run}'
    tools, last, res = {}, [], None
    for line in open(f'{R}/logs/main.jsonl'):
        try:
            d = json.loads(line)
        except ValueError:
            continue
        if d.get('type') == 'assistant' and not d.get('parent_tool_use_id'):
            for c in d['message']['content']:
                if c['type'] == 'text' and c['text'].strip():
                    last.append('A: ' + c['text'][:400])
                if c['type'] == 'tool_use':
                    tools[c['name']] = tools.get(c['name'], 0) + 1
                    last.append('T: %s %s' % (c['name'], json.dumps(c['input'])[:200]))
        if d.get('type') == 'result':
            res = (d.get('subtype'), d.get('total_cost_usd'))
    start = int(open(f'{R}/logs/start').read())
    done = os.path.exists(f'{R}/logs/done')
    git = lambda *a: subprocess.run(['git', '-C', f'{R}/repo', *a], capture_output=True, text=True).stdout.strip()
    print(f'== {run}: {(time.time() - start) / 60:.0f} min, done={done}, last result {res}, tools {tools}')
    print('tags:', git('tag').replace('\n', ' ') or '-')
    print(git('log', '--all', '--oneline', '-6'))
    print('\n'.join(last[-6:]))
