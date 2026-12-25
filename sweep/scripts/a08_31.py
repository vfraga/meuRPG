"""A08 batch 31: a hold on something too big, the grappler at 0, blows on the fallen smith, a poison rider on an immune creature, the shove of an immune one."""
from a08_9 import *
ds=lambda f,w,who=M: {k:v for k,v in f.c(w,who).items() if 'eath' in k or k in('hitPointsCurrent','state','dying','stable','conditions')}
if __name__=='__main__':
    open_log('A08-31-big-fallen-immune'); end_any(); rest('LONG',_quiet=True); f=Fight([R,N],[('monster:giant-crocodile',1),('monster:goblin',1),('monster:gargoyle',1)],order=['Nilo','Goblin','Runa'],name='Queda'); X=[q['label'] for q in f.e()['combatants'] if 'rocodilo' in q['label']][0]; at(f,X,9,2); at(f,G,1,12); at(f,'Goblin',7,8); at(f,'Nilo',7,6); at(f,'Runa',3,3); f.to('Nilo'); log([(q['label'],q.get('size'),q.get('col'),q.get('row')) for q in f.e()['combatants']]); 
    at(f,'Nilo',8,4); con(f,'Nilo',X,'GRAPPLE',19,1); at(f,'Nilo',7,7); con(f,'Nilo','Goblin','GRAPPLE',19,1); log('   goblin',conds(f,'Goblin'))
    f.hp('Nilo',4); f.end(n); f.to('Goblin'); o=f.opts('Goblin')['options']['attacks'][0]['attack']; 
    def blow(face,sm):
        x=f.attack(M,'Goblin','Nilo',o['key'],face if not isinstance(face,list) else None,_quiet=True,**({'d20Faces':face} if isinstance(face,list) else {})); log('   goblin d20',face,str(x)[:220] if isinstance(x,Err) else x['roll'].get('outcome')); f.settle()
        for p in f.pend('Goblin'): y=f.dmg(M,p['id'],typedSum=sm,_quiet=True); log('   ',str(y)[:200]) if isinstance(y,Err) else 0
        for p in f.pend('Goblin'): f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True)
        f.settle(); log('   Nilo',ds(f,'Nilo'),'| goblin',conds(f,'Goblin'))
    blow(17,6); log('## a blow on the fallen one, from beside'); f.end(M); f.to('Goblin'); blow([15,3],4) ; f.show('Nilo','',(M,n,r))
