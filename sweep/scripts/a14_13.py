from fight import *
evidence('A14-dead-by-decree-2')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J; pv=f.st['pcs'][4]
for i in (2,5): c=next(c for c in f.ps[i].en()['combatants'] if c['label']=='Pavio'); say(f.ps[i].name,'reads',{k:c.get(k) for k in('state','hitPointsCurrent','conditionNamesPt','defeated','dead')})
say('turn order while dead'); 
for i in range(4): 
    f.end(); f.win(); say(f.cur())
say('revive',R(M.t('ReviveCharacter',characterId=pv,hitPoints=1))); c=f.c('Pavio'); say({k:c.get(k) for k in('state','hitPointsCurrent','conditionNamesPt')}); say([(v['name'],v.get('hitPointsCurrent')) for v in Pa('GetLiveSession',quiet=True)['vitals']]); log(U,M.enc,3)
