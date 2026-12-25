from tab import *
t = Tab('~/T2.json', 'a12-25-companion.txt'); T = t.T; C = T['ch']; t.setv('Vela', hitPointsCurrent=48); t.setv('Folha', hitPointsCurrent=48)
say('== 34 a companion given by the master drops to 0 in a fight and is healed')
r = t('MESTRE', 'HCharacterService/GiveCreature', characterId=C['Folha'], monsterKey='monster:wolf', name='Bruma'); print(err(r) or 'ok', json.dumps(r, ensure_ascii=False)[:200])
t.fight([('goblin', 1)], chars=['Vela', 'Folha', 'Brasa', 'Sombra', 'Rocha'], inits=dict(Vela=20, Folha=18, Brasa=4, Sombra=5, Rocha=6)); print([(c['label'], c.get('kind'), c.get('placed'), c.get('initiative')) for c in t.enc()['combatants']])
b = next((c['label'] for c in t.enc()['combatants'] if 'Bruma' in c['label']), None); print('in the fight', b)
if b:
    r = t.hp(b, hitPoints=0); print(err(r)); t.show(b, 'MESTRE', 'Folha', 'Brasa'); print('turn comes?', t.until(b)); r = t('Folha', 'PCombatService/RollDeathSave', encounterId=t.e, combatantId=t.id(b), rollInApp=True); print('save', err(r))
    t.cast('Vela', 'healing-word', [b], 1); t.show(b, 'MESTRE', 'Folha')
