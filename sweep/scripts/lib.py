"""A small client of the public API: Connect over JSON, one session a person."""
import requests, re, html, uuid, json, io, os, glob, pickle, sys, time
from urllib.parse import urljoin, urlparse
BASE=os.environ.get('BASE','http://localhost:8080')
ROOT=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
STATE=os.path.expanduser('~/play-4-notes/state')
os.makedirs(STATE,exist_ok=True)
RPC={}
for f in glob.glob(ROOT+'/proto/meurpg/**/*.proto',recursive=True):
    t=open(f).read(); pkg=re.search(r'^package (\S+);',t,re.M)[1]
    for m in re.finditer(r'^service (\w+) \{(.*?)^\}',t,re.M|re.S):
        for r in re.findall(r'^  rpc (\w+)\(',m[2],re.M): RPC[r]=f'/{pkg}.{m[1]}/{r}'
class Err(Exception):
    def __init__(s,st,b): s.status=st; s.body=b; super().__init__(f"{st} {json.dumps(b,ensure_ascii=False)[:900]}")
class Log:
    f=None
def evidence(name): Log.f=open(f'{ROOT}/sweep/evidence/{name}.txt','w')
def say(*a):
    s=' '.join(x if isinstance(x,str) else json.dumps(x,ensure_ascii=False) for x in a); print(s)
    if Log.f: Log.f.write(s+'\n'); Log.f.flush()
def redact(o):
    if isinstance(o,dict): return {k:('<cut>' if 'token' in k.lower() and isinstance(v,str) else redact(v)) for k,v in o.items()}
    if isinstance(o,list): return [redact(x) for x in o]
    return o
class P:
    def __init__(s,name,sub):
        s.name=name; s.s=requests.Session(); s.camp=None; s.enc=None
        p=f'{STATE}/{sub}.cookie'
        if os.path.exists(p): s.cookie=open(p).read()
        else: s.cookie=signin(sub); open(p,'w').write(s.cookie)
    def req(s,m,path,**k):
        h=k.pop('headers',{}); h['Cookie']=s.cookie; h.setdefault('Origin',BASE)
        return requests.request(m,BASE+path,headers=h,**k)
    def __call__(s,rpc,quiet=False,**b):
        if s.camp and 'campaignId' not in b and rpc not in('CreateCampaign',): b['campaignId']=s.camp
        if 'idempotencyKey' in b and b['idempotencyKey'] is True: b['idempotencyKey']=str(uuid.uuid4())
        for _ in range(6):
            r=s.req('POST',RPC[rpc],json=b,headers={'Connect-Protocol-Version':'1'})
            if r.status_code!=429: break
            time.sleep(2)
        try: j=r.json()
        except Exception: j={'raw':r.text[:300]}
        if Log.f and not quiet:
            bb={k:v for k,v in b.items() if k not in('campaignId','idempotencyKey')}
            Log.f.write(f"[{s.name}] {rpc} {json.dumps(redact(bb),ensure_ascii=False)[:600]}\n  -> {r.status_code} {json.dumps(redact(j),ensure_ascii=False)[:700]}\n"); Log.f.flush()
        if r.status_code!=200: raise Err(r.status_code,j)
        return j
    def k(s,rpc,**b): return s(rpc,idempotencyKey=True,**b)
    def t(s,rpc,**b):
        "try: answer or the refusal"
        try: return s(rpc,idempotencyKey=True,**b) if b.pop('_k',True) else s(rpc,**b)
        except Err as e: return {'ERR':e.status,'code':e.body.get('code'),'msg':e.body.get('message'),'details':[d.get('debug') for d in e.body.get('details',[])]}
    def e(s,rpc,**b): return s.t(rpc,encounterId=s.enc,**b)
    def en(s): return s('GetEncounter',quiet=True,encounterId=s.enc).get('encounter')
def signin(sub):
    S=requests.Session()
    r=requests.get(BASE+'/auth/login?return_to=/',allow_redirects=False)
    ck=r.headers['Set-Cookie'].split(';')[0]; loc=r.headers['Location']
    p=requests.get(loc,allow_redirects=False)
    act=re.search(r'<form method="post" action="([^"]*)"',p.text)[1]
    form={'user':sub}
    for n,v in re.findall(r'<input type="hidden" name="([^"]*)" value="([^"]*)">',p.text): form[n]=html.unescape(v)
    q=requests.post(urljoin(loc,html.unescape(act)),data=form,allow_redirects=False)
    d=requests.get(q.headers['Location'],headers={'Cookie':ck},allow_redirects=False)
    return re.search(r'((?:__Host-)?meurpg_session=[^;]+)',d.headers['Set-Cookie'])[1]
def save(o,n): json.dump(o,open(f'{STATE}/{n}.json','w'))
def load(n): return json.load(open(f'{STATE}/{n}.json'))
def png(cols=20,rows=14,px=40,walls=(),fmt='PNG'):
    from PIL import Image,ImageDraw
    im=Image.new('RGB',(cols*px,rows*px),(168,151,122)); d=ImageDraw.Draw(im)
    for c in range(cols+1): d.line([(c*px,0),(c*px,rows*px)],fill=(140,125,100))
    for r in range(rows+1): d.line([(0,r*px),(cols*px,r*px)],fill=(140,125,100))
    for c,r in walls: d.rectangle([c*px,r*px,c*px+px,r*px+px],fill=(46,42,38))
    b=io.BytesIO(); im.save(b,fmt); return b.getvalue()
def upload(p,data,name='mapa.png',camp=None):
    r=p.req('POST','/uploads/images',files=[('campaign_id',(None,camp or p.camp)),('file',(name,data))])
    if Log.f: Log.f.write(f"[{p.name}] POST /uploads/images {name} {len(data)} bytes -> {r.status_code} {r.text[:300]}\n")
    try: return r.status_code,r.json()
    except Exception: return r.status_code,r.text[:300]
def bp(i,n): return ((2*i+1)*10000+n)//(2*n)
