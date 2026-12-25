"""A10 extra batch 29: a wolf given to the druid, hurt in a fight, two nights of sleep."""
from a10_14 import *
def cr(cid,l): log(l,[(q.get('name') or q.get('monsterNamePt'),q.get('hitPointsCurrent'),q.get('hitPointsMax')) for q in M('ListCharacterCreatures',characterId=cid,_quiet=True).get('creatures',[])])
def luta(nm):
    f=Fight([D],[('monster:goblin',1)],order=['Sálvia'],name=nm,begin=False); [M.t('SubmitInitiative',encounterId=f.id,combatantId=c['id'],d20Face=k+3,_quiet=True) for k,c in enumerate(f.e()['combatants'])]; M('BeginCombat',encounterId=f.id,_quiet=True); return f
if __name__=='__main__':
    open_log('A10-44-creatures-and-rests'); end_any(); [q for q in M('ListCharacterCreatures',characterId=D,_quiet=True).get('creatures',[])] or M.t('GiveCreature',characterId=D,monsterKey='monster:wolf',name='Cinza'); cr(D,'the druid\'s'); rest('LONG',_quiet=True)
    f=luta('Lobo'); log([(c['label'],c.get('hitPointsCurrent')) for c in f.e()['combatants']]); f.hp('Cinza',2); f.close(); cr(D,'after the fight'); rest('SHORT',_quiet=True); cr(D,'after a short rest'); rest('LONG',_quiet=True); cr(D,'after a long rest'); rest('LONG',_quiet=True); cr(D,'after another long rest'); cr(R,'the cannon'); V(D,d)
    f=luta('Lobo de novo'); log([(c['label'],c.get('hitPointsCurrent')) for c in f.e()['combatants']]); f.close()
