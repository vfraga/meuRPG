from fight import *
evidence('A14-undo-steps')
f=F('b'); f.to('Goblin'); say(f.cur()); f.put('Goblin',11,8)
for i in range(14):
    x=f.att('Goblin','basic:0','Rocha')
    if 'ERR' in x or f.hp('Rocha')['Rocha'][0]<36: break
    f.undo()
say(f.hp('Rocha'))
