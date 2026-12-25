from at import *
t = open_tab('a11-11-owl-help.txt'); C = t.T['ch']; t.heal_all(); own = 'Pensa'
def win(tag): say(tag + ' windows ' + json.dumps([{k: v for k, v in w.items() if k not in ('id',)} for w in t.enc().get('reactionWindows', [])], ensure_ascii=False)[:700] + ' offers ' + json.dumps({k: v for k, v in t.enc().items() if 'pportunit' in k}, ensure_ascii=False)[:400])
def clear():
    for w in t.enc().get('reactionWindows', []): t('MESTRE', 'PCombatService/AnswerReaction', encounterId=t.e, windowId=w['id'], answer='REACTION_CHOICE_PASS')
for rnd, mode in ((1, None), (2, 'MOVE_MODE_FLY')):
    say(f'== 10 round with mode {mode}'); clear(); t.until('Coruja'); t.put('Coruja', 8, 5); r = t('Pensa', 'PContestService/Help', encounterId=t.e, combatantId=t.id('Coruja'), kind='HELP_KIND_ATTACK', allyId=t.id('Rocha'), targetId=t.id('Ogro')); print('Help', err(r) or 'ok')
    r = t('Pensa', 'PCombatService/MoveCombatant', encounterId=t.e, combatantId=t.id('Coruja'), col=4, row=3, mode=mode); print('off', err(r) or 'ok'); win('after leaving'); clear(); t.end(); t.until('Rocha')
    o = t('Rocha', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Rocha')); t.put('Rocha', 7, 6)
    r = t('Rocha', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Rocha'), targetId=t.id('Ogro'), attackKey='equipment:shortsword', rollInApp=True); print('Rocha', err(r) or json.dumps({k: v for k, v in r['roll'].items() if k in ('mode', 'modeReasons', 'attackRoll')}, ensure_ascii=False)[:500]); p = r.get('pendingDamage'); 
    if p: t('Rocha', 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True)
    last(t, 1)
say('== control: a creature without the trait, the imp flies off'); t.until('Diabrete'); t.put('Diabrete', 8, 5); print(err(t('Sombra', 'PCombatService/MoveCombatant', encounterId=t.e, combatantId=t.id('Diabrete'), col=4, row=3, mode='MOVE_MODE_FLY')) or 'ok'); win('imp'); clear()
say('== 14 the sting given up by the warlock'); t.until('Sombra'); t.put('Diabrete', 8, 5); r = t('Sombra', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Diabrete'), targetId=t.id('Ogro'), attackKey='monster:imp#sting-bite-in-beast-form', asReaction=True, d20Face=15); print('sting', err(r) or json.dumps(r['roll'], ensure_ascii=False)[:300]); p = r.get('pendingDamage')
if p: q = t('Sombra', 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True); print('damage', err(q) or 'ok')
last(t, 1); last(t, 1, 'Rocha'); print('riders', json.dumps(t.enc().get('hitRiders'), ensure_ascii=False)[:600]); print('dagger too:', err(t('Sombra', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Sombra'), targetId=t.id('Ogro'), attackKey='equipment:dagger', rollInApp=True)))
