"""Builds the table: campaign, invites, map, session. State (ids) is kept outside the repo."""
from p import *
import zlib, struct
ST=NOTES/'state.json'
S=json.loads(ST.read_text()) if ST.exists() else {}
def save(): ST.write_text(json.dumps(S,indent=1))
def use(c):
    for x in [M]+PL: x.camp=c
if S.get('camp'): use(S['camp'])
def png(cols,rows,px=40):
    w,h=cols*px,rows*px; row=b'\0'+b'\xa8\x97\x7a'*w; raw=row*h
    ch=lambda t,d: struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
    return b'\x89PNG\r\n\x1a\n'+ch(b'IHDR',struct.pack('>IIBBBBB',w,h,8,2,0,0,0))+ch(b'IDAT',zlib.compress(raw))+ch(b'IEND',b'')
COLS,ROWS=20,14
def campaign(name,n=5):
    for x in [M]+PL: x.camp=None
    c=M('CreateCampaign',name=name,xpMode='XP_MODE_ENEMIES',_quiet=True)['campaign']['id']; use(c)
    for x in PL[:n]:
        tok=M('CreateInvite',maxUses=1,expiresIn='3600s',_quiet=True)['token']
        x('AcceptInvite',token=tok,_quiet=True,campaignId=c) if False else _accept(x,tok)
    return c
def _accept(x,tok):
    c=x.camp; x.camp=None; x('AcceptInvite',token=tok,_quiet=True,_key=False); x.camp=c
def upload():
    b='x'+uuid.uuid4().hex; body=(f'--{b}\r\nContent-Disposition: form-data; name="campaign_id"\r\n\r\n{M.camp}\r\n--{b}\r\nContent-Disposition: form-data; name="file"; filename="sala.png"\r\nContent-Type: image/png\r\n\r\n').encode()+png(COLS,ROWS)+f'\r\n--{b}--\r\n'.encode()
    s,h,r=_req_(BASE+'/uploads/images',body,{'Content-Type':f'multipart/form-data; boundary={b}','Cookie':M.cookie,'Origin':BASE}); assert s==201,(s,r); return json.loads(r)['id']
from p import _req as _req_
def make_map():
    m=M('CreateMap',name='Sala da forja',imageId=upload(),_quiet=True)['map']['id']
    M('SetMapRevealed',mapId=m,revealed=True,_quiet=True); M('SetMapGrid',mapId=m,columns=COLS,_quiet=True); return m
mid=lambda i,n:((2*i+1)*10000+n)//(2*n)
def place(m,cid,col,row,show=False):
    M('PlaceMapToken',mapId=m,characterId=cid,xBp=mid(col,COLS),yBp=mid(row,ROWS),_quiet=True)
    if show: M('SetMapTokenHidden',mapId=m,characterId=cid,hidden=False,_quiet=True)
def session(m=None):
    s=M('StartGameSession',_quiet=True)['gameSession']['id']
    if m: M('SetCurrentMap',mapId=m,_quiet=True)
    return s
def scores(*a): return dict(zip(['strength','dexterity','constitution','intelligence','wisdom','charisma'],a))
def sheet(cls,level,sc,race='race:human',sub=None,subrace=None,skills=(),bg=('skill:insight','skill:animal-handling'),**kw):
    c={'classKey':cls,'level':level}
    if sub: c['subclassKey']=sub
    s={'baseScores':scores(*sc),'raceKey':race,'classes':[c],'customBackground':{'name':'Aventureiro','skillKeys':list(bg)},'skillProficiencyKeys':list(skills),'hitPoints':{'method':'HIT_POINTS_METHOD_AVERAGE'}}
    if subrace: s['subraceKey']=subrace
    s.update(kw); return s
def choices(who,s,prefer=()):
    for _ in range(12):
        g=who('PreviewChoices',kind='CHARACTER_KIND_PLAYER',sheet={'full':s},_key=False).get('groups',[]); ch=False; taken=set()
        for gg in g:
            for c in gg.get('choices',[]):
                need=c.get('missing',0)
                if c.get('kind')=='CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT':
                    if need:
                        x=s.setdefault('extraAbilityBonuses',{}); ab=s.pop('_asi',None) or 'constitution'; x[ab]=x.get(ab,0)+need; ch=True
                    continue
                ops=sorted(c.get('options',[]),key=lambda o:0 if o.get('key') in prefer or o.get('namePt') in prefer else 1)
                for o in ops:
                    if need<=0: break
                    k,sk=o.get('key'),o.get('storedKey')
                    if k in c.get('picked',[]) or sk in s.get('featureChoiceKeys',[]) or k in taken or o.get('reasonPt') or o.get('needsText'): continue
                    if k.startswith(('language:','proficiency:')): taken.add(k)
                    s.setdefault('featureChoiceKeys',[]).append(sk); need-=1; ch=True
        if not ch: return
def create(who,name,s,prefer=()):
    choices(who,s,prefer); s.pop('_asi',None)
    r=who('CreateCharacter',kind='CHARACTER_KIND_PLAYER',name=name,sheet={'full':s},_quiet=True)['character']; return r['id']
