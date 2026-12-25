from fight import *
evidence('A14-undo-drop-to-0')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
f.win(); say('Sálvia to 2 HP',R(f.vit('Sálvia',hitPointsCurrent=2)),f.hp('Sálvia')); say('J1 reads',f.ps[1]('GetLiveSession',quiet=True)['vitals'][0].get('hitPointsCurrent'))
def st_():
    c=f.c('Sálvia'); say('  Sálvia',f.hp('Sálvia'),c.get('state'),c.get('conditionNamesPt'),'down' if c.get('down') else '',{k:v for k,v in c.items() if 'eath' in k},'conc',c.get('concentrationSpellNamePt'),'zones',len(f.e().get('zones',[])),'ogre',f.c('Ogro').get('conditionNamesPt'),[x.get('textPt') for x in f.c('Ogro').get('effectLabels',[])])
st_(); f.to('Goblin 1'); f.put('Goblin 1',11,8); say(f.cur()); n=0
while f.hp('Sálvia')['Sálvia'][0]>0 and n<8:
    x=f.att('Goblin 1','basic:0','Sálvia'); f.win(False); n+=1
    if 'ERR' in x: break
    if f.hp('Sálvia')['Sálvia'][0]>0: f.undo()
st_(); say('windows'); f.win(False)
say('two masters tabs undo at once'); import threading; k=M('ListCombatLog',quiet=True,encounterId=M.enc).get('undoableEventId'); r=[0,0]
def u(i): r[i]=R(M.e('UndoLastAction',expectedEventId=k))
T=[threading.Thread(target=u,args=(i,)) for i in(0,1)]; [t.start() for t in T]; [t.join() for t in T]; say(r); st_()
f.undo(); st_(); f.undo(); st_(); log(M,M.enc,4); say('J1 log'); log(S,M.enc,4)
