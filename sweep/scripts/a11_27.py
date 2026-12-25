from at import *
t = open_tab('a11-25-chain3.txt'); C = t.T['ch']; t.heal_all()
print('imp', [(p.get('name'), p.get('hitPointsCurrent')) for p in pets(t, 'Sombra', 'Sombra') or []], 'lata', [(p.get('name'), p.get('hitPointsCurrent')) for p in pets(t, 'Tina', 'Tina') or []])
t.fight([('ogre', 1)], chars=['Sombra', 'Tina'], inits=dict(Sombra=20, Tina=15)); t.until('Sombra'); t.put('Ogro', 8, 6); t.put('Diabrete', 7, 6); t.put('Lata', 10, 6); t.put('Sombra', 3, 6); t.put('Tina', 6, 9); print(order(t))
def atk(who, a, k, face=15, **x):
    r = t(who, 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id(a), targetId=t.id('Ogro'), attackKey=k, d20Face=face, **x); p = (r or {}).get('pendingDamage'); out = err(r) or 'hit'
    if p: out = str(out) + ' dmg ' + str(err(t(who, 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True)) or 'ok')
    print(f'{a} {k[-24:]}:', out, '| ogre', t.cb('Ogro').get('hitPointsCurrent'))
IMP, W = 'monster:imp#sting-bite-in-beast-form', 'monster:wolf#bite'
say('round 1'); atk('Sombra', 'Diabrete', IMP, asReaction=True); atk('Sombra', 'Diabrete', IMP, asReaction=True); t.until('Tina'); atk('Tina', 'Lata', W); atk('Sombra', 'Diabrete', IMP, asReaction=True)
say('the warlock falls to 0'); t('MESTRE', 'PCombatService/AdjustCombatantHitPoints', encounterId=t.e, combatantId=t.id('Sombra'), hitPoints=0); print(order(t)); t.until('Sombra'); atk('Sombra', 'Diabrete', IMP, asReaction=True); t.until('Diabrete'); print('imp helps', t.cur(), err(t('Sombra', 'PContestService/Help', encounterId=t.e, combatantId=t.id('Diabrete'), allyId=t.id('Tina'), targetId=t.id('Ogro'), kind='HELP_KIND_ATTACK')) or 'ok')
say('the artificer falls to 0'); t('MESTRE', 'PCombatService/AdjustCombatantHitPoints', encounterId=t.e, combatantId=t.id('Tina'), hitPoints=0); t.until('Tina'); atk('Tina', 'Lata', W); print(order(t)); print('dodge of its own', json.dumps([(x.get('action', {}).get('namePt'), x.get('enabled')) for x in t('Tina', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Lata'))['options'].get('standardActions', [])]))
