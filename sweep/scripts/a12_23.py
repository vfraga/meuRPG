from tab import *
t = Tab('~/T1.json', 'a12-31-rest-exhaustion.txt'); C = t.T['ch']; e = t.enc(); t('MESTRE', 'PCombatService/EndEncounter', encounterId=e['id']); t.heal_all()
v = lambda k: say(k + ' ' + str({x: t.v('Rocha').get(x) for x in ('hitPointsCurrent', 'hitPointsMax')})); v('before')
print(err(t('MESTRE', 'PLastingEffectService/SetExhaustion', characterId=C['Rocha'], level=4, expectedLevel=0)) or 'ok'); v('level 4')
r = t('MESTRE', 'PResourceService/GetRestPreview', kind='REST_KIND_LONG'); print(json.dumps([x for x in r['characters'] if x['name'] == 'Rocha'], ensure_ascii=False)); print(err(t('MESTRE', 'PResourceService/TakeRest', kind='REST_KIND_LONG')) or 'rested'); v('after the long rest'); t.p['Rocha']; print('second long rest', err(t('MESTRE', 'PResourceService/TakeRest', kind='REST_KIND_LONG')) or 'rested'); v('after a second')
print(err(t('MESTRE', 'PLastingEffectService/SetExhaustion', characterId=C['Rocha'], level=0, expectedLevel=2)) or 'ok'); t.heal_all()
