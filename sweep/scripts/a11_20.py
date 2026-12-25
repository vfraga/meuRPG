from at import *
t = open_tab('a11-21-imp.txt'); C = t.T['ch']; O = 'basic:0'
say('== 14 the poison of the sting'); t.until('Sombra'); r = t('Sombra', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Diabrete'), targetId=t.id('Ogro'), attackKey='monster:imp#sting-bite-in-beast-form', asReaction=True, d20Face=15); print('sting', err(r) or 'hit'); p = r.get('pendingDamage'); 
if p: print('dmg', err(t('Sombra', 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True)) or 'ok')
h = t.enc().get('hitRiders', []); say(json.dumps(h, ensure_ascii=False)[:900])
if h:
    for m in ('PCombatService/UseHitRider', 'PCombatService/ApplyHitRider', 'PCombatService/ResolveHitRider'):
        r = t('MESTRE', m, encounterId=t.e, riderId=h[0]['id'], hitRiderId=h[0]['id']); 
        if '404' not in str(r): print(m, err(r) or 'ok'); break
    print('ogre', t.cb('Ogro').get('hitPointsCurrent')); last(t, 2)
say('== the imp on its own turn'); t.until('Diabrete'); o = t('Sombra', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Diabrete')); print({k: [(x.get('key') or x.get('attack', {}).get('key'), x.get('enabled')) for x in v] for k, v in o['options'].items() if isinstance(v, list)})
print('own turn attack', err(t('Sombra', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Diabrete'), targetId=t.id('Ogro'), attackKey='monster:imp#sting-bite-in-beast-form', d20Face=15)))
for k in ('monster:imp#invisibility', 'monster:imp#shapechanger'): print(k, err(t('Sombra', 'PCombatService/UseCreatureAction', encounterId=t.e, combatantId=t.id('Diabrete'), actionKey=k)) or 'ok', '| M', err(t('MESTRE', 'PCombatService/UseCreatureAction', encounterId=t.e, combatantId=t.id('Diabrete'), actionKey=k)) or 'ok')
print(json.dumps({k: v for k, v in t.cb('Diabrete').items() if k in ('conditions', 'state')}))
