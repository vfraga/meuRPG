from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
# C1 web + moonbeam + beams at the restrained
t.fight([('goblin','G1',(12,9)),('goblin','G2',(13,10)),('goblin','G3',(14,9))], first=['W','D','K','B','G1','G2','G3'], pos={'W':(3,8),'D':(4,10),'K':(4,7),'B':(8,10)}); t.hp('W',32)
c('W','web',lvl=2,at=(13,9)); t.nt('D'); c('D','moonbeam',lvl=2,at=(12,9)); t.nt('K'); r=tr(t.hit,'K','G1',12,'spell:eldritch-blast'); print('beam', r and (r['roll'].get('mode'),r['roll'].get('outcome'),r['roll']['d20'])); r=tr(t.hit,'K','G2',12,'spell:eldritch-blast'); t.dmg(); show(t,'C1 beams','KB'); t.settle(); t.endturn(); t.to('G1') if 'G1' in t.lab else 0; win(t,'M'); t.settle(); t.dmg(); show(t,'C1 goblin 1 turn: web save and moonbeam save','KB'); t.settle(); t.endturn(); t.settle(); t.to('W'); show(t,'C1 round 2','KB'); zones(t); zones(t,'B')
t.do('W','EndConcentration',combatantId=t.id('W')); show(t,'the web goes','WB'); zones(t)
# 35 thunderwave pushes a goblin into the moonbeam
t.fight([('ogre','Og',(6,8)),('orc','O1',(5,9))], first=['D','W','K','B','Og','O1'], pos={'W':(4,8),'D':(2,12),'K':(1,1),'B':(1,3)})
c('D','moonbeam',lvl=2,at=(8,9)); t.nt('W'); 
for i in range(4):
    r=c('W','thunderwave',lvl=1 if i<4 else 2,dir=(1,0)); f=r and [x['save']['outcome'][13:] for x in r['cast']['targets']]; print(f); t.dmg()
    if f and 'FAILED' in f: break
    t.nt('W')
show(t,'35 pushed into the moonbeam','WD'); win(t,'M'); t.settle(); t.dmg(); show(t,'35 moonbeam save','WD')
