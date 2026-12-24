from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(12,14)),('bandit','Ba',(8,11)),('wolf','Wo',(6,4))], first=['W','K','B','D','O1','Ba','Wo'], pos={'B':(5,8),'W':(5,9),'K':(2,6),'D':(6,7)})
r=c('W','fly',['B'],lvl=3); show(t,'S48 fly','WB'); print({k:v for k,v in t.cb('B','B').items() if 'peed' in k or 'titude' in k})
t.nt('B'); r=tr(t.walk,'B',(9,6),mode='MOVE_MODE_FLY'); show(t,'B flies','B'); print({k:v for k,v in t.cb('B','B').items() if k in ('airborne','flying','moveMode','altitudeDft','movementLeftFt','aloft')})
t.nt('W'); t.do('W','EndConcentration',combatantId=t.id('W')); show(t,'S48 fly ends in the air','WB'); print(short(t.pend(),400)); win(t); t.settle(); t.dmg()
r=c('W','haste',['B'],lvl=3); t.nt('D'); r=c('D','dispel-magic',['B'],lvl=3); show(t,'32 dispel magic on a hasted friend','DB'); t.settle()
t.nt('W')
for i in range(6):
    r=c('W','hold-person',['Ba'],lvl=2)
    if not r: break
    f=r['cast']['targets'][0].get('save',{}).get('outcome'); print(f, 'concentrating', t.cb('W').get('concentrating'), r['cast'].get('concentrating'))
    if f and f.endswith('SAVED'): show(t,'the bandit saved','WB'); break
    t.nt('W')
