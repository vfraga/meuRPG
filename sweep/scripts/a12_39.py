from tab import *
t = Tab('~/T1.json', 'a12-38-gaps.txt'); C = t.T['ch']; e = t.enc()
for z in e.get('pendingDamages', []): print('left over', err(t('MESTRE', 'PCombatService/DiscardPendingDamage', encounterId=e['id'], pendingDamageId=z['id'])))
say('== 16 a long rest with one dead and one at 0'); t.heal_all(); t.fight([('ogre', 1)], chars=['Brasa', 'Vela'], inits=dict(Brasa=20)); t.hp('Brasa', hitPoints=5); t.until('Ogro'); t.hit('Ogro', 'Brasa', 'basic:0', 15, 60); t.show('Brasa')
print('confirm', err(t('MESTRE', 'PCombatService/ConfirmDeath', encounterId=t.e, combatantId=t.id('Brasa'))) or 'ok'); t('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e); t.setv('Vela', hitPointsCurrent=0); t.setv('Folha', hitPointsCurrent=9)
r = t('MESTRE', 'PResourceService/GetRestPreview', kind='REST_KIND_LONG'); say('preview ' + json.dumps([{k: v for k, v in x.items() if k in ('name', 'noBenefit', 'dead', 'hitPointsCurrent', 'hitPointsMax')} for x in r.get('characters', [])], ensure_ascii=False)); print('rest', err(t('MESTRE', 'PResourceService/TakeRest', kind='REST_KIND_LONG')) or 'ok')
for n in ('Brasa', 'Vela', 'Folha'): say(f'  {n} ' + json.dumps({k: v for k, v in t.v(n).items() if k in ('hitPointsCurrent', 'hitPointsMax', 'dead', 'state')}))
t.heal_all()
