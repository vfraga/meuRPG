from fight import *
evidence('A14-dead-by-decree')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J; pv=f.st['pcs'][4]
short(f.e()); ch=lambda p: {k:v for k,v in p('GetCharacter',characterId=pv,quiet=True)['character'].items() if k in('name','kind','state','status','deadAt','diedAt','dead')}
say('M',ch(M)); say('J5',ch(Pa)); say('J5 session',str(Pa.t('GetLiveSession',_k=False))[:200]); log(U,M.enc,2)
say('write 5 HP',R(f.vit('Pavio',hitPointsCurrent=5)) if any(c['label']=='Pavio' for c in f.e()['combatants']) else 'Pavio is out of the fight')
say(f.undo())
