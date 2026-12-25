from tab import *
t = Tab('~/T3.json', 'a12-34-own-class-b.txt'); C = t.T['ch']; O = 'basic:0'
PKG['F'] = 'play'
t.p['Tina'], t.p['Vela'] = t.p['Vela'], t.p['Pensa']; W = ('MESTRE', 'Tina', 'Brasa')
PRE = 'feature:class-consertador-600ee9--'
def last(kind, n=1):
    r = t('MESTRE', 'PCombatService/ListCombatLog', _q=True, encounterId=t.e); x = [x for d in r.get('rounds', []) for x in d.get('entries', []) if kind in x.get('kind', '')]
    for y in sorted(x, key=lambda y: int(y.get('seq', 0)))[-n:]: say('   log ' + json.dumps({k: v for k, v in y.items() if k not in ('id', 'seq', 'createdAt')}, ensure_ascii=False)[:1100])
t.heal_all(); t.fight([('ogre', 1)], inits=dict(Tina=20, Vela=15, Brasa=10)); t.until('Tina')
say('== healing by the feature raises Brasa'); t.hp('Brasa', hitPoints=0)
r = t('Tina', 'PFeatureService/UseFeature', encounterId=t.e, combatantId=t.id('Tina'), actionKey=PRE + 'remendo-rapido@mesa', targetIds=[t.id('Brasa')]); print('remendo', err(r) or 'ok'); t.show('Brasa', *W); last('FEATURE')
say('== the companion'); g = t('Tina', 'HCharacterService/GetSummonOptions', characterId=C['Tina']); print(err(g), json.dumps(g, ensure_ascii=False)[:700])
r = t('Tina', 'PPlayService/CastSummon', characterId=C['Tina'], spellKey=PRE.replace('feature:', 'spell:feature-') + 'lata-a-companheira@mesa', summon=dict(option=0, creatureKeys=['monster:wolf'], names=['Lata'])); print('summon', err(r) or 'ok')
print([(c['label'], c.get('kind'), c.get('initiative'), c.get('hitPointsCurrent')) for c in t.enc()['combatants']])
say('== control: an ordinary save with the aura of a standing Tina'); t.until('Vela'); r = t('Vela', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Vela'), spellKey='spell:sacred-flame', targets=[dict(combatantId=t.id('Brasa'))], rollInApp=True, confirmedRules=None); print('flame', err(r) or 'ok'); say('   ' + json.dumps([{k: v for k, v in x.items() if k != 'id'} for x in r.get('cast', {}).get('targets', [])], ensure_ascii=False)[:900])
say('== the death save with the same aura'); t.hp('Brasa', hitPoints=0); t.end(); t.until('Brasa'); r = t('Brasa', 'PCombatService/RollDeathSave', encounterId=t.e, combatantId=t.id('Brasa'), d20Face=8); print(err(r) or 'ok'); say('   answer ' + json.dumps({k: v for k, v in r.items() if k != 'encounter'}, ensure_ascii=False)[:700]); t.show('Brasa'); t.show('Tina'); last('DEATH_SAVE')
