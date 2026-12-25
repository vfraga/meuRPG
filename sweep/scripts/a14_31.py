from fight import *
evidence('A14-drop-screen')
f=F('b'); M,J=f.M,f.J; f.win(); f.end(); f.win(); f.to('Sálvia'); M.e('SetCombatantConditions',combatantId=f.id('Sálvia'),conditions=dict()); f.vit('Sálvia',hitPointsCurrent=8)
f.cast(J[0],'Sálvia','spell:web',2,origin=dict(col=15,row=4)); f.to('Ogro'); f.put('Ogro',11,10); say(f.cur(),f.hp('Sálvia'),f.c('Sálvia').get('concentrationSpellNamePt'))
for i in range(20):
    x=f.att('Ogro','basic:0','Sálvia')
    if 'ERR' in x or f.hp('Sálvia')['Sálvia'][0]<8: break
    f.undo()
c=f.c('Sálvia'); say(f.hp('Sálvia'),c.get('concentrationSpellNamePt'),c.get('conditions'))
