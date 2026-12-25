exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('T2.json','T1.json').replace('a12-1-fall','a12-14-outside'))
vv = lambda n='Pensa': say(f'   vitals {n} ' + str({k: v for k, v in t.v(n).items() if k in ('hitPointsCurrent', 'hitPointsMax', 'deathSuccesses', 'deathFailures')}))
say('== C: the fight ends with the wizard dead; Revivify outside a fight'); t.hp('Pensa', hitPoints=5); t.put('Ogro', 5, 6); t.hit('Ogro', 'Pensa', O, 15, 60); t.ck('MESTRE', 'PCombatService/ConfirmDeath', encounterId=t.e, combatantId=t.id('Pensa')); t.ck('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e)
r = t('Vela', 'PRevivifyService/PreviewRevivify', casterCharacterId=C['Vela']); print(err(r), json.dumps(r, ensure_ascii=False)[:300])
r = t.ck('Vela', 'PRevivifyService/RequestRevivify', casterCharacterId=C['Vela'], targetCharacterId=C['Pensa'], slot=dict(level=3), materialConfirmed=True); i = (r.get('request') or {}).get('id')
r2 = t.ck('Vela', 'PRevivifyService/RequestRevivify', casterCharacterId=C['Vela'], targetCharacterId=C['Pensa'], slot=dict(level=3), materialConfirmed=True)
if i:
    print('player confirms own', err(t('Vela', 'PRevivifyService/ConfirmRevivifyTime', pendingId=i, withinMinute=True)))
    import concurrent.futures as F
    with F.ThreadPoolExecutor(2) as x: print('master twice at once', [err(z) or 'ok' for z in x.map(lambda _: t.gm.call('PRevivifyService/ConfirmRevivifyTime', dict(campaignId=t.c, pendingId=i, withinMinute=True, idempotencyKey=key())), range(2))])
    vv(); print('slots', t.v('Vela').get('spellSlots'))
say('== 14/33 put at 0 by hand outside; a check at 0; the long rest'); t.setv('Pensa', hitPointsCurrent=0); vv(); r = t.ck('Vela', 'PCastingService/CastSpellOutsideCombat', casterCharacterId=C['Vela'], spellKey='spell:spare-the-dying', targetIds=[C['Pensa']], rollInApp=True); vv(); r = t.ck('MESTRE', 'PResourceService/TakeRest', kind='REST_KIND_LONG'); vv(); 
