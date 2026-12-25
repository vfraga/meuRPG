from tab import *
t = Tab('~/T3.json', 'a12-33-own-class-falls.txt'); C = t.T['ch']; O = 'basic:0'
t.p['Tina'], t.p['Vela'] = t.p['Vela'], t.p['Pensa']; W = ('MESTRE', 'Tina', 'Brasa')
PRE = 'feature:class-consertador-600ee9--'
t.heal_all(); t.fight([('ogre', 1)], inits=dict(Tina=20, Vela=15, Brasa=10))
say('== the companion comes, summoned in the fight'); t.until('Tina')
r = t('Tina', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Tina'), spellKey='spell:feature-class-consertador-600ee9--lata-a-companheira@mesa', summon=dict(option=0, creatureKeys=['monster:wolf'], names=['Lata']), rollInApp=True); print('summon', err(r) or 'ok')
print([(c['label'], c.get('kind'), c.get('initiative'), c.get('hitPointsCurrent')) for c in t.enc()['combatants']])
say('== the bonus healing raises Brasa, fallen'); t.hp('Brasa', hitPoints=0); t.show('Brasa', 'MESTRE', 'Tina')
r = t('Tina', 'PCombatService/UseFeature', encounterId=t.e, combatantId=t.id('Tina'), actionKey=PRE + 'remendo-rapido@mesa', targetIds=[t.id('Brasa')]); print('remendo', err(r) or 'ok', json.dumps(r, ensure_ascii=False)[:300]); t.show('Brasa', *W)
say('== the hook: a blow that drops Tina leaves her standing, once'); t.hp('Tina', hitPoints=6); t.put('Ogro', 4, 7); t.hit('Ogro', 'Tina', O, 15, 12); t.show('Tina', *W)
t.end(); t.until('Ogro'); t.hit('Ogro', 'Tina', O, 15, 12); t.show('Tina', *W)
say('== the aura: +2 to saves of allies; Vela fallen beside a standing Tina, then beside a fallen one')
t.hp('Tina', hitPoints=20); t.hp('Vela', hitPoints=0); t.end(); t.until('Vela'); r = t('Vela', 'PCombatService/RollDeathSave', encounterId=t.e, combatantId=t.id('Vela'), d20Face=8); print('Vela types 8:', err(r) or json.dumps(r, ensure_ascii=False)[:500]); t.show('Vela', *W)
t.p['x'] = 0
r = t('MESTRE', 'PCombatService/ListCombatLog', _q=True, encounterId=t.e); [say('  log ' + json.dumps({k: v for k, v in x.items() if k in ('kind', 'actorLabel', 'targetLabel', 'sourceNamePt', 'outcome', 'amount', 'textPt', 'extraDice', 'bonus', 'd20', 'total', 'roll')}, ensure_ascii=False)[:330]) for d in r.get('rounds', []) for x in d.get('entries', [])][:0]
say('== control: an ordinary save of an ally by Tina: Brasa against the trap or the spell'); r = t('MESTRE', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Brasa')); print('effects on Brasa', json.dumps(t.cb('Brasa').get('effects', []), ensure_ascii=False)[:500])
