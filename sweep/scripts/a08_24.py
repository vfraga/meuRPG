"""A08 batch 24: a creature the players do not see hits the smith; what each person's page may say is looked at by hand."""
from a08_9 import *
if __name__=='__main__':
    end_any(); rest('LONG',_quiet=True); f=Fight([N,I],[('monster:gargoyle',1),('monster:goblin',1)],order=[G,'Nilo','Ivo'],name='Sombra',hidden=True); at(f,G,8,7); at(f,'Nilo',7,7); at(f,'Ivo',4,11); at(f,'Goblin',12,12); print([(q['label'],q.get('hidden')) for q in f.e()['combatants']],[(q['label']) for q in f.e(n)['combatants']])
    f.to(G); x=f.attack(M,G,'Nilo','basic:0',18,_quiet=True); print(str(x)[:200] if isinstance(x,Err) else x['roll'].get('outcome')); print('N windows',str(f.e(n).get('reactionWindows'))[:900])
