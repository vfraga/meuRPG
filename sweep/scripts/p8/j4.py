from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','O1',(12,9)),('ogre','O2',(15,9))], first=['W','K','D','B','O1','O2'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(11,9)})
S=lambda: ('turn',t.cur(),'W slots',[s.get('used',0) for s in t.vit('W')['spellSlots']],'hp',[t.cb(k).get('hitPointsCurrent') for k in ('B','O1','O2','D')],'D conc',t.cb('D').get('concentrationSpell'),'undoable',t.M(C,'ListCombatLog',campaignId=t.camp,encounterId=t.enc).get('undoableEventId','none')[:8])
print('before',S()); s0=S()[:-2]
c('W','fireball',lvl=3,at=(12,9)); t.dmg(); print('fireball',S()); c('D','flaming-sphere',lvl=2,at=(12,12)); w=tr(t.walk,'W',(3,8)); print('walk',S())
r=tr(t.hit,'O1','W',15,by='M'); 
for i in range(9):
    try: t.undo(); print('undo',i+1,S())
    except Err as e: print('undo refused', e); break
print('all as before:', S()[:-2]==s0); r=c('W','lightning-bolt',lvl=3,dir=(1,0)); t.dmg(); print('again',S()); show(t,'log at the end','WB')
t.nt('K'); c('K','hex',['O1'],lvl=3); tr(t.hit,'K','O1',15,'spell:eldritch-blast'); print(short(t.pend(),600)); t.dmg(); print('hex',S()); show(t,'hex and beam','K')
for i in range(6):
    try: t.undo(); print('undo',i+1,S(), t.vit('K').get('pactSlots'), t.cb('K').get('concentrationSpell'))
    except Err as e: print('undo refused', e); break
