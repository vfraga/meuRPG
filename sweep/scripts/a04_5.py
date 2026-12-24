from show import *
evidence('A04-prepared-fight-2')
ps,st=table('a'); M,J=ps[0],ps[1:]; e=M.en()
def mv(p,l,c,r,**k): x=p.e('MoveCombatant',combatantId=cid(M.en(),l),col=c,row=r,**k); say(p.name,'move',l,c,r,k,{k:x[k] for k in x if k in('ERR','msg','details')} or 'ok'); return x
say('## S21 ogre against walls'); mv(M,'Ogro',9,6,forced=True); mv(M,'Ogro',9,5,forced=True); mv(M,'Ogro',10,6,forced=True); mv(M,'Ogro',10,5,forced=True); mv(M,'Ogro',9,4,forced=True)
short(M.en(),'M'); short(J[0].en(),'J1')
say('## S9 trap: who walks on it'); 
mv(J[0],'Sálvia',10,9); short(J[0].en(),'J1'); log(M,st['enc'],4); log(J[0],st['enc'],4); log(J[1],st['enc'],4)
