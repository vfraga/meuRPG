from table import *
t = load('u'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(10,10)),('ogre','Og',(15,10)),('goblin','G1',(20,10)),('bandit','Ba',(20,14))], first=['D','W','K','B','O1','Og','G1','Ba'], pos={'D':(5,10)})
r = c('D','moonbeam',lvl=2,at=(10,10)); show(t,'12 moonbeam on orc','DB'); zones(t); zones(t,'D'); zones(t,'B'); print(short(r,600))
t.to('O1'); show(t,'orc starts its turn in it','DB'); win(t); dm(t); show(t,'dmg','DB')
print('move opts'); r=tr(t.walk,'O1',(12,10),by='M'); r=tr(t.walk,'O1',(10,10),by='M'); show(t,'orc leaves and returns on the same turn','DB')
t.to('Og'); r=tr(t.walk,'Og',(11,10),by='M'); show(t,'ogre walks into it','DB'); win(t); dm(t); show(t,'dmg','DB')
t.to('D'); z=t.E()['zones'][0]['id']
r=tr(t.do,'D','MoveSpellZone',zoneId=z,origin=dict(col=20,row=10),byCaster=True); show(t,'moonbeam moved on the goblin (10 sq)','DB'); zones(t)
r=c('D','healing-word',['B'],lvl=1); show(t,'healing word after the move (bonus)','DB')
r=c('D','moonbeam',lvl=2,at=(10,10)); print('second spell')
t.to('G1'); show(t,'goblin turn','DB'); dm(t); show(t,'dmg','DB')
t.to('D'); r=c('D','faerie-fire',lvl=1,at=(20,12)); show(t,'9 faerie fire replaces moonbeam','DB'); zones(t); print(short(r,500))
