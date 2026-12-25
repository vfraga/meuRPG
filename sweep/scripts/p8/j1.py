from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
t.fight([('ogre','Og',(5,8)),('orc','O1',(14,3))], first=['D','W','K','B','Og','O1'], pos={'W':(4,8),'D':(2,12),'K':(1,1),'B':(1,3)})
c('D','moonbeam',lvl=2,at=(9,9)); t.nt('W')
for i in range(4):
    r=c('W','thunderwave',lvl=1,dir=(1,0)); f=r and [x['save']['outcome'][13:] for x in r['cast']['targets']]; t.dmg()
    if not f or 'FAILED' in f: break
    t.nt('W'); t.put('Og',(5,8))
show(t,'35 pushed into the moonbeam','W'); zones(t); win(t,'M'); t.settle(); t.dmg(); show(t,'35 after','W')
# C2: wrong slot, found two actions later; the master undoes back to it
t.fight([('orc','O1',(12,9)),('orc','O2',(13,9)),('orc','O3',(12,11))], first=['W','K','D','B','O1','O2','O3'], pos={'W':(4,8),'D':(4,10),'K':(4,6),'B':(11,9)})
def snap(): return dict(o={x['label']:(x.get('hitPointsCurrent'),x.get('state'),x.get('concentrating'),x.get('col'),x.get('row')) for x in t.E()['combatants']}, sl={k:(t.vit(k).get('spellSlots'),t.vit(k).get('pactSlots'),t.vit(k).get('hitPointsCurrent')) for k in t.ch}, turn=t.cur())
s0=snap(); c('W','fireball',lvl=3,at=(12,9)); t.dmg(); print('C2 after', snap()['o']); t.endturn(); tr(t.hit,'K','O1',15,'spell:eldritch-blast'); t.dmg(); t.endturn(); c('D','flaming-sphere',lvl=2,at=(12,10)); 
n=0
while t.vit('W')['spellSlots']!=s0['sl']['W'][0] and n<25:
    try: t.undo(); n+=1
    except Err as e: print('stop',e); break
s1=snap(); print('C2 undone in',n,'steps; the same as before:', s1==s0, {k:(s0[k],s1[k]) for k in s0 if s0[k]!=s1[k]}); r=c('W','lightning-bolt',lvl=3,dir=(1,0)); print('again', bool(r)); show(t,'C2 done again','B'); print([len(t.log(w)) for w in 'MWKDB'])
