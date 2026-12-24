"""Small client of the public API for the look: signs in by the devidp and calls Connect JSON."""
import json, re, uuid, html, sys, os, time, pathlib
import requests
BASE = os.environ.get('BASE', 'http://localhost:8080')
SECRET = re.compile(r'"(token|cookie|secret|url|link|inviteUrl|claimUrl|imageUrl)":\s*"[^"]*"')
PKG = {'P': 'play', 'C': 'campaigns', 'H': 'characters', 'M': 'maps', 'R': 'rules', 'N': 'notes', 'I': 'identity'}
LOG = {'f': None}
def evidence(name):
    p = pathlib.Path(__file__).parent.parent / 'evidence' / name
    LOG['f'] = open(p, 'a')
def log(s):
    if LOG['f']: LOG['f'].write(s + '\n'); LOG['f'].flush()
def say(s): print(s); log('# ' + s)
class Person:
    def __init__(s, sub, name=None):
        s.sub, s.name, s.me = sub, name or sub, None
        s.s = requests.Session(); s.s.trust_env = False; s.cookie = None
    def login(s):
        S = s.s
        r = S.get(BASE + '/auth/login?return_to=/', allow_redirects=False)
        lc = '; '.join(c.split(';')[0] for c in r.raw.headers.getlist('Set-Cookie'))
        loc = r.headers['Location']; p = S.get(loc)
        act = html.unescape(re.search(r'<form method="post" action="([^"]*)"', p.text)[1])
        f = {a: html.unescape(b) for a, b in re.findall(r'<input type="hidden" name="([^"]*)" value="([^"]*)">', p.text)}
        f['user'] = s.sub
        r = S.post(requests.compat.urljoin(loc, act), data=f, allow_redirects=False)
        r = requests.get(r.headers['Location'], headers={'Cookie': lc}, allow_redirects=False)
        s.cookie = [c.split(';')[0] for c in r.raw.headers.getlist('Set-Cookie') if 'meurpg_session' in c][0]
        return s
    def call(s, m, body=None, quiet=False, key=True):
        svc, rpc = m.split('/')
        k = svc[0]; svc = svc[1:]
        b = dict(body or {})
        r = requests.post(f'{BASE}/meurpg.{PKG[k]}.v1.{svc}/{rpc}', json=b, headers={'Cookie': s.cookie, 'Connect-Protocol-Version': '1'})
        try: d = r.json()
        except Exception: d = {'raw': r.text[:300]}
        if not quiet:
            log(f'{s.name} {rpc} {json.dumps(b, ensure_ascii=False)}\n  -> {r.status_code} ' + SECRET.sub(r'"\1":"[cut]"', json.dumps(d, ensure_ascii=False))[:2500])
        if r.status_code != 200:
            d['_err'] = r.status_code
        return d
def key(): return str(uuid.uuid4())
def err(d):
    if '_err' not in d: return None
    rs = [x.get('debug', {}).get('reason') for x in d.get('details', []) if isinstance(x.get('debug'), dict)]
    return f"{d.get('code')} {rs} {d.get('message')}"
