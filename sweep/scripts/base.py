import mp, copy, sys
TAG=sys.argv[1] if len(sys.argv)>1 else 'um'
from lib import *
P=mp.people(); M=P['mestre']; st=mp.load(); c=st['camps'][TAG]; C=c['id']; ids=c['chars']
G=lambda who,w: getc(P[who],C,ids[w])
def V(who,w): 
    r=P[who]('GetLiveSession',campaignId=C); return next((x for x in r.get('vitals',[]) if x['characterId']==ids[w]),None)
cast=lambda who,w,s,**k: P[who]('CastSpellOutsideCombat',campaignId=C,casterCharacterId=ids[w],spellKey='spell:'+s,idempotencyKey=key(),**k)

def eq(who,w,k,on):
    r=P[who]('SetEquipped',campaignId=C,characterId=ids[w],key='equipment:'+k,equipped=on); return short(r,300) if err(r) else (derived(G(who,w))['armorClass'],derived(G(who,w)).get('armorClassDescription'))
def edit(w,who='mestre',name=None,**ch):
    a=G(who,w); f=copy.deepcopy(a['sheet']['full'])
    for k,v in ch.items(): f[k]=v(f.get(k)) if callable(v) else v
    return P[who]('UpdateCharacter',campaignId=C,characterId=ids[w],revision=a['revision'],name=name or a['name'],sheet={'full':f})
def att(who,w,i,on=True):
    x=G(who,w); r=P[who]('SetAttunement',campaignId=C,characterId=ids[w],entryId=i,attuned=on,revision=x['revision']); return short(r,350) if err(r) else ('AC',derived(r['character'])['armorClass'],[ (m['key'],m.get('attuned')) for m in r['character']['sheet']['full']['magicItems']])
rest=lambda k='LONG',**kw: M('TakeRest',campaignId=C,kind='REST_KIND_'+k,idempotencyKey=key(),**kw)
hp=lambda: {x['name']:(x.get('hitPointsCurrent',0),x['hitPointsMax'],x.get('hitPointsTemporary',0),[(s['level'],s.get('used',0),s['total']) for s in x.get('spellSlots',[])],x.get('pactSlots')) for x in M('GetLiveSession',campaignId=C).get('vitals',[])}
def adj(w,**k): 
    r=M('AdjustCharacterVitals',campaignId=C,characterId=ids[w],idempotencyKey=key(),expectedRevision=V('mestre',w).get('revision',0),**k); return short(r,250) if err(r) else 'ok'
