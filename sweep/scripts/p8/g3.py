from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('bandit','B1',(7,5)),('bandit','B2',(8,5)),('wolf','Wo',(7,7)),('ogre','Og',(6,10))])
r = c('W','hold-person',['Wo'],lvl=2); print('16 hold person on a wolf', short(r,500)); show(t,'16','WB'); 
if r: tr(t.undo)
for i in range(4):
    r = c('W','hold-person',['B1','B2'],lvl=3); show(t,'17 hold person two','WB')
    ok = 'FAILED' in short(r,3000)
    if ok: break
    t.undo()
t.to('B'); print('attack mode', ); 
held=[x for x in ('B1','B2') if 'condition:paralyzed' in t.cb(x).get('conditions',[])]; print(held)
t.put('B',{'B1':(6,5),'B2':(9,5)}[held[0]]); r=tr(t.hit,'B',held[0],12); print(short(r,900)); dm(t); show(t,'15 hit on the paralysed','WB')
t.to('B1'); show(t,'to B1','WB'); 
r=t.endturn(); win(t); 
for x in t.windows(): t.answer(x, d20Face=20)
show(t,'15 save of 20 at the end of the turn','WB')
t.to('B2') if t.E()['currentCombatantId']!=t.id('B2') else 0
t.endturn(); win(t,'MW')
for x in t.windows(): t.answer(x, d20Face=20)
show(t,'17 last one free: concentration','WB')
