from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(6,9)),('ogre','Og',(8,11)),('goblin','G1',(6,4)),('knight','Kn',(9,8))], first=['W','K','B','D','O1','Og','G1','Kn'], pos={'B':(9,13),'W':(5,9),'K':(2,6),'D':(4,12)})
def notes(r): print('  keys', list(r['cast'].keys()), short({k:v for k,v in r['cast'].items() if 'ote' in k or 'aster' in k},900)) if r else None
r=c('W','mage-armor',['W'],lvl=1); show(t,'S15 mage armor in a fight','WB'); print({k:v for k,v in t.cb('W').items() if 'rmor' in k})
t.to('O1'); r=tr(t.hit,'O1','W',9,by='M'); print('14 against 15', r and r['roll']['outcome'], r and r['roll'].get('targetArmorClass')); t.settle(); t.dmg()
t.nt('W'); r=tr(t.hit,'W','Kn',14,'spell:shocking-grasp'); t.put('Kn',(5,8)); r=tr(t.hit,'W','Kn',14,'spell:shocking-grasp'); print(short(r and r['roll'],500)); t.dmg(); show(t,'S5 shocking grasp on the knight in plate','WB'); 
r=tr(t.walk,'W',(3,9)); show(t,'W walks away from orc and knight','W'); win(t); t.settle()
t.nt('W'); r=c('W','fear',lvl=3,dir=(1,0)); show(t,'S43 fear','WB'); notes(r); t.nt('Og'); print(short({k:v for k,v in t.opts('Og').items() if k!='options'},300)); t.settle(); r=tr(t.walk,'Og',(6,10),by='M'); show(t,'frightened ogre walks nearer'); t.endturn(); win(t,'M')
t.nt('D'); r=tr(t.hit,'D','G1',13,'spell:produce-flame'); t.dmg(); show(t,'S8 produce flame','DB')
t.nt('K'); r=c('K','fly',['B'],lvl=3,pact=True); show(t,'S48 fly','KB'); notes(r); print({k:v for k,v in t.cb('B','B').items() if 'peed' in k}, short(t.opts('B','B').get('options',{}).get('economy',{}).get('movement')))
t.nt('B'); r=tr(t.do,'B','MoveCombatant',combatantId=t.id('B'),col=9,row=12,altitudeFt=30); show(t,'B flies up','B')
t.nt('K'); t.do('K','EndConcentration',combatantId=t.id('K')); show(t,'S48 fly ends in the air','KB'); print(short(t.cb('B'),1200)); print(short(t.pend(),400)); win(t)
