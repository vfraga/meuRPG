from at import *
t = open_tab('a11-23-fireball-pack.txt'); C = t.T['ch']
def cast(): return [x for x in t.enc('Pensa').get('log', [])]
import re
e = t.enc(); r = t('Pensa', 'PCombatService/ListPendingDamages', _q=True, encounterId=t.e); print(err(r), str(r)[:200])
