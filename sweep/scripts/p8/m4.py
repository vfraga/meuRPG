from table import *
"""cleric: bless, guiding bolt, spiritual weapon, mass healing word, spirit guardians, sacred flame, on the map"""
t = load('z'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','Og',(7,8)),('orc','O1',(9,11))], first=['P','B','W','Og','O1'], pos={'P':(3,8),'W':(2,12),'B':(7,7) if 0 else (5,10)})
c('P','bless',lvl=2,tg=['P','W','B','Og']); c('P','bless',lvl=1,tg=['P','W','B']); show(t,'bless','B'); print([(k,[(e['sourceNamePt'],e.get('modifiersPt')) for e in t.cb(k).get('effects',[])]) for k in 'PWB'])
t.nt('B'); t.put('B',(6,10)); r=tr(t.hit,'B','Og',face=12); t.settle(); t.dmg(); show(t,'blessed attack','B')
t.nt('P'); c('P','spirit-guardians',lvl=3); show(t,'spirit guardians: bless goes','WB'); zones(t); t.nt('Og'); t.put('Og',(5,7)); win(t,'M'); t.settle(); t.dmg(); show(t,'ogre near the priest','W')
t.nt('P'); c('P','spiritual-weapon',lvl=2,tg=['O1'],sq=(6,11)); c('P','spiritual-weapon',lvl=2,sq=(6,11)); c('P','sacred-flame',tg=['O1']); t.settle(); t.dmg(); show(t,'weapon, then a cantrip','W')
t.M(C,'AdjustHitPoints',campaignId=t.camp,encounterId=t.enc,combatantId=t.id('W'),damage=20,idempotencyKey=idk()) if 0 else None
t.nt('P'); c('P','mass-healing-word',lvl=3,tg=['P','W','B']); show(t,'mass healing word','WB'); print([(k,t.vit(k).get('spellSlots')) for k in 'P'])
