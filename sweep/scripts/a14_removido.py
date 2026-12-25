"""a fight's log after an NPC was removed: every attack line, for the master and two players"""
from fight import *
ENC[0]=sys.argv[2]
for w in ('mestre','druida','art1'):
    r=E_(w,'ListCombatLog'); es=[x for q in r['rounds'] for x in q.get('entries',[])]; print(w,'lines',len(es))
    for x in es:
        if 'ATTACK' in x['kind']: print('  ',{k:x.get(k) for k in ('round','actorLabel','attackerLabel','targetLabel','weaponName','damage','hidden','hit')},[k for k in x if 'abel' in k])
