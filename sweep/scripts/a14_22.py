from fight import *
evidence('A14-log-two-readers')
f=F('b'); M,J=f.M,f.J; pc=f.st['pcs']
f.put('Esqueleto',14,8); say('hidden skeleton in order for J2?','Esqueleto' in json.dumps(J[1].e('GetEncounter',_k=False)))
f.to('Esqueleto'); say(f.cur()); say('J2 reads the turn of',[ (c.get('label')) for c in J[1].e('GetEncounter',_k=False)['encounter']['combatants']], J[1].e('GetEncounter',_k=False)['encounter'].get('currentCombatantId'))
x=f.att('Esqueleto','basic:0','Breu'); f.win()
for p in (M,J[1],J[2]): say(p.name); log(p,M.enc,4)
