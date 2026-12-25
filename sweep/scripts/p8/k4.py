from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
# 32: the druid's dispel on a mage's fly (level 3); 11: the wizard with a web falls
for i in range(3): t.settle()
t.fight([('ogre','Og',(12,9)),('orc','O1',(5,8)),('priest','Pr',(14,12))], first=['W','D','K','B','O1','Pr','Og'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(3,14)})
c('W','web',lvl=2,at=(12,9)); 
for i in range(4):
    t.nt('Og'); t.settle()
    if t.cb('Og').get('conditions'): break
print('Og', t.cb('Og').get('conditions')); t.hp('W',2); t.nt('O1'); show(t,'before the blow',''); tr(t.hit,'O1','W',19,by='M'); t.settle(); t.dmg(); show(t,'11 W falls','WB'); print('W', t.cb('W').get('state'), 'Og', t.cb('Og').get('conditions')); zones(t)
t.nt('Pr'); print([x['spell']['key'] for x in (t.opts('Pr','M')['options'].get('spells') or [])]); r=c('Pr','spirit-guardians',lvl=3,by='M',pact=False); print('Pr', t.cb('Pr').get('concentrationSpell'), [z.get('spellNamePt') for z in t.E().get('zones',[])])
t.nt('D'); c('D','dispel-magic',['Pr'],lvl=3); t.settle(); print('after the dispel:', t.cb('Pr').get('concentrationSpell'), [z.get('spellNamePt') for z in t.E().get('zones',[])]); show(t,'32 dispel','D')
r=tr(t.do,'D','CastSpell',casterId=t.id('D'),spellKey='spell:detect-magic',ritual=True,rollInApp=True)
