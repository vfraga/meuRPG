from at import *
t = open_tab('a11-1-familiars.txt'); C = t.T['ch']
if t.e: t('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e)
for n in ('Pensa', 'Sombra', 'Folha'):
    g = t(n, 'HCharacterService/GetSummonOptions', characterId=C[n])
    for s in g.get('spells', []): say(f"{n}: {s['spellKey']} {s.get('castingTimePt')} ritual={s.get('ritual')} " + json.dumps([(c['circle'], [(o.get('count'), len(o.get('forms', [])), [f['monsterKey'][8:] for f in o.get('forms', [])][:40]) for o in c['options']]) for c in s['circles']])[:900])
for n, k, nm in (('Pensa', 'owl', 'Coruja'), ('Sombra', 'imp', 'Diabrete')):
    r = t(n, 'PPlayService/CastSummon', characterId=C[n], spellKey='spell:find-familiar', ritual=True, summon=dict(option=0, creatureKeys=['monster:' + k], names=[nm])); print(n, 'calls', err(r) or 'ok')
    print(json.dumps(pets(t, n), ensure_ascii=False)[:600])
print('Rocha reads Pensa\'s creatures:', json.dumps(pets(t, 'Pensa', 'Rocha'), ensure_ascii=False)[:300])
