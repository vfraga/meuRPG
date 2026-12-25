from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
r = t.M.raw(C, 'GetEncounter', dict(campaignId=t.camp))[1].get('encounter')
if r and r.get('id') and not r.get('endedAt'): t.enc=r['id']; t.end()
t.M('play.v1.ResourceService','TakeRest',campaignId=t.camp,kind='REST_KIND_LONG',idempotencyKey=idk()); t.rested=None
cs=next(s for s in ('play.v1.CastingService','play.v1.SpellCastingService','play.v1.CastService') if t.M.raw(s,'ListSpellCasts',dict(campaignId=t.camp))[0]!=404 and t.M.raw(s,'ListSpellCasts',dict(campaignId=t.camp))[0]!=405)
for who,s,l in (('W','mage-armor',1),('D','barkskin',2)): print(s, short(tr(t.P[who],cs,'CastSpellOutsideCombat',campaignId=t.camp,casterCharacterId=t.ch[who],spellKey='spell:'+s,slot=dict(level=l),targetIds=[t.ch[who]],idempotencyKey=idk(),rollInApp=True),300))
t.fight([('mage','Ma',(12,10)),('orc','O1',(5,9)),('druid','Dr',(9,14))], first=['Ma','Dr','W','D','K','B','O1'], pos={'W':(4,8),'D':(4,10),'K':(2,6),'B':(6,10)})
for k in 'WD': print('30 in the fight', k, {a:b for a,b in t.cb(k).items() if 'rmor' in a or 'oncentra' in a}, t.cb(k).get('effectLabels'))
def ent():
    c('Dr','entangle',lvl=1,at=(4,8),by='M',pact=False); show(t,'34 druid entangles','')
t.to('Dr')
for i in range(4):
    ent()
    if t.cb('W').get('conditions'): break
    t.nt('Dr')
t.nt('W'); print('W', t.cb('W').get('conditions')); r=c('W','misty-step',lvl=2,destination=dict(col=9,row=4)); t.settle(); show(t,'34 W steps out','WB'); print('W', t.cb('W').get('conditions'), [e['sourceNamePt'] for e in t.cb('W').get('effects',[])]); r=tr(t.walk,'W',(10,4)); print(short(t.cb('W').get('effects'),900))
