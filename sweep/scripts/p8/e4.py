from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','Og',(4,6)),('mage','Ma',(11,8)),('goblin','G1',(14,14))], first=['Og','Ma','W','K','D','B','G1'], pos={'W':(2,4),'K':(3,6),'D':(2,17),'B':(2,18)}); t.hp('K',38); t.hp('W',32)
t.to('W'); r=c('W','magic-missile',[('Ma',2),('G1',2)],lvl=2); show(t,'5 magic missile','WB'); win(t,'MB')
w=t.windows(); print(short(tr(t.answer,w[0]))) if w else 0
win(t,'MW'); w=t.windows()
if w: print(short(tr(t.answer,w[0],'REACTION_CHOICE_USE',slot=dict(level=1)))); show(t,'the mage uses shield','WB')
t.settle(); t.dmg(); show(t,'5 damage','WB')
r=c('W','misty-step',lvl=2,destination=dict(col=9,row=9)); print('action used, bonus-action spell after a levelled spell')
t.nt('B'); print(short(tr(t.do,'B','CastSpell',casterId=t.id('W'),spellKey='spell:fire-bolt',targets=[dict(combatantId=t.id('Og'))],rollInApp=True)))
