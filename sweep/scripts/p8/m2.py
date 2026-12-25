from table import *
"""41: silence over the wizard, a mage and the cleric; what each is told; a verbal reaction; stepping out; thunder"""
t = load('z'); c = lambda *a, **k: tr(t.cast, *a, **k)
co = lambda: print('conditions', {l: t.cb(l).get('conditions') for l in list(t.lab)}, '| W reads of Mg', [x.get('conditions') for x in t.E('W')['combatants'] if x['label'].startswith('Mago')], '| B reads of W', [x.get('conditions') for x in t.E('B')['combatants'] if x['label'] == 'Pensa'])
t.fight([('mage','Mg',(13,9)),('orc','O1',(14,11))], first=['P','W','Mg','B','O1'], pos={'P':(3,8),'W':(10,9),'B':(3,12)})
c('P','silence',lvl=2,at=(12,9)); show(t,'silence laid','WB'); zones(t,'W'); co()
t.nt('W'); print('slots', t.vit('W')['spellSlots']); c('W','fireball',lvl=3,at=(14,11)); c('W','fire-bolt',tg=['Mg']); c('W','misty-step',lvl=2,sq=(6,9)); print('slots after', t.vit('W')['spellSlots'], t.cb('W').get('actionUsed'))
t.nt('Mg'); c('Mg','magic-missile',lvl=1,tg=['W'],by='M'); t.settle()
t.nt('W'); t.put('W',(4,9)); co(); c('W','shatter',lvl=2,at=(13,9)); show(t,'thunder into the silence','WB'); print('pend', len(t.pend())); t.dmg(); show(t,'damage','W')
t.nt('P'); c('P','spiritual-weapon',lvl=2,tg=['O1'],at=(13,11)); t.settle(); t.dmg(); show(t,'spiritual weapon','W'); c('P','sacred-flame',tg=['Mg']); t.dmg(); show(t,'and a cantrip','')
t.do('P','EndConcentration',combatantId=t.id('P')); show(t,'silence ends','WB'); co()
