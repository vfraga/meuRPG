"""A10 extra batch 28: a wyrmling's bite of two damage types on a caster who concentrates: the saves asked."""
from a10_26 import *
if __name__=='__main__':
    open_log('A10-43-two-type-bite'); end_any(); clean(); rest('LONG',_quiet=True); f=Fight([R,B],[('monster:black-dragon-wyrmling',1)],order=['Bela','Runa'],name='Mordida'); O=[c['label'] for c in f.e()['combatants'] if c['kind']!='COMBATANT_KIND_PLAYER' and not c.get('ownerCharacterId')][0]
    f.to('Bela'); f.cast(b,'Bela','spell:haste',['Runa'],3,_quiet=True); f.to(O); log([(a['attack']['key'],a['attack']['namePt'],a['attack']['damage']) for a in f.opts(O)['options']['attacks']]); f.attack(M,O,'Bela','basic:0',19,confirmedRules=['MASTER_RULE_REACH'],_quiet=True); f.settle()
    n=0
    while f.pend(O) and n<6:
        n+=1; p=f.pend(O)[0]; log('pending',{k:p.get(k) for k in('status','amount','diceCount','diceSides','damageTypePt')}); log(str(f.dmg(M,p['id'],rollInApp=True,_quiet=True).get('pendingDamage'))[:500]); y=f.do(M,'ApplyPendingDamage',pendingDamageId=p['id'],_quiet=True); log('applied',str(y)[:160] if isinstance(y,Err) else 'ok')
        for w in f.e().get('reactionWindows',[]):
            if not w.get('closedReason') and 'concentrationSave' in w: log('  window',str(w['concentrationSave'])[:200]); b.t('ResolveConcentrationSave',encounterId=f.id,windowId=w['id'],d20Face=15,_quiet=True)
    f.tail(3,b); f.close()
