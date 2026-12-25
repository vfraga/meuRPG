from tab import *
t = Tab('~/T2.json', 'a12-30-potion-rest.txt'); T = t.T; C = T['ch']; n = json.load(open('/tmp/nara'))
sx = lambda lv, old: err(t('MESTRE', 'PLastingEffectService/SetExhaustion', characterId=C['Brasa'], level=lv, expectedLevel=old)) or 'ok'
t.fight([('goblin', 1)], chars=['Vela', 'Folha', 'Brasa'], extra=[dict(characterId=n)], inits=dict(Vela=20, Folha=18, Brasa=4, Nara=10)); t.setv('Folha', hitPointsCurrent=0)
f = t.cb('Folha'); t.put('Nara', f['col'] + 1, f['row']); print('nara turn', t.until('Nara')); r = t('Pensa', 'PChargesService/UseConsumable', characterId=n, entryId='m1', targetCharacterId=C['Folha'], rollInApp=True); print('potion', err(r) or 'ok', json.dumps(r, ensure_ascii=False)[:300]); t.show('Folha', 'MESTRE', 'Folha', 'Brasa')
r = t('Pensa', 'PChargesService/UseConsumable', characterId=n, entryId='m1', targetCharacterId=C['Folha'], rollInApp=True); print('again', err(r) or 'ok')
t('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e)
say('== 23 exhaustion 4, then a long rest'); v = lambda: say('   ' + str({k: t.v('Brasa').get(k) for k in ('hitPointsCurrent', 'hitPointsMax')})); t.setv('Brasa', hitPointsCurrent=t.v('Brasa')['hitPointsMax']); v(); r = t('MESTRE', 'PLastingEffectService/ListCharacterEffects', characterId=C['Brasa']); print(json.dumps(r, ensure_ascii=False)[:200]); print(sx(4, 0)); v(); print('rest', err(t('MESTRE', 'PResourceService/TakeRest', kind='REST_KIND_LONG')) or 'ok'); v(); print('level now 3?', sx(0, 3)); v()
