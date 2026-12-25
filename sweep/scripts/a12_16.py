exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('a12-1-fall','a12-16-pit-wolf').replace("dict(Pensa=20, Vela=18, Folha=1, Brasa=1, Sombra=1, Rocha=3)","dict(Vela=18, Folha=20, Brasa=4, Sombra=5, Rocha=6)").replace("t.fight([('ogre', 1), ('goblin', 1)]","t.fight([('ogre', 1), ('goblin', 1)], chars=['Vela','Folha','Brasa','Sombra','Rocha']"))
g = t('MESTRE', 'PLastingEffectService/SetExhaustion', combatantId=t.id('Brasa'), encounterId=t.e, level=0, expectedLevel=t.cb('Brasa').get('exhaustionLevel', 0)); print(err(g)); t.setv('Brasa', hitPointsCurrent=31)
say('== 34 conjured wolves; one drops to 0'); t.until('Folha'); r = t('Folha', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Folha'), spellKey='spell:conjure-animals', slot=dict(level=3), summon=dict(option=0, creatureKeys=['monster:brown-bear']), rollInApp=True); print(err(r) or 'ok', r.get('summonedCombatantIds'))
if err(r):
    for o in range(1, 4):
        r = t('Folha', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Folha'), spellKey='spell:conjure-animals', slot=dict(level=3), summon=dict(option=o, creatureKeys=['monster:dire-wolf'] * (2 if o == 1 else 1)), rollInApp=True); print(o, err(r) or 'ok'); 
        if not err(r): break
L = [c for c in t.enc()['combatants'] if c.get('ownerCharacterId')]; print([(c['label'], c.get('hitPointsCurrent')) for c in L])
if L:
    w = L[0]['label']; r = t.hp(w, damage=40); print(err(r)); t.show(w, 'MESTRE', 'Folha', 'Brasa'); print([c['label'] for c in t.enc()['combatants']]); log_(n=2); t.until('Goblin'); t.end(); print('turns', [ (t.end(), t.cur())[1] for _ in range(6)])
    say('== concentration of the druid falls with her'); t.hp('Folha', hitPoints=0); print([c['label'] for c in t.enc()['combatants'] if c.get('ownerCharacterId')]); log_(n=2)
