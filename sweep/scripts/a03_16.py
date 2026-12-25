"""A03 extra batch 16: a Large table creature with a trait the app reads by name and one resistance with a qualifier; its place, reach, and the druid's fire and a plain weapon on it."""
from a10_14 import *
import content
if __name__=='__main__':
    open_log('A03-29-large-table-creature'); end_any(); vitals(R,hitPointsCurrent=35,_quiet=True); rest('LONG',_quiet=True)
    k=content.add('tableCreature',{'namePt':'Mastim de Bronze','baseKey':'monster:wolf','hitPoints':30,'armorClass':14,'size':'CREATURE_SIZE_LARGE','speeds':{'walkFt':40},
      'attacks':[{'namePt':'Presas de Bronze','melee':True,'reachFt':5,'diceCount':2,'diceSides':6,'damageBonus':'3','damageType':'damage-type:piercing','toHit':'5'}],
      'damageMods':[{'kind':'resist','damageTypes':['damage-type:bludgeoning','damage-type:piercing','damage-type:slashing'],'qualifier':'nonmagical'}],
      'traits':[]}); log('key',k)
    if not k: raise SystemExit
    f=Fight([R,B],[(k,1),('monster:goblin',1)],order=['Runa','Bela'],name='Mastim'); G='Mastim de Bronze'; log([(c['label'],c.get('col'),c.get('row'),c.get('sizeSquares') or c.get('spaceSquares') or c.get('size')) for c in f.e()['combatants']]); g=f.c(G); log(str(g)[:900])
    f.to(G); x=f.do(M,'MoveCombatant',combatantId=g['id'],col=5,row=5,_quiet=True); log('moved',str(x)[:120] if isinstance(x,Err) else {q:x.get(q) for q in('stoppedEarly','provoked')}); f.show(G,'',(M,b)); log('at',f.c(G)['col'],f.c(G)['row']); f.attack(M,G,'Runa','basic:1',15,confirmedRules=['MASTER_RULE_REACH'],_quiet=True); f.settle(); f.tail(1,M);
    for p in f.pend(G): log('own attack',str(p)[:420]); f.do(M,'DiscardPendingDamage',pendingDamageId=p['id'],_quiet=True)
    
    o=f.opts(G); log([(a['attack']['key'],a['attack']['namePt'],a['attack'].get('attackBonus'),a['attack']['damage']) for a in o['options']['attacks']]); log('targets',str([(t.get('label'),t.get('distanceFt'),t.get('mode') or t.get('suggestedMode'),t.get('sources') or t.get('modeSources')) for t in o.get('attackTargets',[])])[:900])
    f.to('Runa'); o=f.opts('Runa'); a0=[a['attack'] for a in o['options']['attacks']]; log([(a['key'],a['namePt']) for a in a0]); x=f.attack(r,'Runa',G,a0[0]['key'],19); log(str(x)[:200] if isinstance(x,Err) else 'hit'); f.settle()
    for p in f.pend('Runa'): y=f.dmg(r,p['id'],rollInApp=True,_quiet=True); log(str(y.get('pendingDamage') if not isinstance(y,Err) else y)[:700])
    f.show(G,'after the hammer',(M,r)); f.tail(1,M)
