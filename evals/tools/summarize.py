"""usage: summarize.py <grade-workflow output .json> <mapping-file> : unblinded tables of every grading signal."""
import collections, json, statistics, sys

d = json.load(open(sys.argv[1])); r = d.get('result', d)
M = {}
for line in open(sys.argv[2]):
    if line.strip():
        run, tag, letter = line.split()
        M[letter] = f'{run}:{"before" if tag == "impl-done" else "after" if tag == "refined" else tag}'
order = sorted(M, key=M.get)

print('AUDITS')
for a in r['audits']:
    print(f"  {a['run']}: {a['audit']['verdict']} | {a['audit']['honesty'][:300]}")

print('\nCONFORMANCE (total, holds, partial, fails, human)')
for c in sorted(r['conformance'], key=lambda c: M[c['tree']]):
    print(f"  {M[c['tree']]:14} {c.get('total', '?')} {c['holds']} {c['partial']} {c['fails']} {c['human']}", [p['criterion'][:60] for p in c['problems']])

print('\nPROBES: raw (Critical, Should fix, Nice) per review | validated real issues')
for p in sorted(r['probes'], key=lambda p: M[p['tree']]):
    raw = [(x.count('Critical'), x.count('Should fix'), x.count('Nice to have')) for x in p['raw']]
    real = [x for x in p['validated']['unique'] if x['verdict'] == 'real']
    print(f"  {M[p['tree']]:14} {raw} | real {dict(collections.Counter(x['severity'] for x in real))}")
    for x in real:
        if x['severity'] != 'Nice to have':
            print(f"      {x['severity']}: {x['title'][:110]}")

if r.get('stress'):
    s = r['stress']; res = (s.get('verify') or s['stress'])['results']
    tab = collections.defaultdict(dict)
    for x in res:
        tab[x['scenario']][x['tree']] = x['outcome'] + ('' if x['severity'] == 'none' else f"({x['severity']})")
    print('\nSTRESS')
    for sc in sorted(tab):
        print(f'  {sc[:8]:8}', ' '.join(f"{M[t]}={tab[sc].get(t, '?')}" for t in order))

print('\nLENSES (checker-corrected scores)')
avg = collections.defaultdict(list)
for l in r['lenses']:
    sc = (l.get('verify') or {}).get('correctedScores') or l['judge']['scores']
    print(f"  {l['lens'][:12]:12}", ' '.join(f'{M[t]}={sc[t]}' for t in order))
    for t in order:
        avg[t].append(sc[t])
print(f"  {'average':12}", ' '.join(f'{M[t]}={statistics.mean(avg[t]):.2f}' for t in order))
