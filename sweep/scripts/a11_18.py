from at import *
t = open_tab('a11-18-rider-window.txt'); C = t.T['ch']; O = 'basic:0'
st = lambda who: json.dumps([{k: v for k, v in x.items() if k in ('kind', 'forYou', 'answerNow', 'unanswered', 'deadlineAt', 'expiresAt', 'canAnswer', 'options')} for x in t.enc(who).get('reactionWindows', [])])
def setup():
    print('horse', err(t('MESTRE', 'HCharacterService/GiveCreature', characterId=C['Rocha'], monsterKey='monster:riding-horse', name='Pingo')) or 'ok'); t.fight([('ogre', 1)], chars=['Rocha', 'Lia'], inits=dict(Rocha=20, Lia=1)); t.until('Rocha'); t.put('Pingo', 3, 10); t.put('Rocha', 5, 10); print('mount', err(t('Rocha', 'PCombatService/MountCombatant', encounterId=t.e, riderId=t.id('Rocha'), mountId=t.id('Pingo'))) or 'ok'); t.until('Ogro'); t.put('Ogro', 5, 10)
for how in ('blow', 'by hand'):
    for w in t.enc().get('reactionWindows', []): t('MESTRE', 'PCombatService/AnswerReaction', encounterId=t.e, windowId=w['id'], answer='REACTION_CHOICE_PASS')
    setup(); say(f'== the horse at 0 by {how}'); t0 = time.time()
    if how == 'blow':
        r = t('MESTRE', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Ogro'), targetId=t.id('Pingo'), attackKey=O, d20Face=18); p = r['pendingDamage']; q = t('MESTRE', 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True); print('rolled', err(q)); 
        if t.cb('Pingo').get('hitPointsCurrent'): print('left', t.cb('Pingo').get('hitPointsCurrent')); t('MESTRE', 'PCombatService/AdjustCombatantHitPoints', encounterId=t.e, combatantId=t.id('Pingo'), hitPoints=0)
    else: print(err(t('MESTRE', 'PCombatService/AdjustCombatantHitPoints', encounterId=t.e, combatantId=t.id('Pingo'), hitPoints=0)) or 'ok')
    for k in range(3): say(f'  {time.time() - t0:.1f} s: Rocha {st("Rocha")} | M {st("MESTRE")}'); time.sleep(0.6 if k == 0 else 5)
w = t.enc('Rocha')['reactionWindows'][0]; r = t('Rocha', 'PCombatService/AnswerReaction', encounterId=t.e, windowId=w['id'], answer='REACTION_CHOICE_USE'); print('Rocha answers by the API:', err(r) or 'ok', {k: v for k, v in t.cb('Rocha').items() if k in ('col', 'row', 'conditions', 'mountedOnId')})
