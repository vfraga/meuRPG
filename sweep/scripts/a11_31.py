from at import *
t = open_tab('a11-29-imp-by-hand.txt'); C = t.T['ch']; t.until('Sombra')
for b in (dict(conditions=dict(keys=['condition:invisible'])),):
    r = t('MESTRE', 'PCombatService/SetCombatantConditions', _q=True, encounterId=t.e, combatantId=t.id('Diabrete'), **b); print(str(r)[:140] if err(r) else 'ok'); 
    if t.cb('Diabrete').get('conditions'): break
print(json.dumps(t.cb('Diabrete').get('conditions')), t.cur()); print('O sees', [x[0] for x in order(t, 'Rocha')])
t.put('Ogro', 8, 6); t.put('Diabrete', 7, 6); r = t('Sombra', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Diabrete'), targetId=t.id('Ogro'), attackKey='monster:imp#sting-bite-in-beast-form', asReaction=True, d20Faces=[15, 9]); print('sting unseen', err(r) or 'ok', (r.get('roll') or {}).get('mode'), json.dumps((r.get('roll') or {}).get('modeReasons'), ensure_ascii=False)); print('after it', json.dumps(t.cb('Diabrete').get('conditions')))
