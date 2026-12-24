from tab import *
t = Tab('~/T1.json', 'a06-2-mixes.txt'); C = t.T['ch']; U = t.T['u']
exec(open('a06_1.py').read().split("say('== 1")[0].split('\n', 2)[2])
cat = t('MESTRE', 'PLastingEffectService/ListCharacterEffects'); say('character effects: ' + json.dumps(cat, ensure_ascii=False)[:600])
keys = [x.get('key') for x in cat.get('catalog', [])]; print(keys[:80])
def opt(n):
    o = gc(n) or {}; say(f'  {n} option: ' + json.dumps(o.get('yourOption'), ensure_ascii=False))
say('== 10/11 exhaustion 1 on a check and on a save')
r = t.ck('MESTRE', 'PLastingEffectService/SetExhaustion', characterId=C['Folha'], level=1, expectedLevel=0)
i = ask(['Folha'], 'skill:nature', 10); opt('Folha'); roll('Folha', i); rd('exh', 'Folha'); close(i)
i = ask(['Folha'], 'save:wis', 10); opt('Folha'); close(i)
say('exhaustion 1 + Inspiration')
g = t.ck('MESTRE', 'PFavorService/GrantFavor', characterId=C['Folha'])
i = ask(['Folha'], 'skill:nature', 10); opt('Folha'); roll('Folha', i, spendFavor=True); rd('exh+insp', 'Folha'); close(i)
say('== 8 Guidance outside a fight, then a check')
r = t.ck('Folha', 'PCastingService/CastSpellOutsideCombat', casterCharacterId=C['Folha'], spellKey='spell:guidance', targetIds=[C['Vela']], rollInApp=True); print(json.dumps(r, ensure_ascii=False)[:700])
i = ask(['Vela'], 'skill:religion', 10); opt('Vela'); r = roll('Vela', i); print(json.dumps(r, ensure_ascii=False)[:900]); rd('guid', 'Vela', 'MESTRE'); close(i)
print('casts', json.dumps(t('Folha', 'PCastingService/ListSpellCasts', _q=True), ensure_ascii=False)[:600])
i = ask(['Vela'], 'skill:religion', 10); opt('Vela'); close(i)
say('== 29 Wild Shape check')
r = t.ck('Folha', 'HCharacterService/ListWildShapeForms', characterId=C['Folha']); f = [x for x in r.get('forms', []) if 'wolf' in str(x.get('creature', x).get('key'))] ; print(json.dumps((r.get('forms') or [None])[0], ensure_ascii=False)[:300])
r = t.ck('Folha', 'PPlayService/AssumeWildShape', characterId=C['Folha'], beastKey='monster:wolf'); 
for s in ('skill:perception', 'skill:athletics', 'skill:stealth', 'skill:nature', 'save:str', 'save:wis'):
    i = ask(['Folha'], s, 10); opt('Folha'); close(i)
r = t.ck('Folha', 'PPlayService/LeaveWildShape', characterId=C['Folha'])
t.ck('MESTRE', 'PLastingEffectService/SetExhaustion', characterId=C['Folha'], level=0, expectedLevel=1)
say('== 28 save for the party with one at 0'); 
t.setv('Vela', hitPointsCurrent=0)
i = ask(['Vela', 'Brasa'], 'save:dex', 12); opt('Vela'); r = roll('Vela', i); rd('zero', 'MESTRE', 'Vela'); close(i)
i = ask(['Vela', 'Brasa'], 'skill:perception', 12); opt('Vela'); r = roll('Vela', i); rd('zero skill', 'Vela'); close(i)
t.heal_all()
