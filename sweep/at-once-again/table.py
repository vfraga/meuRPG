"""Reads the results of the repeats and prints, for each moment, the row of the report's table."""
import collections, json, os, sys
OUT = os.environ.get('OUT', os.path.expanduser('~/at-once-again-notes/runs'))
# not of the moment: the screen reader's line, a fold's arrow, and the notice that another of the sweep's own tables began
NOISE = ('Iniciativa: ', 'expand_more', 'Mais ', 'sensors', 'Entrar', 'close', 'A sessão 1 de ')
for m in sys.argv[1:] or [f'm{i}' for i in range(1, 11)]:
    orders, over, right, bad = collections.Counter(), 0, 0, []
    for i in range(1, 11):
        try: d = json.load(open(f'{OUT}/{m}/{i}.json'))
        except FileNotFoundError: continue
        if 'checks' not in d: bad.append((i, 'BROKE', str(d)[:150])); continue
        c = sorted(d['calls'], key=lambda x: x['left'])
        air = d['sameHand'] if 'sameHand' in d else any(a['who'] != b['who'] and a['left'] < b['came'] and b['left'] < a['came'] for k, a in enumerate(c) for b in c[k + 1:])
        over += air; orders[' > '.join(x['who'] for x in c)] += 1
        wrong = [(x['what'], x['got']) for x in d['checks'] if not x['ok']]
        diff = {n: v for n, v in ((n, {k: [l for l in v[k] if not l.startswith(NOISE)] for k in v}) for n, v in (d.get('differs') or {}).items()) if any(v.values())}
        if wrong or diff: bad.append((i, wrong, diff))
        else: right += 1
    print(f'{m}: overlapped {over}, right {right}, orders {dict(orders)}')
    for b in bad: print('   ', str(b)[:int(os.environ.get('W', 420))])
