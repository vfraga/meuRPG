from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','Og',(12,9))], first=['D','W','K','B','Og'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(3,14)})
for o in range(5):
    r=c('D','conjure-animals',lvl=3,summon=dict(option=o,creatureKeys=['monster:wolf']*8))
    if r: break
L=lambda: [x['label'] for x in t.E()['combatants']]; print(o, L())
if r:
    t.do('D','EndConcentration',combatantId=t.id('D')); print('after D lets go', L()); show(t,'S47 the wolves go','DW'); t.undo(); print('undone', L(), t.cb('D').get('concentrationSpell'))
