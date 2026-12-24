"""Small client of the public API (Connect, JSON) for the A09 look. Sign-in follows tableload."""
import json, re, html, uuid, struct, zlib, os, sys, time
import requests
from urllib.parse import urljoin
BASE = os.environ.get('BASE', 'http://localhost:8080')
COLS, ROWS = 30, 20
class Err(Exception):
    def __init__(s, code, msg, det): s.code, s.msg, s.det = code, msg, det; super().__init__(f'{code}: {msg} {json.dumps(det, ensure_ascii=False)[:900]}')
class Person:
    def __init__(s, sub):
        s.sub = sub; w = requests.Session(); w.trust_env = False
        r = w.get(BASE + '/auth/login?return_to=/', allow_redirects=False)
        lc = r.headers['Set-Cookie'].split(';')[0]
        idp = requests.Session(); idp.trust_env = False
        a = r.headers['Location']; p = idp.get(a)
        act = re.search(r'<form method="post" action="([^"]*)"', p.text).group(1)
        f = {'user': sub}
        for n, v in re.findall(r'<input type="hidden" name="([^"]*)" value="([^"]*)">', p.text): f[n] = html.unescape(v)
        q = idp.post(urljoin(a, html.unescape(act)), data=f, allow_redirects=False)
        d = requests.get(q.headers['Location'], headers={'Cookie': lc}, allow_redirects=False)
        s.cookie = re.search(r'(__Host-meurpg_session=[^;]+)', d.headers['Set-Cookie']).group(1)
        s.h = requests.Session(); s.h.trust_env = False; s.h.headers['Cookie'] = s.cookie; s.h.headers['Origin'] = BASE
    def raw(s, svc, m, body):
        r = s.h.post(f'{BASE}/meurpg.{svc}/{m}', json=body, headers={'Connect-Protocol-Version': '1'})
        try: j = r.json()
        except Exception: j = {'code': str(r.status_code), 'message': r.text[:300]}
        return r.status_code, j
    def __call__(s, svc, m, **b):
        for _ in range(4):
            st, j = s.raw(svc, m, b)
            if st == 200: return j
            if j.get('code') in ('aborted', 'unavailable'): time.sleep(.2); continue
            break
        raise Err(j.get('code'), j.get('message'), [d.get('debug', d.get('type')) for d in j.get('details', [])])
def idk(): return str(uuid.uuid4())
def png(w, h):
    raw = b''.join(b'\0' + b'\xa8\x97\x7a' * w for _ in range(h))
    def c(t, d): x = t + d; return struct.pack('>I', len(d)) + x + struct.pack('>I', zlib.crc32(x))
    return b'\x89PNG\r\n\x1a\n' + c(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0)) + c(b'IDAT', zlib.compress(raw)) + c(b'IEND', b'')
C = 'play.v1.CombatService'; PL = 'play.v1.PlayService'; CH = 'characters.v1.CharacterService'; MP = 'maps.v1.MapService'; CA = 'campaigns.v1.CampaignService'
def mid(i, n): return ((2 * i + 1) * 10000 + n) // (2 * n)
