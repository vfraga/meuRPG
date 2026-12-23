"""anota.py: writes the outcome of a situation under it, and a finding into findings.json."""
import json, os, re
R = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
def fim(area, n, outcome):
    p = f'{R}/{area}.md'; L = open(p).read().split('\n')
    i = next(k for k, l in enumerate(L) if l.startswith(f'{n}. **'))
    j = i + 1
    while j < len(L) and L[j].startswith('   '): j += 1
    ind = '    ' if n > 9 else '   '
    L[i:j] = [l for l in L[i:j] if not l.strip().startswith('**Outcome:**')] + [f'{ind}**Outcome:** {outcome}']
    open(p, 'w').write('\n'.join(L))
def achado(**f):
    p = f'{R}/findings.json'; A = json.load(open(p)) if os.path.exists(p) else []
    assert set(f) == {'id', 'area', 'situation', 'title', 'kind', 'often', 'steps', 'got', 'should', 'source', 'evidence', 'by_hand', 'sure'}, set(f)
    A = [x for x in A if x['id'] != f['id']] + [f]; json.dump(A, open(p, 'w'), ensure_ascii=False, indent=1)
def conta(area):
    t = open(f'{R}/{area}.md').read(); o = re.findall(r'\*\*Outcome:\*\* (right \(API only\)|right|finding|not run)', t)
    k = {}
    for x in json.load(open(f'{R}/findings.json')) if os.path.exists(f'{R}/findings.json') else []:
        if x['area'] == area: k[x['kind']] = k.get(x['kind'], 0) + 1
    return {x: o.count(x) for x in sorted(set(o))}, k
