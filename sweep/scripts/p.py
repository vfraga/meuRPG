"""A small client of the public API (Connect, JSON) to play a table. Session cookies stay outside the repo."""
import json, os, re, sys, uuid, html, pathlib, urllib.request, urllib.parse, urllib.error, http.client, time, random
from concurrent.futures import ThreadPoolExecutor
BASE='http://localhost:8080'; NOTES=pathlib.Path.home()/'play-3-notes'; EV=pathlib.Path(__file__).resolve().parent.parent/'evidence'
SVC={}
for f in (pathlib.Path(__file__).resolve().parents[2]/'proto').rglob('*.proto'):
    t=f.read_text(); pkg=re.search(r'^package (\S+);',t,re.M)[1]
    for s in re.finditer(r'^service (\w+) \{(.*?)^\}',t,re.S|re.M):
        for r in re.findall(r'^  rpc (\w+)\(',s[2],re.M): SVC.setdefault(r,f'{pkg}.{s[1]}/{r}')
class NoRedir(urllib.request.HTTPRedirectHandler):
    def redirect_request(*a): return None
_op=urllib.request.build_opener(NoRedir)
def _req(url,data=None,headers={}):
    try: r=_op.open(urllib.request.Request(url,data=data,headers=headers),timeout=60)
    except urllib.error.HTTPError as e: r=e
    return r.status if hasattr(r,'status') else r.code, r.headers, r.read()
def signin(n):
    f=NOTES/f'cookie{n}'
    if f.exists(): return f.read_text()
    s,h,b=_req(BASE+'/auth/login?return_to=/'); login=[c.split(';')[0] for c in h.get_all('Set-Cookie') if 'meurpg_login' in c][0]
    au=h['Location']; s,h,b=_req(au); page=b.decode()
    act=html.unescape(re.search(r'<form method="post" action="([^"]*)"',page)[1])
    form={'user':f'devidp-mesa-{n}'}|{html.unescape(a):html.unescape(v) for a,v in re.findall(r'<input type="hidden" name="([^"]*)" value="([^"]*)">',page)}
    s,h,b=_req(urllib.parse.urljoin(au,act),urllib.parse.urlencode(form).encode(),{'Content-Type':'application/x-www-form-urlencoded'})
    s,h,b=_req(h['Location'],headers={'Cookie':login})
    c=[c.split(';')[0] for c in h.get_all('Set-Cookie') if 'meurpg_session' in c][0]; f.write_text(c); return c
class Err(Exception):
    def __init__(s,code,msg,det): s.code,s.msg,s.det=code,msg,det; super().__init__(f'{code}: {msg} {json.dumps(det,ensure_ascii=False)}')
LOG=None
def log(*a):
    line=' '.join(x if isinstance(x,str) else json.dumps(x,ensure_ascii=False) for x in a); print(line[:1500])
    if LOG: LOG.write(line+'\n'); LOG.flush()
def open_log(name):
    global LOG; EV.mkdir(exist_ok=True); LOG=open(EV/(name+'.txt'),'w')
K=lambda: str(uuid.uuid4())
class Person:
    def __init__(s,n,name): s.n,s.name,s.cookie,s.camp=n,name,signin(n),None
    def __call__(s,rpc,_quiet=False,_key=True,**body):
        if s.camp and 'campaignId' not in body: body={'campaignId':s.camp}|body
        if _key and 'idempotencyKey' not in body and rpc[:3] not in('Get','Lis','Pre'): body['idempotencyKey']=K()
        data=json.dumps(body).encode()
        for _ in range(3):
            st,h,b=_req(f'{BASE}/{SVC[rpc]}',data,{'Content-Type':'application/json','Connect-Protocol-Version':'1','Cookie':s.cookie,'Origin':BASE})
            r=json.loads(b or b'{}')
            if st==400 and 'unknown field "idempotency' in r.get('message',''): body.pop('idempotencyKey',None); data=json.dumps(body).encode(); continue
            break
        show={k:v for k,v in body.items() if k not in('campaignId','idempotencyKey')}
        if st!=200:
            det=[d.get('debug',d.get('type')) for d in r.get('details',[])]
            if not _quiet: log(f'[{s.name}] {rpc}',show,'-> REFUSED',r.get('code'),r.get('message'),det)
            raise Err(r.get('code'),r.get('message'),det)
        if not _quiet and rpc[:3] not in('Get','Lis','Pre'): log(f'[{s.name}] {rpc}',show,'->',r if len(json.dumps(r))<900 else {'keys':list(r)})
        return r
    def t(s,rpc,**b):
        try: return s(rpc,**b)
        except Err as e: return e
def both(*fs):
    with ThreadPoolExecutor(len(fs)) as ex: return [f.result() for f in [ex.submit(f) for f in fs]]
M=Person(1,'Mestre'); PL=[Person(i,f'J{i-1}') for i in range(2,7)]
