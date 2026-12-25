"""A10 batch 17: haste from before the fight; its caster loses the concentration. Control: the caster starts in the fight. Then: the caster joins late."""
import sys
from a10_14 import *
def run(late,close=True):
    log('## the caster','joins late' if late else 'is there from the start'); end_any(); rest('LONG',_quiet=True); b.t('CastSpellOutsideCombat',casterCharacterId=B,spellKey='spell:haste',slot={'level':3},targetIds=[R],_quiet=True)
    f=Fight([R,D]+([] if late else [B]),[('monster:goblin',1)],order=['Runa','Sálvia','Bela'],name='Chegada')
    if late: f.do(M,'AddCombatants',participants=[{'characterId':B}]); f.do(b,'SubmitInitiative',combatantId=f.c('Bela')['id'],d20Face=10,_quiet=True)
    f.show('Bela','',(M,)); f.show('Runa','hasted',(M,)); f.to('Goblin'); f.attack(M,'Goblin','Bela','basic:0',19,confirmedRules=['MASTER_RULE_REACH'],_quiet=True)
    for q in f.e().get('reactionWindows',[]):
        if not q.get('closedReason') and 'concentrationSave' not in q: M.t('AnswerReaction',encounterId=f.id,windowId=q['id'],answer='REACTION_CHOICE_PASS',_quiet=True)
    P=f.pend('Goblin'); f.dmg(M,P[0]['id'],typedSum=6,_quiet=True); M.t('ApplyPendingDamage',encounterId=f.id,pendingDamageId=P[0]['id'],_quiet=True)
    for q in f.e().get('reactionWindows',[]):
        if not q.get('closedReason') and 'concentrationSave' in q: b.t('ResolveConcentrationSave',encounterId=f.id,windowId=q['id'],d20Face=2)
    f.show('Bela','after the failed save',(M,b)); f.show('Runa','after the failed save',(M,r)); f.tail(2,r); f.to('Runa'); f.show('Runa','on her next turn',(M,r))
    if close: f.close(); E_('after the fight')
if __name__=='__main__':
    open_log('A10-28-late-caster'); run(False); run(True); run(True,False)
