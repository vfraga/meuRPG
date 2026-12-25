"""A10 batch 13: exhaustion with Aid and rests; Aid twice; resistance potion in a fight; hurt outside a fight while concentrating; joining a running fight with effects on."""
from a10_7 import *
if __name__=='__main__':
    open_log('A10-23-combined'); end_any(); 
    for e in eff(): M.t('EndLastingEffect',effectId=e['id'],scope='EFFECT_END_SCOPE_ALL',_quiet=True)
    vitals(I,hitPointsCurrent=9,_quiet=True); rest('LONG',_quiet=True); E_('start')
    prep(n,N,['spell:aid','spell:cure-wounds',S['fumes']])
    log('## exhaustion 4 halves the maximum; Aid on top; a long rest'); M.t('SetExhaustion',characterId=R,level=4); V(R,r); out(n,N,'aid',2,[R,I,N]) ; V(R,r)
    log('Aid a second time, on the same three'); x=n.t('CastSpellOutsideCombat',casterCharacterId=N,spellKey='spell:aid',slot={'level':2},targetIds=[R,I,N]); log(str(x)[:200] if isinstance(x,Err) else ''); V(R,r); V(I,i)
    rest('SHORT',_quiet=True); V(R,r); V(I,i); rest('LONG',_quiet=True); V(R,r); V(I,i); V(N,n)
    log('## 24 potion of fire resistance, then a fight with a fire source; Bela joins late'); give(R,['item:potion-of-resistance-fire']); en=[q['id'] for q in items_of(R) if 'resistance' in q['key']]; r.t('UseConsumable',characterId=R,entryId=en[0]); E_('drunk')
    f=Fight([R,D,I],[('monster:fire-elemental',1)],order=['Sálvia','Runa','Ivo'],name='Fogo'); O=[c['label'] for c in f.e()['combatants'] if 'ogo' in c['label'] or 'lem' in c['label']]; log('fire creature',O); f.show('Runa','with the potion',(M,r,b)); f.to(O[0])
    o=f.opts(O[0])['options']['attacks'][0]['attack']; log(o['key'],o['damage'],o.get('damageTypePt')); ec=f.c(O[0]); rc=f.c('Runa'); M.t('MoveCombatant',encounterId=f.id,combatantId=ec['id'],col=rc['col']+1,row=rc['row'],_quiet=True)
    f.attack(M,O[0],'Runa',o['key'],18); P=f.pend(O[0]); log('pending',str(P)[:600]); 
    if P: f.dmg(M,P[0]['id'],typedSum=12); M.t('ApplyPendingDamage',encounterId=f.id,pendingDamageId=P[0]['id'],_quiet=True)
    f.show('Runa','hit by fire',(M,r,b)); f.tail(1,r); f.close(); 
    log('## 21 hurt outside a fight while concentrating'); rest('LONG',_quiet=True); out(b,B,'haste',3,[R]); v=vit(B); x=vitals(B,hitPointsCurrent=v['hitPointsCurrent']-12); log({k:q for k,q in x.items() if k!='vitals'} if not isinstance(x,Err) else str(x)); vitals(B,hitPointsCurrent=0,_quiet=True); log('at 0, running:',str(M('ListSpellCasts',_quiet=True).get('active'))[:200]); E_('after')
