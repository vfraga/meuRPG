from at import *
t = open_tab('a11-25-chain3.txt'); C = t.T['ch']; say('=== played again with the owners really at 0'); t.heal_all()
t.fight([('ogre', 1)], chars=['Sombra', 'Tina'], inits=dict(Sombra=20, Tina=15)); t.until('Sombra'); t.put('Ogro', 8, 6); t.put('Diabrete', 7, 6); t.put('Lata', 8, 5); t.put('Sombra', 7, 7); t.put('Tina', 9, 7)
def atk(who, a, k, **x):
    for f in ({'d20Face': 15}, {'d20Faces': [15, 12]}):
        r = t(who, 'PCombatService/RollAttack', _q=True, encounterId=t.e, attackerId=t.id(a), targetId=t.id('Ogro'), attackKey=k, **f, **x)
        if 'takes' not in str(r): break
    p = (r or {}).get('pendingDamage'); out = err(r) or 'hit'
    if p: out = str(out) + ' dmg ' + str(err(t(who, 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True)) or 'ok')
    print(f'{a} {k[-18:]}:', out if out == 'hit' or 'dmg' in str(out) else str(r)[:260], '| ogre', t.cb('Ogro').get('hitPointsCurrent'))
IMP, W = 'monster:imp#sting-bite-in-beast-form', 'monster:wolf#bite'
def down(n):
    t.until('Ogro'); 
    try: t.hit('Ogro', n, 'basic:0', 18, 38)
    except SystemExit as x: print('hit stopped', x)
    for x in t.enc().get('reactionWindows', []): t('MESTRE', 'PCombatService/AnswerReaction', _q=True, encounterId=t.e, windowId=x['id'], answer='REACTION_CHOICE_PASS')
    print(n, {k: v for k, v in t.cb(n).items() if k in ('hitPointsCurrent', 'state', 'conditions')})
say('round 1'); atk('Sombra', 'Diabrete', IMP, asReaction=True); t.until('Tina'); atk('Tina', 'Lata', W); atk('Tina', 'Lata', W)
say('the warlock falls'); down('Sombra'); t.until('Diabrete'); print('cur', t.cur()); print('the imp helps on its own turn', err(t('Sombra', 'PContestService/Help', encounterId=t.e, combatantId=t.id('Diabrete'), allyId=t.id('Tina'), targetId=t.id('Ogro'), kind='HELP_KIND_ATTACK')) or 'ok'); t.until('Sombra'); print('cur', t.cur()); atk('Sombra', 'Diabrete', IMP, asReaction=True)
t.until('Tina'); atk('Tina', 'Lata', W)
say('the artificer falls'); down('Tina'); t.until('Tina'); print('cur', t.cur()); atk('Tina', 'Lata', W); print('Lata moves', err(t.walk('Tina', 'Lata', 9, 5)) if hasattr(t, 'walk') else ''); o = t('Tina', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Lata')); say(json.dumps(o, ensure_ascii=False)[:900]); print(order(t))
