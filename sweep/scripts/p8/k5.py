from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','Og',(12,9))], first=['D','W','K','B','Og'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(3,14)})
r=c('D','conjure-animals',lvl=3,summon=dict(option=4,creatureKeys=['monster:wolf']*8)); L=lambda: [x['label'] for x in t.E()['combatants']]; print(L()); t.hp('D',2)
t.do('D','EndConcentration',combatantId=t.id('D')); print('after D lets go', L()); show(t,'S47 the wolves go','DW'); t.undo(); print('undone', L(), t.cb('D').get('concentrationSpell'))
