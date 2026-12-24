from tab import *
import concurrent.futures as F
t = Tab('~/T1.json', 'a06-11-races.txt'); C = t.T['ch']; U = t.T['u']; T = t.T
exec(open('a06_1.py').read().split("say('== 1")[0].split('\n', 2)[2])
J = lambda x, n=700: json.dumps(x, ensure_ascii=False)[:n]
g = gc() or {}
if g.get('open'): close(g['id'])
say('== a) Lucky: the halfling types a 1; the master closes while the question waits')
i = ask(['Rocha', 'Brasa'], 'skill:perception', 12); r = roll('Rocha', i, roll=dict(d20Faces=dict(faces=[1]))); say(J(r, 1400)); rd('held', 'MESTRE'); 
close(i); rd('closed', 'MESTRE', 'Rocha'); say('held list: ' + J(t('MESTRE', 'PResourceService/ListHeldRolls', _q=True))); say('rocha held: ' + J(t('Rocha', 'PResourceService/ListHeldRolls', _q=True)))
h = r.get('heldRollOffer') or {}; 
i = ask(['Rocha'], 'skill:stealth', 12); say('  next check asked while the old question waits:'); roll('Rocha', i, roll=dict(d20Faces=dict(faces=[1])));
r = t.ck('Rocha', 'PResourceService/AnswerOutsideLucky', use=True, reroll=True, characterId=C['Rocha'], offerId=h.get('id')); say(J(r)); close(i)
say('== b) master and player answer at once')
for _ in range(3):
    i = ask(['Pensa'], 'skill:arcana', 12)
    with F.ThreadPoolExecutor(2) as x:
        a = x.submit(lambda: t('Pensa', 'PContestService/RollGroupCheck', groupCheckId=i, roll=dict(rollInApp=True))); m = x.submit(lambda: t('MESTRE', 'PContestService/RollForPlayer', groupCheckId=i, characterId=C['Pensa'], roll=dict(rollInApp=True)))
        say(f'  player {err(a.result()) or "ok"} | master {err(m.result()) or "ok"}')
    close(i)
say('== d) physical dice for all'); r = t.ck('MESTRE', 'CCampaignService/SetCampaignDiceMode', diceMode='DICE_MODE_PHYSICAL'); i = ask(['Pensa'], 'skill:arcana', 12); roll('Pensa', i); roll('Pensa', i, roll=dict(d20Faces=dict(faces=[20]))); close(i); t.ck('MESTRE', 'CCampaignService/SetCampaignDiceMode', diceMode='DICE_MODE_PLAYERS_CHOOSE')
say('== f) scene to three, check to "everybody", then one leaves the scene')
t.ck('MESTRE', 'PPlayService/OpenScene', pointId=T['pt'], audience=dict(userIds=[U['Pensa'], U['Folha'], U['Sombra']]))
r = t.ck('MESTRE', 'PContestService/RequestGroupCheck', skillKey='skill:insight', dc=12); i = r['groupCheck']['id']; print([m['name'] for m in r['groupCheck']['members']])
roll('Pensa', i); t.ck('MESTRE', 'PPlayService/SetSceneAudience', audience=dict(userIds=[U['Pensa'], U['Folha']])); roll('Sombra', i); roll('Folha', i); close(i); rd('left', 'MESTRE')
r = ask(['Brasa', 'Pensa'], 'skill:insight', 12)
say('== 17 fight with half the party while the scene is open')
t.fight([('giant-rat', 2)], chars=['Brasa', 'Vela', 'Rocha']); print('scene for Pensa:', bool(t('Pensa', 'PPlayService/GetOpenScene', _q=True).get('scene')), ' encounter for Pensa:', bool(t.enc('Pensa').get('id')))
say('check asked to the scene half while the others fight'); i = ask(['Pensa', 'Folha'], 'skill:insight', 12); 
if i: roll('Pensa', i); roll('Folha', i); close(i)
A = {a['name']: a['id'] for a in t('MESTRE', 'PPlayService/GetOpenScene', _q=True)['scene']['actions']}; t.ck('Pensa', 'PPlayService/RollSceneCheck', actionId=A['Convencer o dono'], rollInApp=True)
say('spell of the half outside the fight'); t.ck('Pensa', 'PCastingService/CastSpellOutsideCombat', casterCharacterId=C['Pensa'], spellKey='spell:light', rollInApp=True)
print(t.e)
