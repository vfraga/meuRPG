from tab import *
t = Tab('~/T2.json', 'a12-17-pit.txt'); T = t.T; C = T['ch']; t.e = t.enc().get('id')
r = t.p['MESTRE'].call('MMapService/ListTrapPresets', dict(campaignId=t.c)); 
if err(r): r = t.p['MESTRE'].call('PPlayService/ListTrapPresets', dict(campaignId=t.c))
print(err(r), json.dumps(r, ensure_ascii=False)[:900])
say('== a living conjured beast when the druid falls'); t.setv('Folha', hitPointsCurrent=48, spellSlotsUsed=[dict(level=3, used=0)]); t.end(); t.until('Folha'); r = t('Folha', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Folha'), spellKey='spell:conjure-animals', slot=dict(level=3), summon=dict(option=0, creatureKeys=['monster:brown-bear']), rollInApp=True); print(err(r) or 'ok'); print([(c['label'], c.get('hitPointsCurrent')) for c in t.enc()['combatants'] if c.get('ownerCharacterId')])
t.hp('Folha', hitPoints=0); print('after the fall', [(c['label'], c.get('hitPointsCurrent')) for c in t.enc()['combatants'] if c.get('ownerCharacterId')]); t.show('Folha', 'MESTRE', 'Brasa')
