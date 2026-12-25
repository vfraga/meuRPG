# Round 2 of a fight without a map; Goblin, Esqueleto, Urze and Breu share one total, all in sight.
print(R(M.e('SetCombatantHidden',combatantId=f.id('Esqueleto'),hidden=False)))
for p,n in ((M,'Esqueleto'),(Ro,'Rocha'),(Pa,'Pavio'),(S,'Sálvia')): print(n,R(p.e('EndTurn',expectedCombatantId=f.id(n))),f.cur())
