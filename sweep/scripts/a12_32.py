"""Tina (own class) is played by the seat 'Vela'; the cleric Vela by the seat 'Pensa'."""
from tab import *
t = Tab('~/T3.json', 'a12-32-own-class.txt'); C = t.T['ch']
t.p['Tina'], t.p['Vela'] = t.p['Vela'], t.p['Pensa']
W = ('MESTRE', 'Tina', 'Brasa')
t.fight([('ogre', 1)], inits=dict(Tina=20, Vela=15, Brasa=10)); O = next(a['key'] for a in t.cb('Ogro').get('attacks', [{'key': 'action:0'}])) if t.cb('Ogro').get('attacks') else None
print(json.dumps({k: v for k, v in t.cb('Ogro').items() if 'ttack' in k or 'ction' in k}, ensure_ascii=False)[:500])
print([(c['label'], c.get('initiative'), c.get('col'), c.get('row')) for c in t.enc()['combatants']])
t.until('Tina'); r = t('Tina', 'PCombatService/GetTurnOptions', encounterId=t.e, combatantId=t.id('Tina')); s = json.dumps(r, ensure_ascii=False); print(err(r))
def walk(o, out):
    if isinstance(o, dict):
        if 'key' in o and ('@mesa' in str(o['key']) or 'namePt' in o and any(w in o['namePt'] for w in ('Remendo', 'Lata', 'Mola'))): out.append({k: v for k, v in o.items() if not isinstance(v, (dict, list)) or len(str(v)) < 160})
        for v in o.values(): walk(v, out)
    elif isinstance(o, list):
        for v in o: walk(v, out)
out = []; walk(r, out); print(json.dumps(out, ensure_ascii=False)[:1800])
g = t('Tina', 'PCombatService/GetSummonOptions', encounterId=t.e, casterId=t.id('Tina'), combatantId=t.id('Tina')); print('summon options', json.dumps(g, ensure_ascii=False)[:500])
