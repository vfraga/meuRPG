exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('a12-1-fall','a12-9-new-character').replace("t.heal_all(); t.fight","0 and t.fight").replace("; t.put('Ogro', 4, 4)", ""))
from setup import sheet, choices
t.e = t.enc()['id']; P = t.id('Pensa'); t.show('Pensa', *M)
say('== 32 the dead one, a new character in the middle of the evening')
print('end turn of a dead one skipped:', t.until('Goblin'), t.cur()); t.end(); print('next', t.cur())
sh = sheet('wizard','evocation',5,'human','',(8,14,14,15,12,10),['arcana','investigation'],'',False,['dagger'],['fire-bolt','light','mage-hand','ray-of-frost'],['magic-missile','shield','sleep','misty-step','fireball','fly','mage-armor','detect-magic','haste','hold-person'],['magic-missile','shield','sleep','fly']); sh['magicItems'] = [dict(key='item:potion-of-healing-common')]
choices(T, t.p['Pensa'], sh); r = t('Pensa', 'HCharacterService/CreateCharacter', kind='CHARACTER_KIND_PLAYER', name='Nara', sheet=dict(full=sh)); print('create', err(r) or 'ok'); n = (r.get('character') or {}).get('id')
if n:
    say('refused revive while another lives'); r = t('MESTRE', 'HCharacterService/ReviveCharacter', characterId=C['Pensa']); print(err(r))
    from setup import place
    place(T, t.p['MESTRE'], n, 4, 8)
    r = t.ck('MESTRE', 'PCombatService/AddCombatants', encounterId=t.e, participants=[dict(characterId=n)]); 
    r = t('Pensa', 'PCombatService/SubmitInitiative', encounterId=t.e, combatantId=t.id('Nara'), d20Face=11); print('init', err(r) or 'ok')
    t.show('Nara', 'MESTRE', 'Pensa'); print([(c['label'], c.get('initiative'), c.get('state')) for c in t.enc('Brasa')['combatants']]); log_('Brasa', 3)
    print('vitals', [v['name'] for v in t('Pensa', 'PPlayService/GetLiveSession')['vitals']])
    json.dump(n, open('/tmp/nara', 'w')); g = t('Pensa', 'HCharacterService/GetCharacter', characterId=n); s = json.dumps(g, ensure_ascii=False); i = s.find('potion'); print(s[max(0, i - 200):i + 300])
    E = next((x for x in (g.get('character', {}).get('sheet', {}).get('full', {}).get('magicItems') or [])), {}); print('entry', E)
    say('== 30 a potion given to the fallen, and the dead one'); t.hp('Brasa', hitPoints=0); t.put('Nara', 4, 4); t.until('Nara')
    for who, cid in (('Brasa', C['Brasa']), ('Pensa dead', C['Pensa'])):
        r = t('Pensa', 'PChargesService/UseConsumable', characterId=n, entryId=E.get('id') or E.get('entryId'), targetCharacterId=cid, rollInApp=True); print('potion to', who, err(r) or 'ok', json.dumps(r, ensure_ascii=False)[:250])
    t.show('Brasa', 'MESTRE', 'Brasa', 'Pensa')
