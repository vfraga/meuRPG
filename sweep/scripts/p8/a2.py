from table import *
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(10,10)),('ogre','Og',(25,4)),('goblin','G1',(20,10)),('bandit','Ba',(20,14))], first=['D','B','W','K','O1','Og','G1','Ba'], pos={'D':(5,10),'B':(9,9)})
t.put('Og',(16,17)); r=c('D','faerie-fire',['O1','Og','Ba','G1'],lvl=1); show(t,'S18 faerie fire on creatures far apart','DB'); print(short(r,900)); uncast(t)
r=c('D','spike-growth',lvl=2,at=(11,10)); show(t,'13 spike growth','DB'); zones(t); zones(t,'B')
t.to('O1'); r=tr(t.walk,'O1',(13,10),by='M'); show(t,'orc walks 3 squares in spikes','DB'); print('left',t.cb('O1').get('movementLeftFt')); print(short(t.pend(),900)); dm(t); show(t,'damage','DB')
t.to('D'); r=c('D','entangle',lvl=1,at=(20,12)); show(t,'S17 entangle replaces spikes','DB'); zones(t); 
t.hp('D',38); 
print(short(t.opts('G1','M')['options'],100)); 
t.to('O1'); t.put('O1',(6,10)); r=tr(t.hit,'O1','D',19,by='M'); dm(t,total=26); show(t,'10 orc hits D for 26','DB'); win(t)
for x in t.windows(): t.answer(x, by='D' if t.windows('D') else 'M', d20Face=2)
show(t,'10 failed concentration save','DB'); zones(t)
