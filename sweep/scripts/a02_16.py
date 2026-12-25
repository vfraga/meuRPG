from base import *
# C2: wrong skill/prepared, long rest, master fixes, slots and HP stay
print(hp())
print('maga prepare in session before rest',short(P['maga']('SetPreparedSpells',campaignId=C,characterId=ids['maga'],revision=G('maga','maga')['revision'],spellKeys=['spell:mage-armor']),200))
