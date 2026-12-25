exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('T2.json','T1.json').replace('a12-1-fall','a12-12-bless-again').replace("Brasa=1, Sombra=1","Brasa=1, Sombra=2"))
P = t.id('Pensa'); t.put('Vela', 3, 6)
say('== 25 again, rolled by the app; and Brasa as a control in the same casting'); t.cast('Vela', 'bless', ['Pensa', 'Brasa', 'Folha'], 1); t.hp('Pensa', hitPoints=0); print(json.dumps([(e.get('namePt') or e.get('sourceNamePt'), e.get('targetLabels') or e.get('targets')) for e in t('MESTRE', 'PLastingEffectService/ListEffects', encounterId=t.e).get('effects', [])], ensure_ascii=False)[:400]); t.until('Pensa')
r = t('Pensa', 'PCombatService/RollDeathSave', encounterId=t.e, combatantId=P, rollInApp=True); log_(n=1); t.end()
t.setv('Brasa', hitPointsCurrent=31); t.until('Brasa'); r = t('Brasa', 'PCombatService/RollAttack', encounterId=t.e, attackerId=t.id('Brasa'), attackKey='equipment:longbow', targetId=t.id('Goblin'), rollInApp=True); print('control attack', err(r) or json.dumps(r.get('roll'), ensure_ascii=False)[:500])
say('== a death save in a joint turn, three failures'); t.hp('Folha', hitPoints=0); t.end(); 
for i in range(3):
    print(t.until('Brasa') or t.cur()); e = t.enc(); print('group', len(e.get('turnGroupIds', []))); 
    if t.cb('Folha').get('deathSaveDue'): save('Folha', 'Folha', d20Face=2)
    else: print('folha not due', t.cur())
    if i < 2: t.end()
t.show('Folha', 'MESTRE', 'Folha')
