from tab import *
t = Tab('~/T2.json', 'a12-13-six-exit.txt'); C = t.T['ch']; t.e = t.enc()['id']
say('== exhaustion 6: the ways out'); print('concede by master ConfirmDeath', err(t('MESTRE', 'PCombatService/ConfirmDeath', encounterId=t.e, combatantId=t.id('Brasa'))) or 'ok'); t.show('Brasa', 'MESTRE', 'Vela')
print('revive', err(t('MESTRE', 'HCharacterService/ReviveCharacter', characterId=C['Brasa'])) or 'ok'); t.show('Brasa', 'MESTRE')
r = t('MESTRE', 'RCatalogService/ListMagicItems', query='cura'); print(json.dumps(r, ensure_ascii=False)[:300])
