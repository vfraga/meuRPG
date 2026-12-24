from tab import *
import concurrent.futures as F
t = Tab('~/T1.json', 'a06-4-dice-notes.txt'); C = t.T['ch']; U = t.T['u']; T = t.T
D = 'PPlayService/RollFreeDice'
say('== 22 free dice')
for w, b in (('Brasa', dict(sides=6, count=2, modifier=3)), ('Pensa', dict(sides=100, count=1)), ('Pensa', dict(sides=20, count=1, mode='FREE_ROLL_MODE_ADVANTAGE', modifier=5)), ('MESTRE', dict(sides=20, count=1, secret=True)), ('Pensa', dict(sides=20, count=1, secret=True)),
             ('Pensa', dict(sides=6, count=0)), ('Pensa', dict(sides=7, count=2)), ('Pensa', dict(sides=1000, count=1000)), ('Pensa', dict(sides=6, count=2, mode='FREE_ROLL_MODE_ADVANTAGE')), ('Pensa', dict(sides=6, count=20, modifier=21))):
    r = t(w, D, **b); say(f'  {w} {b}: ' + (err(r) or json.dumps(r, ensure_ascii=False)[:300]))
for w in ('MESTRE', 'Vela'): say(f'  list {w}: ' + str([(x.get('total'), x.get('secret')) for x in t(w, 'PPlayService/ListFreeRolls', _q=True).get('rolls', [])]))
k = key(); 
with F.ThreadPoolExecutor(4) as x: rs = list(x.map(lambda _: t('Vela', D, sides=20, count=1, idempotencyKey=k), range(4)))
say('  double tap: ' + str([err(r) or r.get('roll', {}).get('id') for r in rs]))
say('== 19 notes')
r = t.ck('Pensa', 'NNotesService/CreateNote', text='O anel do Tobias'); 
nid = (r.get('note') or {}).get('id')
for w in ('MESTRE', 'Pensa', 'Brasa'): r = t(w, 'NNotesService/ListNotes'); print(w, err(r) or [n.get('text') for n in r.get('notes', [])])
say('two tabs edit one note'); print([err(t('Pensa', 'NNotesService/UpdateNote', noteId=nid, text=x)) for x in ('O anel do Tobias é de prata', 'O anel do Tobias: aba 2')], [n.get('text') for n in t('Pensa', 'NNotesService/ListNotes').get('notes', [])])
say('== 14/15 pass the Inspiration')
t.ck('MESTRE', 'PFavorService/GrantFavor', characterId=C['Brasa']); r = t.ck('Brasa', 'PFavorService/PassFavor', fromCharacterId=C['Brasa'], toCharacterId=C['Vela'])
gf = lambda w: say(f'  favor {w}: ' + json.dumps(t(w, 'PFavorService/GetFavor', _q=True), ensure_ascii=False)[:400])
for w in ('MESTRE', 'Brasa', 'Vela'): gf(w)
pid = t('MESTRE', 'PFavorService/GetFavor', _q=True).get('passes', [{}])[0].get('id')
with F.ThreadPoolExecutor(2) as x: print(list(x.map(lambda _: err(t('MESTRE', 'PFavorService/AnswerFavorPass', passId=pid, accept=True)), range(2))))
for w in ('MESTRE', 'Brasa', 'Vela'): gf(w)
say('== 7 help outside a fight'); 
r = t.ck('Folha', 'PContestService/Help', encounterId=key(), combatantId=C['Folha'], kind='HELP_KIND_CHECK', allyId=C['Pensa'], taskKey='skill:arcana')
say('== 27 passive perception for the master'); 
r = t('MESTRE', 'MMapService/GetTrapNoticers', mapId=T['map'], pointId=T.get('pt')); print(err(r))
