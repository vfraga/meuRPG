from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('orc','O1',(8,10)),('ogre','Og',(12,12)),('goblin','G1',(6,4)),('orc','O2',(14,4))], first=['W','B','K','D','O1','Og','G1','O2'], pos={'B':(3,5),'W':(2,4)})
r=c('W','haste',['B'],lvl=3); show(t,'23 haste','WB'); x=t.cb('B','B'); print({k:v for k,v in x.items() if 'peed' in k or 'rmor' in k})
t.to('B'); o=t.opts('B','B'); print('extra', short(o.get('extraAction'))); t.put('B',(7,10))
print(short(tr(t.hit,'B','O1',2)['roll'],200)); print(short(tr(t.hit,'B','O1',2)['roll'],100)); r=tr(t.hit,'B','O1',2,useExtraAction=True); print('extra attack ok',bool(r)); r=tr(t.hit,'B','O1',2,useExtraAction=True); print('second extra',bool(r)); 
t.to('W'); r=t.do('W','EndConcentration',combatantId=t.id('W')); show(t,'23 haste ends by W','WB')
t.to('B'); print('B econ after haste', short(t.opts('B','B')['options']['economy'])); r=tr(t.hit,'B','O1',12); r=tr(t.walk,'B',(6,10))
t.endturn(); show(t,'after lethargic turn','WB'); 
t.to('K'); r=c('K','invisibility',['W'],lvl=3,pact=True); show(t,'24 invisibility','KW')
t.to('W'); print('B reads W', short(t.cb('W','B').get('effectLabels')),t.cb('W','B').get('conditions'), 'K reads', t.cb('W','K').get('conditions'))
r=c('W','scorching-ray',[('O2',3),('G1',1)],lvl=3); show(t,'29 scorching ray by the invisible W: 3 orc 1 goblin','WKB'); print(short(r,2500)); dm(t); show(t,'29 damage','WKB'); print('K conc', t.cb('K').get('concentrating'))
