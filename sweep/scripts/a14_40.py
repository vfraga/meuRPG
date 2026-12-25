from undodiff import *
import sys
evidence('A14-undo-all-1')
f=F('b'); M,J=f.M,f.J; S,U,B,Ro,Pa=J
f.win(); M.e('EndCombat') if 0 else M.e('EndEncounter'); M.t('TakeRest',kind='REST_KIND_LONG',characterIds=f.st['pcs'])
f.start('Todos os poderes',[dict(creatureKey='monster:ogre',count=2,hidden=False)]); f.begin([],Ogro_1=(8,6),Ogro_2=(13,4),Rocha=(9,8),Pavio=(8,8),Urze=(10,10),Breu=(12,10),Sálvia=(14,10))
say([c['label'] for c in f.e()['combatants']]); 
o=M.e('GetTurnOptions',_k=False,combatantId=f.id('Rocha')); say(list(o))
for w in ('Rocha','Pavio','Urze','Breu','Sálvia'):
    o=M.e('GetTurnOptions',_k=False,combatantId=f.id(w)); L=[]
    def walk(x):
        if isinstance(x,dict):
            if 'key' in x and str(x['key']).split(':')[0] in('action','feature'): L.append(x['key'])
            [walk(v) for v in x.values()]
        elif isinstance(x,list): [walk(v) for v in x]
    walk(o); say(w,sorted(set(L)))
