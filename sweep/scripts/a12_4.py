exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('T2.json','T1.json').replace('a12-1-fall','a12-4-massive'))
def fresh(n='Pensa', hp=5): t.hp(n, hitPoints=30); t.hp(n, hitPoints=hp)
mx = t.v('Pensa')['hitPointsMax']; print('max', mx)
say('== 8 massive damage: 5 + max-1, then 5 + max'); 
for d in (5 + mx - 1, 5 + mx):
    fresh(); t.put('Ogro', 5, 5) if d == 5 + mx - 1 else 0; t.hit('Ogro', 'Pensa', O, 15, d); t.show('Pensa', *M)
say('== 9 temporary hit points first'); fresh(); t.setv('Pensa', hitPointsTemporary=5); t.hit('Ogro', 'Pensa', O, 15, 5 + mx); t.show('Pensa', 'MESTRE'); 
say('== 7 at 0 from 1.5 m, and massive at 0'); fresh(); t.hit('Ogro', 'Pensa', O, 15, 6); t.hit('Ogro', 'Pensa', O, 15, 6); t.show('Pensa', 'MESTRE')
fresh(); t.hit('Ogro', 'Pensa', O, 15, 6); t.setv('Pensa', hitPointsTemporary=8); t.show('Pensa', 'MESTRE', 'Pensa'); t.hit('Ogro', 'Pensa', O, 15, 8); t.show('Pensa', 'MESTRE'); t.hit('Ogro', 'Pensa', O, 15, mx); t.show('Pensa', 'MESTRE')
say('== healing a not-confirmed dead'); t.cast('Vela', 'healing-word', ['Pensa'], 1)
r = t.ck('MESTRE', 'PCombatService/ConfirmDeath', encounterId=t.e, combatantId=t.id('Pensa')); t.show('Pensa', *M); log_(n=2); log_('Brasa', 2)
print('turn of the dead?', t.until('Pensa'), t.cur()); t.undo()
say('== 20 revivify'); t.setv('Vela', spellSlotsUsed=[dict(level=3, used=0)]); t.until('Vela'); r = t('Vela', 'PCombatService/CastSpell', encounterId=t.e, casterId=t.id('Vela'), spellKey='spell:revivify', slot=dict(level=3), targets=[dict(combatantId=t.id('Pensa'))], rollInApp=True, materialConfirmed=True); print(err(r)); t.show('Pensa', *M); log_(n=1)
