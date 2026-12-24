from show import *
evidence('A04-prepared-fight')
ps,st=table('a'); M,J=ps[0],ps[1:]; e=M.en()
def mv(l,c,r,**k): x=M.e('MoveCombatant',combatantId=cid(e,l),col=c,row=r,place=True,**k); say('place',l,c,r,{k:x[k] for k in x if k in('ERR','msg','details')} or 'ok')
mv('Ogro',9,6); mv('Ogro',9,5); mv('Ogro',9,4); mv('Goblin 1',12,4); mv('Goblin 2',10,8); mv('Goblin 3',10,9); mv('Goblin 4',13,3); mv('Zorvak das Cinzas',2,2); mv('Dona Ismália',5,4)
for i,p in enumerate(J): say(p.name,M.e('SubmitInitiative',combatantId=cid(e,PARTY[i]['name']),d20Face=[18,15,14,10,9][i]).get('msg','ok'))
say(str(M.e('BeginCombat'))[:300]); 
short(M.en(),'M'); short(J[0].en(),'J1'); log(M,st['enc'],20) if 0 else None
