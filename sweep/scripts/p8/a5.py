from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
def go(): t.fight([('ogre','Og',(4,6)),('mage','Ma',(11,8)),('goblin','G1',(14,14))], first=['Og','Ma','W','K','D','B','G1'], pos={'W':(2,4),'K':(3,6),'D':(2,17),'B':(2,18)})
go(); [t.hp(k,38) for k in 'K']; t.to('Og'); r=tr(t.hit,'Og','K',14,by='M'); win(t,'MK'); dm(t); show(t,'20 ogre hits K','KB'); win(t)
w=t.windows('K')
if w: print(short(tr(t.answer,w[0],'REACTION_CHOICE_USE',by='K',slot=dict(level=3,pact=True),rollInApp=True),900)); show(t,'20 rebuke','KB'); win(t)
for x in t.windows(): t.answer(x, rollInApp=True)
dm(t); show(t,'20 rebuke damage','KB'); print(t.vit('K')['pactSlots'])
t.to('Ma'); r=c('Ma','fireball',lvl=3,at=(2,5),by='M',pact=False); show(t,'18 mage casts fireball','WB'); win(t)
w=t.windows('W')
if w: print(short(tr(t.answer,w[0],'REACTION_CHOICE_USE',by='W',slot=dict(level=2)),300)); print(short(tr(t.answer,w[0],'REACTION_CHOICE_USE',by='W',slot=dict(level=3)),700)); show(t,'18 countered','WB'); print(t.vit('W')['spellSlots'])
win(t); t.settle(); dm(t); print('mage slots',t.opts('Ma').get('npcSpellSlots'))
# cone of cold (5th level) against counterspell level 3: a check
t.to('Ma'); t.settle(); r=c('Ma','cone-of-cold',lvl=5,dir=(-1,0),by='M',pact=False); show(t,'18 mage casts cone of cold (5th)','WB'); win(t)
w=t.windows('W')
if w: print(short(tr(t.answer,w[0],'REACTION_CHOICE_USE',by='W',slot=dict(level=3),rollInApp=True),900)); show(t,'18 counterspell needs a check','WB')
t.settle(); dm(t)
[t.hp(k,30) for k in t.ch]
t.to('W'); t.settle(); print('econ', short(t.opts('W')['options']['economy']))
r=c('W','magic-missile',[('Ma',2),('G1',2)],lvl=2); show(t,'5 magic missile lvl 2','WB'); win(t); 
t.settle('REACTION_CHOICE_USE'); show(t,'the mage uses shield','WB'); dm(t); show(t,'5 damage','WB'); print(t.vit('W')['spellSlots'])
