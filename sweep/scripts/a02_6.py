import mp, copy
from lib import *
P=mp.people(); M=P['mestre']; st=mp.load(); c=st['camps']['um']; C=c['id']; ids=c['chars']
G=lambda who,w: getc(P[who],C,ids[w])
def V(who,w): 
    r=P[who]('GetLiveSession',campaignId=C); return next((x for x in r.get('vitals',[]) if x['characterId']==ids[w]),None)
cast=lambda who,w,s,**k: P[who]('CastSpellOutsideCombat',campaignId=C,casterCharacterId=ids[w],spellKey='spell:'+s,idempotencyKey=key(),**k)
eq=lambda who,w,k,on: (lambda r: r if err(r) else {'character':G(who,w)})(P[who]('SetEquipped',campaignId=C,characterId=ids[w],key=k,equipped=on))
for on in (False,True): r=eq('maga','maga','equipment:leather-armor',on); print(' equip',on,short(r,300) if err(r) else (derived(r['character'])['armorClass'],derived(r['character'])['armorClassDescription'])); print('   vit',V('maga','maga').get('armorClassBase'), short(P['maga']('ListCharacterEffects',campaignId=C,characterId=ids['maga']),200))
print('S8 ritual, not prepared',short(cast('maga','maga','detect-magic',asRitual=True),300)); print('S7 unprepared sleep',short(cast('maga','maga','sleep',slot={'level':1}),300))
print('S22/S10 shield: stow crossbow'); r=eq('tarde','tarde','equipment:crossbow-light',False); print(short(r,300) if err(r) else (derived(r['character'])['armorClass'],derived(r['character'])['armorClassDescription']))
r=eq('tarde','tarde','equipment:shield',False); print(short(r,300) if err(r) else (derived(r['character'])['armorClass']))
r=eq('tarde','tarde','equipment:shield',True); r=eq('tarde','tarde','equipment:crossbow-light',True); print('crossbow back in hand',short(r,300) if err(r) else (derived(r['character'])['armorClass'],derived(r['character'])['armorClassDescription']))
print('S13 warlock holding a druid staff'); a=G('mestre','bruxo'); f=copy.deepcopy(a['sheet']['full']); f['magicItems']=[{'key':'item:staff-of-the-woodlands'},{'key':'item:cloak-of-protection'}]; r=M('UpdateCharacter',campaignId=C,characterId=ids['bruxo'],revision=a['revision'],name=a['name'],sheet={'full':f}); x=r['character']; print([(m['key'],m['id'],m.get('restriction')) for m in x['sheet']['full']['magicItems']])
def att(who,w,i,on=True):
    x=G(who,w); r=P[who]('SetAttunement',campaignId=C,characterId=ids[w],entryId=i,attuned=on,revision=x['revision']); return short(r,350) if err(r) else ('AC',derived(r['character'])['armorClass'],[ (m['key'],m.get('attuned')) for m in r['character']['sheet']['full']['magicItems']])
print(att('bruxo','bruxo','m1')); print('master',att('mestre','bruxo','m1')); print('cloak',att('bruxo','bruxo','m2')); print('twice',att('bruxo','bruxo','m2',False))

sp=lambda who,w,i,**k: P[who]('SpendCharges',campaignId=C,characterId=ids[w],entryId=i,idempotencyKey=key(),**k)
print('S12 staff charge unattuned', short(sp('druida','druida','m6',charges=1),400))
print('wild shape forms',short(P['druida']('ListWildShapeForms',campaignId=C,characterId=ids['druida']),500))
r=P['druida']('AssumeWildShape',campaignId=C,characterId=ids['druida'],beastKey='monster:wolf',idempotencyKey=key()); print('S18',short(r,900))
print('vit',short(V('druida','druida'),900)); d=derived(G('druida','druida')); print('sheet',d['armorClass'],[ (a['ability'][8:11],a['score']) for a in d['abilities']]); print(short(P['druida']('GetCharacterWildShape',campaignId=C,characterId=ids['druida']),1800))
print('cast in beast',short(cast('druida','druida','cure-wounds',slot={'level':1},targetIds=[ids['druida']],rollInApp=True),300))
