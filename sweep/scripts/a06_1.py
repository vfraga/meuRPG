from tab import *
t = Tab('~/T1.json', 'a06-1-checks.txt'); C = t.T['ch']; U = t.T['u']
def gc(who='MESTRE'): return t(who, 'PContestService/GetGroupCheck', _q=True).get('groupCheck')
def ask(names, skill, dc, group=None, show=False):
    r = t.ck('MESTRE', 'PContestService/RequestGroupCheck', skillKey=skill, dc=dc, showDc=show, characterIds=[C[n] for n in names], group=group); return (r.get('groupCheck') or {}).get('id')
def roll(who, i, **r): return t.ck(who, 'PContestService/RollGroupCheck', groupCheckId=i, roll=r.get('roll') or dict(rollInApp=True), **{k: v for k, v in r.items() if k != 'roll'})
def rd(tag, *who):
    for w in who: say(f'  [{tag}] {w}: ' + json.dumps(gc(w), ensure_ascii=False)[:900])
def close(i): return t.ck('MESTRE', 'PContestService/CloseGroupCheck', groupCheckId=i)
say('== 1 one player Perception, secret DC')
i = ask(['Brasa'], 'skill:perception', 15); rd('open', 'Brasa', 'Pensa'); roll('Pensa', i); roll('Brasa', i); roll('Brasa', i); rd('rolled', 'MESTRE', 'Brasa', 'Pensa'); close(i)
say('== 3/4 group Stealth, one absent')
i = ask(['Brasa','Pensa','Vela','Rocha'], 'skill:stealth', 12); rd('open', 'Brasa', 'Sombra')
for n in ['Brasa','Pensa']: roll(n, i)
r = t.ck('MESTRE', 'PContestService/RollForPlayer', groupCheckId=i, characterId=C['Rocha'], roll=dict(rollInApp=True)); roll('Rocha', i)
close(i); rd('closed', 'MESTRE', 'Vela'); roll('Vela', i)
say('== 9 typed dice')
i = ask(['Brasa','Pensa'], 'skill:perception', 15, group=False, show=True)
for f in ([0], [21], [], [14, 3], [14]): print(f, end=' '); roll('Brasa', i, roll=dict(d20Faces=dict(faces=f)))
rd('typed', 'MESTRE', 'Brasa'); 
say('== 14 inspiration')
g = lambda n: t.ck('MESTRE', 'PFavorService/GrantFavor', characterId=C[n])
g('Pensa'); g('Pensa')
for w in ('MESTRE', 'Pensa', 'Brasa'): say(f'  favor {w}: ' + json.dumps(t(w, 'PFavorService/GetFavor', _q=True), ensure_ascii=False)[:500])
roll('Pensa', i, spendFavor=True); rd('favor spent', 'MESTRE', 'Pensa'); close(i)
say('== 23 wrong skill, taken back after the roll'); i = ask(['Vela'], 'skill:arcana', 10); close(i)
say('== closing then asking again; and a second request while one is open')
i = ask(['Vela'], 'skill:religion', 10); ask(['Brasa'], 'skill:athletics', 10); close(i)
say('== 26 Strength (Intimidation); 25 tools')
for s in ('ability:str', 'save:dex', 'tool:thieves-tools', 'proficiency:thieves-tools', 'equipment:thieves-tools'):
    print(s, end=' '); i = ask(['Rocha'], s, 10)
    if i: rd(s, 'Rocha'); close(i)
