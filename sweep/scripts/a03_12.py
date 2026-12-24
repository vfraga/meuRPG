"""A03 batch 12: poison damage on the bronze race, by a table creature; the fixed 'Bônus no dano' and an own attack."""
from a03_7 import *
from content import add
if __name__=='__main__':
    open_log('A03-15-poison-race'); end_any(); rest('LONG',_quiet=True)
    k=add('tableCreature',{'namePt':'Víbora de Latão','baseKey':'monster:animated-armor','hitPoints':12,'armorClass':12,'damageBonus':3,'attacks':[{'namePt':'Presa de Latão','melee':True,'reachFt':5,'diceCount':2,'diceSides':6,'damageType':'damage-type:poison','toHit':'6','damageBonus':'2'}]})
    f=Fight([R,B],[(k,1)],order=['Runa','Bela']); v='Víbora de Latão'; f.to(v); ru=f.c('Runa'); f.do(M,'MoveCombatant',combatantId=f.c(v)['id'],col=ru['col']+1,row=ru['row']+1,forced=True)
    o=f.opts(v)['options']; log([(a['attack']['namePt'],a['attack'].get('attackBonus'),a['attack'].get('damage')) for a in o['attacks']]); key=[a['attack']['key'] for a in o['attacks'] if a['attack']['namePt']=='Presa de Latão'][0]
    f.attack(M,v,'Runa',key,19); f.settle(); z=f.pend(v); 
    for q in z: f.dmg(M,q['id'],typedSum=9)
    log('pend',json.dumps(f.pend(v),ensure_ascii=False)[:2000]); f.show('Runa','before applying',(M,))
    for q in f.pend(v): f.do(M,'ApplyPendingDamage',pendingDamageId=q['id'])
    f.show('Runa','after',(M,)); f.tail(1); f.tail(1,r)
