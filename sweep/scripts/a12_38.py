from tab import *
t = Tab('~/T1.json', 'a12-38-gaps.txt'); C = t.T['ch']; O = 'basic:0'; t.heal_all()
ex = lambda n, a, b: err(t('MESTRE', 'PLastingEffectService/SetExhaustion', characterId=C[n], level=a, expectedLevel=b)) or 'ok'
say('== 9 a lowered maximum: Brasa 31, halved to 15 by exhaustion 4, has 5: 19 leaves her dying, 20 kills')
for dmg in (19, 20):
    t.heal_all(); print(ex('Brasa', 4, 0)); t.fight([('ogre', 1)], inits=dict(Brasa=20)); t.hp('Brasa', hitPoints=5); t.show('Brasa'); c = t.cb('Brasa'); t.until('Ogro'); say(f'damage {dmg}'); t.hit('Ogro', 'Brasa', O, 15, dmg); t.show('Brasa', 'MESTRE', 'Brasa')
    t('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e); print(ex('Brasa', 0, 4))
say('== 16 a long rest with one dead and one at 0'); t.heal_all(); t.fight([('ogre', 1)], inits=dict(Rocha=20)); t.hp('Rocha', hitPoints=5); t.until('Ogro'); t.hit('Ogro', 'Rocha', O, 15, 60); t.show('Rocha')
print('confirm', err(t('MESTRE', 'PCombatService/ConfirmDeath', encounterId=t.e, combatantId=t.id('Rocha'))) or 'ok'); t('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e); t.setv('Vela', hitPointsCurrent=0); t.setv('Folha', hitPointsCurrent=9)
r = t('MESTRE', 'PResourceService/GetRestPreview', kind='REST_KIND_LONG'); say('preview ' + json.dumps([{k: v for k, v in x.items() if k in ('name', 'noBenefit', 'dead', 'hitPointsCurrent', 'hitPointsMax')} for x in r.get('characters', [])], ensure_ascii=False)); print('rest', err(t('MESTRE', 'PResourceService/TakeRest', kind='REST_KIND_LONG')) or 'ok')
for n in ('Rocha', 'Vela', 'Folha'): say(f'  {n} ' + json.dumps({k: v for k, v in t.v(n).items() if k in ('hitPointsCurrent', 'hitPointsMax', 'dead', 'state')}))
t.heal_all()
