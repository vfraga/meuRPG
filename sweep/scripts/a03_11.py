"""A03 batch 11: poison on the bronze race; who reads the table's creatures; a slow in metres; a creature's own fixed bonus; the summon and 'Encerrar' by the owner."""
from a03_7 import *
if __name__=='__main__':
    open_log('A03-14-race-and-readers'); end_any(); rest('LONG',_quiet=True)
    for w in (r,b,d): log(w.name,'reads creatures of the table:',[e['namePt'] for e in w('ListTableEntries',_quiet=True)['entries'] if 'CREATURE' in e['kind']])
    f=Fight([R,B],[('monster:giant-spider',1),(S['automaton'],1)],order=['Runa','Bela']); f.to('Aranha gigante') if f.c('Aranha gigante') else None
    sp=[c['label'] for c in f.e()['combatants'] if 'ranha' in c['label']][0]; f.to(sp); ru=f.c('Runa')
    f.do(M,'MoveCombatant',combatantId=f.c(sp)['id'],col=ru['col']+1,row=ru['row']+1,forced=True)
    o=f.opts(sp)['options']; log([(a['attack']['key'],a['attack']['namePt'],a['attack'].get('damage')) for a in o['attacks']])
    x=f.attack(M,sp,'Runa',o['attacks'][0]['attack']['key'],19,confirmedRules=['MASTER_RULE_REACH']); log('pend',json.dumps(f.pend(sp),ensure_ascii=False)[:1500])
    for z in f.pend(sp): f.dmg(M,z['id'])
    log('pend',json.dumps(f.pend(sp),ensure_ascii=False)[:2500]); f.tail(1); f.tail(1,r); f.tail(1,b)
