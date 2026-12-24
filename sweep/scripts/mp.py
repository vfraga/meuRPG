"""A small client of the public API for the sweep: signs in the local devidp's users and calls Connect with JSON."""
import http.client, json, re, html, os, uuid, urllib.parse, sys
API=('localhost',8080)
STATE=os.path.expanduser('~/p2-notes/state.json')
def _req(url,method='GET',body=None,headers=None):
    u=urllib.parse.urlparse(url); c=http.client.HTTPConnection(u.hostname,u.port,timeout=30)
    c.request(method,(u.path or '/')+('?'+u.query if u.query else ''),body,headers or {}); r=c.getresponse()
    return r,r.read().decode('utf8','replace')
def _cookies(r):
    out={}
    for k,v in r.getheaders():
        if k.lower()=='set-cookie':
            n,val=v.split(';')[0].split('=',1); out[n]=val
    return out
def signin(sub):
    r,_=_req('http://localhost:8080/auth/login?return_to=/'); ck=_cookies(r); loc=r.getheader('Location')
    _,page=_req(loc)
    act=html.unescape(re.search(r'<form[^>]*action="([^"]+)"',page).group(1)); f={'user':sub}
    for m in re.finditer(r'<input[^>]*type="hidden"[^>]*>',page):
        t=m.group(0); f[re.search(r'name="([^"]*)"',t).group(1)]=html.unescape(re.search(r'value="([^"]*)"',t).group(1))
    r,_=_req(urllib.parse.urljoin(loc,act),'POST',urllib.parse.urlencode(f),{'Content-Type':'application/x-www-form-urlencoded'})
    r,_=_req(r.getheader('Location'),headers={'Cookie':'; '.join(f'{k}={v}' for k,v in ck.items())})
    return _cookies(r)
SVC={}
def _index():
    root=os.path.join(os.path.dirname(os.path.abspath(__file__)),'../../proto/meurpg')
    for d,_,fs in os.walk(root):
        for fn in fs:
            if not fn.endswith('.proto'): continue
            t=open(os.path.join(d,fn)).read(); pk=re.search(r'^package ([\w.]+);',t,re.M).group(1); cur=None
            for l in t.splitlines():
                m=re.match(r'service (\w+)',l); cur=m.group(1) if m else cur
                m=re.match(r'\s+rpc (\w+)\(',l)
                if m: SVC[m.group(1)]=f'/{pk}.{cur}/{m.group(1)}'
_index()
class Err(dict):
    @property
    def ok(self): return False
class P:
    def __init__(s,name,cookies): s.name=name; s.ck=cookies
    def __call__(s,rpc,**b):
        r=s._call(rpc,**b); t=os.environ.get('TRACE')
        if t and 'Invite' not in rpc:
            with open(t,'a') as f: f.write(f"{s.name} {rpc} {short(b,700)}\n   -> {short(r,900)}\n")
        return r
    def _call(s,rpc,**b):
        r,t=_req('http://localhost:8080'+SVC[rpc],'POST',json.dumps(b),{'Content-Type':'application/json','Connect-Protocol-Version':'1','Origin':'http://localhost:8080','Cookie':'; '.join(f'{k}={v}' for k,v in s.ck.items())})
        try: d=json.loads(t)
        except Exception: d={'raw':t[:300]}
        if r.status!=200:
            for x in d.get('details',[]): x.pop('value',None)
            return Err(d,http=r.status)
        return d
def err(d): return isinstance(d,Err)
def key(): return str(uuid.uuid4())
def load(): return json.load(open(STATE)) if os.path.exists(STATE) else {}
def save(d): json.dump(d,open(STATE,'w'),indent=1)
def people():
    st=load()
    return {n:P(n,c) for n,c in st['cookies'].items()}
def short(d,n=600): 
    s=json.dumps(d,ensure_ascii=False); return s if len(s)<=n else s[:n]+'…'
