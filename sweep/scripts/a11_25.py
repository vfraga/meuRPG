from at import *
t = open_tab('a11-24-form-back.txt'); C = t.T['ch']; t.heal_all(); t('MESTRE', 'HCharacterService/TakeLongRest', characterId=C['Lia'])
for w in t.enc().get('reactionWindows', []): t('MESTRE', 'PCombatService/AnswerReaction', encounterId=t.e, windowId=w['id'], answer='REACTION_CHOICE_PASS')
t.fight([('ogre', 1), ('goblin', 2)], chars=['Lia', 'Rocha'], inits=dict(Lia=20, Rocha=2)); t.until('Lia'); print(order(t))
gs = [x[0] for x in order(t) if 'oblin' in x[0]]
say('== 7 the horse with no room'); t.put('Lia', 5, 5); t.put('Rocha', 6, 5); t.put(gs[0], 5, 6); t.put(gs[1], 4, 5); t.put('Ogro', 12, 9)
def tf(k): return t('Lia', 'PCombatService/TransformWildShape', encounterId=t.e, combatantId=t.id('Lia'), monsterKey=k)
r = shape(t, 'Lia'); r = tf('monster:riding-horse'); print('horse between three', err(r) or 'ok', json.dumps(r)[:300] if err(r) else ''); print({k: v for k, v in t.cb('Lia').items() if k in ('col', 'row', 'size', 'spanSquares')})
