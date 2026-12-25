from table import *
"""an effect an enemy caster holds by concentration, after the fight: a new campaign, two fights, and a long rest between"""
t=load('y'); c = lambda *a, **k: tr(t.cast, *a, **k)
def eff(tag):
    print(tag, 'fight', t.enc[:8])
    for x in t.E()['combatants']:
        print('   ', x['label'], x['id'][:8], x.get('conditions'), [(e['sourceNamePt'],e.get('originPt'),e.get('clockTextPt')) for e in x.get('effects',[])])
pos={'W':(4,8),'D':(4,10),'K':(5,10),'B':(5,8)}
t.fight([('druid','Dr',(9,14)),('orc','O1',(3,9)),('wolf','Wo',(15,3))], first=['Dr','W','D','K','B','O1','Wo'], pos=pos); eff('fight 1, begun')
for i in range(6):
    c('Dr','entangle',lvl=1,at=(4,9),by='M',pact=False)
    if t.cb('W').get('conditions') or t.cb('B').get('conditions'): break
    t.nt('Dr')
eff('entangled'); t.end(); print('--- fight 1 ends; druid and orc are not in the next one')
out=lambda: print('outside', {k:[(e.get('titlePt'),e.get('durationTextPt'),e.get('originPt')) for e in t.P[k]('play.v1.LastingEffectService','ListCharacterEffects',campaignId=t.camp,characterId=t.ch[k]).get('effects',[])] for k in t.ch})
out(); t.M('play.v1.ResourceService','TakeRest',campaignId=t.camp,kind='REST_KIND_LONG',idempotencyKey=idk()); print('--- after a long rest'); out(); t.rested=None
t.fight([('orc','O1',(12,14)),('wolf','Wo',(15,3))], pos=pos, first=['W','D','K','B','O1','Wo']); eff('fight 2, begun')
for k in 'WDKB':
    t.nt(k) if t.cur()!=k else 0; print(k,'walks', bool(tr(t.walk,k,(pos[k][0],pos[k][1]-1 if k in 'WB' else 11))))
