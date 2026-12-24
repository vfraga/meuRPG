import mp, copy
from lib import *
P=mp.people(); M=P['mestre']; st=mp.load(); c=st['camps']['um']; C=c['id']; ids=c['chars']
G=lambda who,w: getc(P[who],C,ids[w])
sess=M('ListOpenGameSessions',campaignId=C) ; print(short(sess,300)); 
def vit(who='mestre',w=None):
    r=P[who]('GetLiveSession',campaignId=C)
    if err(r): return r
    v={x['name']:x for x in r.get('vitals',[])}; return v if not w else v.get(w)
v=vit(); print({k:(x['hitPointsCurrent'],x['hitPointsMax'],x.get('spellSlots'),x.get('pactSlots'),x.get('attunementOpen'),x.get('prepareOpen')) for k,x in v.items()}); print('art1 reads',list(vit('art1')))
def prep(who,w,l):
    x=G(who,w); return P[who]('SetPreparedSpells',campaignId=C,characterId=ids[w],preparedSpellKeys=['spell:'+s for s in l],revision=x['revision'])
sh=lambda r: short(r,500) if err(r) else ('OK prepared',r['character']['sheet']['full']['preparedSpellKeys'],[i['message'] for i in derived(r['character']).get('issues',[])if 'custom_b' not in i['field']])
L6=['cure-wounds','healing-word','entangle','moonbeam','heat-metal','goodberry']
print('S7 before any rest',sh(prep('druida','druida',L6)))
print('S13 warlock attunes druid staff'); 
print('S15 player edits name', short(P['druida']('UpdateCharacter',campaignId=C,characterId=ids['druida'],revision=G('druida','druida')['revision'],name='Urze B',sheet=G('druida','druida')['sheet']),300))
r=M('TakeRest',campaignId=C,kind='REST_KIND_LONG',idempotencyKey=key(),restoreDawn=True); print('long rest',short(r,200)); v=vit(); print({k:(x.get('attunementOpen'),x.get('prepareOpen')) for k,x in v.items()})
print('S7 seven',sh(prep('druida','druida',L6+['faerie-fire']))); print('S7 off-list',sh(prep('druida','druida',L6[:5]+['fireball']))); print('S7 too high',sh(prep('druida','druida',L6[:5]+['call-lightning'])))
print('S7 circle spell in list',sh(prep('druida','druida',L6[:5]+['barkskin'])))
print('S7 again same rest',sh(prep('druida','druida',L6))); print('S7 master',sh(prep('mestre','druida',L6)))
print('S8 warlock',sh(prep('bruxo','bruxo',['hold-person']))); 
print('S7 wizard not in book',sh(prep('maga','maga',['mage-armor','magic-missile','shield','sleep','fly','misty-step']))); print('S7 wizard',sh(prep('maga','maga',['mage-armor','magic-missile','shield','web','burning-hands','misty-step'])))
print('art1',sh(prep('art1','art1',['cure-wounds','faerie-fire','grease','sanctuary']))) ; print('tarde',sh(prep('tarde','tarde',['cure-wounds','faerie-fire','grease','thunderwave'])))
