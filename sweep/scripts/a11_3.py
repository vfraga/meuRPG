from at import *
t = open_tab('a11-3-bite-owl.txt'); C = t.T['ch']; t.heal_all()
print('creatures', [(x.get('name'), x.get('monsterKey'), x.get('origin')) for n in ('Pensa', 'Sombra') for x in pets(t, n)])
t.fight([('ogre', 1)], inits=dict(Lia=20, Folha=18, Rocha=15, Pensa=12, Sombra=8, Tina=5)); print(order(t)); print('waiting', [(c['label'], c.get('initiative')) for c in t.enc()['combatants'] if c.get('initiative') is None])
t.put('Ogro', 8, 6); t.put('Rocha', 10, 6); t.until('Lia'); print(json.dumps(t.v('Lia'), ensure_ascii=False)[:900]); r = t('Lia', 'PPlayService/AssumeWildShape', characterId=C['Lia'], beastKey='monster:wolf'); print('wolf', err(r) or 'ok'); t.end(); t.until('Lia'); t.put('Lia', 7, 6)
say('== 2 the bite, Pack Tactics with Rocha beside the ogre'); o = t('Lia', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Lia')); print(json.dumps(o['options']['attacks'], ensure_ascii=False)[:1500])
t.hit('Lia', 'Ogro', 'monster:wolf#bite', faces=[4, 16], who='Lia', apply=True); last(t, 2); last(t, 1, 'Rocha'); e = t.enc(); print({k: (v if len(str(v)) < 500 else str(v)[:500]) for k, v in e.items() if isinstance(v, list) and v and k not in ('combatants', 'turnGroupIds')})
