"""A10 extra batch 21: a pseudodragon's sting (poisoned for 1 hour) on a character; the fight ends; what is left."""
from a10_14 import *
if __name__=='__main__':
    open_log('A10-35-monster-poison'); end_any(); rest('LONG',_quiet=True); f=Fight([R,I],[('monster:pseudodragon',1)],order=['Runa','Ivo'],name='Ferrão'); O=[c['label'] for c in f.e()['combatants'] if c['kind']!='COMBATANT_KIND_PLAYER' and not c.get('ownerCharacterId')][0]; f.to(O); o=f.opts(O)['options']; log(O,[(a['attack']['key'],a['attack']['namePt'],a['attack']['damage']) for a in o['attacks']],[a['action'].get('namePt') for a in o.get('featureActions',[])])
    x=f.attack(M,O,'Ivo','basic:1',19,confirmedRules=['MASTER_RULE_REACH']); f.settle(); P=f.pend(O); log(str(P)[:400]); f.dmg(M,P[0]['id'],typedSum=2); f.do(M,'ApplyPendingDamage',pendingDamageId=P[0]['id']); 
    log('windows',str([q for q in f.e().get('reactionWindows',[]) if not q.get('closedReason')])[:700]); log('pendings',str(f.opts(O).get('pendingDamages'))[:500]); f.show('Ivo','stung',(M,i))
    for q in f.e().get('reactionWindows',[]):
        if not q.get('closedReason') and 'effectSave' in q: i.t('RollEffectSave',encounterId=f.id,windowId=q['id'],d20Face=2)
    f.tail(2,i); f.close(); E_('after the fight')
    log('## a confirmed death'); vitals(I,hitPointsCurrent=24,_quiet=True); f=Fight([B,D,I],[('monster:ogre',1)],order=['Bela','Sálvia','Ivo'],name='Morte'); f.hp('Ivo',0); f.to('Ivo'); i.t('RollDeathSave',encounterId=f.id,combatantId=f.c('Ivo')['id'],d20Face=1); f.end(i); f.to('Ivo'); i.t('RollDeathSave',encounterId=f.id,combatantId=f.c('Ivo')['id'],d20Face=4); f.show('Ivo','three failures',(M,i,b))
    M.t('ConfirmDeath',encounterId=f.id,combatantId=f.c('Ivo')['id']); f.show('Ivo','dead',(M,i,b)); f.to('Sálvia'); f.cast(d,'Sálvia','spell:healing-word',['Ivo'],1); f.close(); d.t('CastSpellOutsideCombat',casterCharacterId=D,spellKey='spell:healing-word',slot={'level':1},targetIds=[I],typedSum=3); rest('LONG',_quiet=True); V(I,i); vitals(I,hitPointsCurrent=1); V(I,i)
