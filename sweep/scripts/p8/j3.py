from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
# C4: a fight that turns
for x in (t.E()['combatants'] if t.enc else []):
    for e in x.get('effects',[]): tr(t.M,'play.v1.LastingEffectService','EndLastingEffect',campaignId=t.camp,encounterId=t.enc,effectId=e['id'],scope='EFFECT_END_SCOPE_THIS',idempotencyKey=idk())
t.fight([('mage','Ma',(12,8)),('orc','O1',(6,12)),('priest','Pr',(13,10))], first=['W','Pr','Ma','D','K','B','O1'], pos={'W':(4,8),'D':(4,11),'K':(4,6),'B':(5,12)})
c('W','haste',['B'],lvl=3) or (t.put('W',(4,12)), c('W','haste',['B'],lvl=3))
t.nt('B'); print('B', t.cb('B').get('effectLabels'), t.cb('B').get('speedFt')); t.hp('B',3)
t.nt('O1'); r=tr(t.hit,'O1','B',19,by='M'); t.settle(); t.dmg(); show(t,'C4 the orc fells B','BD'); 
t.nt('Ma'); r=c('Ma','fireball',lvl=3,at=(4,9),by='M',pact=False); w=t.windows('W'); print('counter window', len(w)); 
if w: print(short(tr(t.answer,w[0],'REACTION_CHOICE_USE',by='W',slot=dict(level=3)),300))
t.settle(); t.dmg(); show(t,'C4 countered','B'); t.nt('D'); t.put('D',(5,11)); print('B before the cure', {k:v for k,v in t.vit('B').items() if 'eath' in k}); r=c('D','cure-wounds',['B'],lvl=2); t.dmg(); show(t,'C4 B up again','BD'); print('B after', {k:v for k,v in t.vit('B').items() if 'eath' in k}, t.vit('B').get('hitPointsCurrent'))
t.hp('W',1); t.nt('O1'); t.put('O1',(5,11+1)) if 0 else t.put('O1',(4,13)); r=tr(t.hit,'O1','W',18,by='M'); t.settle(); t.dmg(); show(t,'C4 W falls: haste ends','WB'); print('B', t.cb('B').get('effectLabels'), t.cb('B').get('conditions'))
c('D','barkskin',['D'],lvl=2,by='M'); t.nt('D'); c('D','barkskin',['D'],lvl=2); print('D conc', t.cb('D').get('concentrating')); t.end(); print('after the fight, casts still on:', short(t.M('play.v1.CastingService','ListSpellCasts',campaignId=t.camp),900)); print('vit D', {k:v for k,v in t.vit('D').items() if 'onc' in k or 'rmor' in k})
