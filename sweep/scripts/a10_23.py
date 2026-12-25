"""A10 extra batch 23: the master revives a dead character; what comes back, and a rest after it."""
from a10_14 import *
if __name__=='__main__':
    open_log('A10-38-revive'); end_any(); x=M.t('ReviveCharacter',characterId=I); V(I,i); V(I,M); x=M.t('ReviveCharacter',characterId=I)
    d.t('CastSpellOutsideCombat',casterCharacterId=D,spellKey='spell:healing-word',slot={'level':1},targetIds=[I],typedSum=3); V(I,i); V(I,d)
    rest('LONG',_quiet=True); V(I,i); E_('after')
