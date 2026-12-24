from table import *
t = load('v'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('bandit','B1',(7,5)),('bandit','B2',(8,5)),('wolf','Wo',(7,7)),('ogre','Og',(6,10))])
for i in range(6):
    r = c('W','hold-person',['B1','B2'],lvl=3); 
    if short(r,3000).count('FAILED')==2: break
    print('retry', short(r,3000).count('FAILED')); uncast(t)
show(t,'17 hold person two','WB'); t.to('B')
t.put('B',(6,5)); r=tr(t.hit,'B','B1',12); print(short(r and r['roll'],900)); dm(t,total=3); show(t,'15 hit on the paralysed','WB')
t.settle(); 
def end_with_20(k):
    for _ in range(12):
        if t.cur()==k: break
        for x in t.windows(): t.answer(x, d20Face=1) if 'effectSave' in x else t.answer(x)
        t.endturn()
    t.endturn(); win(t,'MWB')
    for x in t.windows(): t.answer(x, d20Face=20)
end_with_20('B2'); show(t,'15 a 20 on the save at the end of the turn','WB'); print('conc', t.cb('W').get('concentrating'))
if t.cb('B1')['state'].endswith('DEFEATED')==False: end_with_20('B1'); show(t,'17 last one free: concentration','WB'); print('conc', t.cb('W').get('concentrating'))
# hold person where everybody saves
t.to('W'); 
for i in range(8):
    r=c('W','hold-person',['B2'],lvl=2)
    if not r or 'SAVED' in short(r,3000): break
    uncast(t)
show(t,'hold person, the only target saves: concentration?','WB'); print('conc', t.cb('W').get('concentrating'))
