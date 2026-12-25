from table import *
import sys
"""41: a table with a cleric (P, Prece): silence"""
CHARS['P'] = dict(name='Prece', race='race:human', sub=None, cls='class:cleric', sc='subclass:life', scores=S(12, 12, 14, 8, 16, 10), skills=['skill:medicine', 'skill:religion'], weapons=['equipment:mace'], armor='equipment:chain-shirt', can='sacred-flame guidance thaumaturgy', known='', prep='silence bless spiritual-weapon guiding-bolt healing-word mass-healing-word spirit-guardians hold-person')
t = T(name='A09 prece', who='PWB', prep=dict(W='fireball misty-step magic-missile counterspell shatter shield thunderwave sleep web')); 
pickle.dump(t, open('/root/z.pkl', 'wb')); print({k: t.vit(k).get('spellSlots') for k in 'PW'})
