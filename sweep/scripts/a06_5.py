from tab import *
t = Tab('~/T1.json', 'a06-5-guidance-help-hide.txt'); C = t.T['ch']; U = t.T['u']; T = t.T
exec(open('a06_1.py').read().split("say('== 1")[0].split('\n', 2)[2])
def opt(n): say(f'  {n} option: ' + json.dumps((gc(n) or {}).get('yourOption'), ensure_ascii=False))
J = lambda x, n=700: json.dumps(x, ensure_ascii=False)[:n]
t('MESTRE', 'PPlayService/CloseScene')
place(T, t.gm, C['Vela'], 4, 9); place(T, t.gm, C['Folha'], 4, 8)
say('== 8 Guidance'); r = t.ck('Folha', 'PCastingService/CastSpellOutsideCombat', casterCharacterId=C['Folha'], spellKey='spell:guidance', targetIds=[C['Vela']], rollInApp=True); say(J(r))
print('effects', J(t('Vela', 'PLastingEffectService/ListCharacterEffects', _q=True)))
i = ask(['Vela'], 'skill:religion', 10); opt('Vela'); r = roll('Vela', i); say(J(r, 1500))
k = r.get('heldRollOffer') or r.get('inspirationOffer'); print('held?', J(k))
rd('guid', 'Vela', 'MESTRE'); close(i); say('casts after: ' + J(t('Folha', 'PCastingService/ListSpellCasts', _q=True), 900))
i = ask(['Vela'], 'skill:religion', 10); opt('Vela'); close(i)
say('== typed dice with Guidance'); 
r = t.ck('Folha', 'PCastingService/CastSpellOutsideCombat', casterCharacterId=C['Folha'], spellKey='spell:guidance', targetIds=[C['Vela']], rollInApp=True)
i = ask(['Vela'], 'skill:religion', 10); opt('Vela'); r = roll('Vela', i, roll=dict(d20Faces=dict(faces=[10])), extra_die_faces=None, extraDieFaces=[4]); say(J(r, 900)); close(i)
say('== 12 hide outside the fight, kept into a fight')
i = ask(['Rocha', 'Pensa'], 'skill:stealth', 12); roll('Rocha', i, roll=dict(d20Faces=dict(faces=[18]))); roll('Pensa', i, roll=dict(d20Faces=dict(faces=[15]))); close(i)
t.fight([('goblin', 2)], begin=False); 
r = t('MESTRE', 'PContestService/GetSurpriseSuggestion', encounterId=t.e); say('  suggestion: ' + J(r, 900)); r = t('MESTRE', 'PContestService/GetContestState', encounterId=t.e); say('  state: ' + J(r))
r = t.ck('MESTRE', 'PCombatService/BeginCombat', encounterId=t.e); r = t('MESTRE', 'PContestService/GetSurpriseSuggestion', encounterId=t.e); say('  suggestion running: ' + J(r, 600))
g = [c for c in t.enc()['combatants'] if c.get('kind') == 'COMBATANT_KIND_NPC']; r = t.ck('MESTRE', 'PContestService/SetSurprised', encounterId=t.e, combatantId=g[0]['id'], surprised=True)
say('== a group check asked while a fight runs'); i = ask(['Rocha'], 'skill:perception', 12)
if i: roll('Rocha', i); close(i)
t.ck('MESTRE', 'PCombatService/EndEncounter', encounterId=t.e, outcome=None)
