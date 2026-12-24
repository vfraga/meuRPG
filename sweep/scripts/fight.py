import zlib,struct,http.client,json
from base import *
def png(w,h):
    row=b'\0'+bytes((168,151,122))*w; d=zlib.compress(row*h)
    ch=lambda t,b: struct.pack('>I',len(b))+t+b+struct.pack('>I',zlib.crc32(t+b))
    return b'\x89PNG\r\n\x1a\n'+ch(b'IHDR',struct.pack('>IIBBBBB',w,h,8,2,0,0,0))+ch(b'IDAT',d)+ch(b'IEND',b'')
def upload(data):
    b='xxsweepxx'; body=(f'--{b}\r\nContent-Disposition: form-data; name="campaign_id"\r\n\r\n{C}\r\n--{b}\r\nContent-Disposition: form-data; name="file"; filename="mina.png"\r\nContent-Type: image/png\r\n\r\n').encode()+data+f'\r\n--{b}--\r\n'.encode()
    c=http.client.HTTPConnection('localhost',8080); c.request('POST','/uploads/images',body,{'Content-Type':'multipart/form-data; boundary='+b,'Origin':'http://localhost:8080','Cookie':'; '.join(f'{k}={v}' for k,v in M.ck.items())}); r=c.getresponse(); t=r.read(); return json.loads(t)['id'] if r.status==201 else print('upload',r.status,t[:200])
def makemap(name='Mina',cols=20,rows=12):
    m=M('CreateMap',campaignId=C,name=name,imageId=upload(png(cols*20,rows*20)),idempotencyKey=key())['map']['id']
    for r in (M('SetMapRevealed',campaignId=C,mapId=m,revealed=True),M('SetMapGrid',campaignId=C,mapId=m,columns=cols),M('SetCurrentMap',campaignId=C,mapId=m)):
        if err(r): print(short(r,300))
    return m
def enc(): 
    r=M('GetEncounter',campaignId=C); return r.get('encounter')
def start(party,monsters,name='Emboscada',mapid=None):
    r=M('StartEncounter',campaignId=C,idempotencyKey=key(),name=name,participants=[{'characterId':ids[w]} for w in party],monsters=[{'creatureKey':'monster:'+k,'count':n} for k,n in monsters],monstersHidden=False,mode='ENCOUNTER_MODE_MAP')
    if err(r): print('start',short(r,400)); return None
    return r['encounter']
def byname(e,n): return next(x for x in e['combatants'] if x['label'].startswith(n))
def E_(who,rpc,**k): return P[who](rpc,campaignId=C,encounterId=ENC[0],**k)
ENC=[None]
def init(e,order=None):
    ENC[0]=e['id']
    for i,x in enumerate(e['combatants']):
        r=M('SubmitInitiative',campaignId=C,encounterId=e['id'],combatantId=x['id'],idempotencyKey=key(),d20Face=max(2,20-i*2)) 
        if err(r) and i<3: print('init',x['label'],short(r,200))
    r=M('BeginCombat',campaignId=C,encounterId=e['id'],idempotencyKey=key()); print('begin','ok' if not err(r) else short(r,300))
