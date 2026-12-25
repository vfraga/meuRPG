from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','G1',(12,8)),('ogre','G2',(15,10))], first=['W','D','K','B','G1','G2'], pos={'W':(3,8),'D':(4,10),'K':(4,7),'B':(8,10)})
c('W','web',lvl=2,at=(13,9)); t.nt('D'); c('D','moonbeam',lvl=2,at=(12,8)); t.nt('G1'); win(t,'M'); t.settle(); t.dmg(); show(t,'C1 ogre 1 turn: web save and moonbeam save','KB'); t.nt('K'); r=tr(t.hit,'K','G1',12,'spell:eldritch-blast'); print('beam', r and (r['roll'].get('mode'),r['roll'].get('outcome'))); t.dmg(); t.nt('W'); show(t,'C1 round 3','KB'); zones(t); zones(t,'B')
t.do('W','EndConcentration',combatantId=t.id('W')); show(t,'the web goes','WB'); zones(t)
t.fight([('ogre','Og',(6,8)),('orc','O1',(5,9))], first=['D','W','K','B','Og','O1'], pos={'W':(4,8),'D':(2,12),'K':(1,1),'B':(1,3)})
c('D','moonbeam',lvl=2,at=(8,9)); t.nt('W')
for i in range(4):
    r=c('W','thunderwave',lvl=1,dir=(1,0)); f=r and [x['save']['outcome'][13:] for x in r['cast']['targets']]; print(f); show(t,'35 thunderwave','D'); t.dmg()
    if not f or 'FAILED' in f: break
    t.nt('W'); t.put('O1',(5,9)); t.put('Og',(6,8))
show(t,'35 pushed into the moonbeam','WD'); win(t,'M'); t.settle(); t.dmg(); show(t,'35 moonbeam save','WD')
