from at import *
t = open_tab('a11-26-chain1.txt'); C = t.T['ch']; t.heal_all(); t('MESTRE', 'HCharacterService/TakeLongRest', characterId=C['Folha'])
t.fight([('ogre', 1)], chars=['Folha', 'Rocha'], inits=dict(Folha=20, Rocha=2)); t.until('Folha'); t.put('Folha', 5, 6); t.put('Ogro', 8, 6)
r = t('Folha', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Folha'), spellKey='spell:conjure-animals', slot=dict(level=3), rollInApp=True, summon=dict(option=2, creatureKeys=['monster:black-bear'] * 4)); print('four black bears', err(r) or 'ok'); print(order(t))
t.end(); b = [x[0] for x in order(t) if x[1] == 'CREATURE']; t.until(b[0]); t.put(b[0], 8, 5); print('joint', t.cur())
def atk(who, a, k):
    for f in ({'d20Face': 12}, {'d20Faces': [15, 12]}):
        r = t(who, 'PCombatService/RollAttack', _q=True, encounterId=t.e, attackerId=t.id(a), targetId=t.id('Ogro'), attackKey=k, **f)
        if 'takes' not in str(r): break
    p = (r or {}).get('pendingDamage'); d = p and err(t(who, 'PCombatService/RollDamage', encounterId=t.e, pendingDamageId=p['id'], rollInApp=True)); print(a, k, err(r) or 'hit', (r or {}).get('message', '') if err(r) else '', d or '', '| ogre', t.cb('Ogro').get('hitPointsCurrent'))
for k in ('bite', 'bite', 'claws'): atk('Folha', b[0], 'monster:black-bear#' + k)
t.until('Folha'); r = t('Folha', 'PPlayService/AssumeWildShape', characterId=C['Folha'], beastKey='monster:wolf'); print('wolf, holding the pack', err(r) or 'ok', len([x for x in order(t) if x[1] == 'CREATURE']), 'bears')
t.until('Ogro'); t.put('Ogro', 6, 6); t.hit('Ogro', 'Folha', 'basic:0', 18, 25); f = t.cb('Folha'); print({k: f.get(k) for k in ('hitPointsCurrent', 'hitPointsMax', 'wildShapeBeastKey')}); print('conc', err(t.conc(1)) if hasattr(t, 'conc') else ''); print('after the failed save', order(t)); print('Folha', t.pets('Folha') if hasattr(t, 'pets') else pets(t, 'Folha', 'Folha'))
