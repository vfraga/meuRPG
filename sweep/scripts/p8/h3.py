from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
# 30 buffs before the fight; 34 entangled and misty step; C4
if t.enc:
    try: t.end()
    except Exception: pass
t.M('play.v1.ResourceService','TakeRest',campaignId=t.camp,kind='REST_KIND_LONG',idempotencyKey=idk()); t.rested=None
for who,s,l in (('W','mage-armor',1),('D','barkskin',2)):
    b=dict(campaignId=t.camp,characterId=t.ch[who],spellKey='spell:'+s,slot=dict(level=l),targetCharacterIds=[t.ch[who]],idempotencyKey=idk()); print(s, short(tr(t.P[who],'play.v1.SpellcastingService','CastSpell',**b),500))
t.fight([('mage','Ma',(12,10)),('orc','O1',(5,9)),('druid','Dr',(9,14))], first=['Ma','Dr','W','D','K','B','O1'], pos={'W':(4,8),'D':(4,10),'K':(2,6),'B':(6,10)})
for k in 'WD': print('30 in the fight', k, {a:b for a,b in t.cb(k).items() if 'rmor' in a or 'oncentra' in a}, t.cb(k).get('effectLabels'))
t.to('Dr'); r=c('Dr','entangle',lvl=1,at=(4,8),by='M'); show(t,'34 druid entangles','WB'); zones(t)
t.nt('W'); print('W', t.cb('W').get('conditions')); r=c('W','misty-step',lvl=2,destination=dict(col=9,row=4)); show(t,'34 W steps out','WB'); print('W', t.cb('W').get('conditions'), [e['sourceNamePt'] for e in t.cb('W').get('effects',[])]); r=tr(t.walk,'W',(10,4))
