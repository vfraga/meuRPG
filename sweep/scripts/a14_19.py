from fight import *
evidence('A14-chain-a-3')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
f.start('Emboscada',[dict(creatureKey='monster:goblin',count=1,hidden=False),dict(creatureKey='monster:ogre',count=1,hidden=False),dict(creatureKey='monster:skeleton',count=1,hidden=True)])
f.begin([],Goblin=(8,8),Ogro=(10,6),Esqueleto=(16,3)); say([c['label'] for c in f.e()['combatants']])
ls=[c['label'] for c in f.e()['combatants']]; gob=[l for l in ls if l.startswith('Goblin')][0]
f.to('Ogro')
for i in range(12):
    x=f.att('Ogro','basic:0','Rocha'); 
    if f.hp('Rocha')['Rocha'][0]<36 or 'ERR' in x: break
    f.undo()
say('wrong target hit',f.hp('Rocha','Pavio')); f.put('Ogro',11,5) if 0 else say('ogre moves',R(M.e('MoveCombatant',combatantId=f.id('Ogro'),col=10,row=5)))
say(f.cur(),[ (o.get('id'),) for o in f.e().get('opportunityOffers',[])][:3])
