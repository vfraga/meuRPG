"""A10 batch 15: joining a running fight with Aid, mage armor and haste on; hit dice after a fight starts; two players spend at once; the master undoes after a rest between turns."""
from a10_14 import *
open_log('A10-27-late-joiner'); end_any(); EX(0); vitals(B,hitPointsCurrent=20,_quiet=True); vitals(I,hitPointsCurrent=9,_quiet=True); rest('LONG',_quiet=True)
b.t('CastSpellOutsideCombat',casterCharacterId=B,spellKey='spell:mage-armor',slot={'level':1},targetIds=[B],_quiet=True); n.t('CastSpellOutsideCombat',casterCharacterId=N,spellKey='spell:aid',slot={'level':2},targetIds=[R,B,I],_quiet=True); b.t('CastSpellOutsideCombat',casterCharacterId=B,spellKey='spell:haste',slot={'level':3},targetIds=[R],_quiet=True); E_('before the fight')
f=Fight([R,D],[('monster:goblin',1)],order=['Runa','Sálvia'],name='Chegada'); f.show('Runa','starts the fight hasted',(M,r,b)); f.to('Goblin'); f.to('Runa')
import re
names=[k for k in __import__('p').SVC if re.search('Join|AddCombatant|AddParticipant|Reinforce',k)]; log('rpcs',names)
