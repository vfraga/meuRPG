from tab import *
t = Tab('~/T1.json', 'a06-3-scene.txt'); C = t.T['ch']; U = t.T['u']; T = t.T
if 'pt' not in T:
    r = t.ck('MESTRE', 'MMapService/CreateMapPoint', mapId=T['map'], kind='MAP_POINT_KIND_SCENE', name='A estalagem', description='Uma sala com um balcão.', xBp=5000, yBp=5000, showDc=False); T['pt'] = r['point']['id']
    for k, n, dc, mx, h in (('skill:investigation','Vasculhar o balcão',12,1,False),('skill:persuasion','Convencer o dono',14,2,False),('ability:str','Forçar a porta',15,0,False),('skill:arcana','Ler a runa',13,1,True)):
        r = t.ck('MESTRE', 'MMapService/AddSceneAction', mapId=T['map'], pointId=T['pt'], key=k, name=n, dc=dc, maxAttempts=mx, hidden=h)
    r = t.ck('MESTRE', 'HCharacterService/CreateNpcFromCreature', creatureKey='monster:commoner', name='Tobias', kind='CHARACTER_KIND_STORY'); T['npc'] = r['character']['id']
    r = t.ck('MESTRE', 'HCharacterService/CreateNpcFromCreature', creatureKey='monster:spy', name='Zorvak4321', kind='CHARACTER_KIND_STORY'); T['spy'] = r['character']['id']
    json.dump(T, open(os.path.expanduser('~/T1.json'), 'w'))
def sc(who): return t(who, 'PPlayService/GetOpenScene', _q=True).get('scene')
def short(who):
    s = sc(who); say(f'  scene {who}: ' + (json.dumps(dict(name=s.get('name'), actions=[(a.get('name'), a.get('dc'), a.get('attemptsLeft'), a.get('modifier')) for a in s.get('actions', [])], rolls=[(r.get('characterName'), r.get('total'), r.get('passed')) for r in s.get('rolls', [])], stage=[(n.get('name'), n.get('speaking'), n.get('hidden')) for n in s.get('stage', [])]), ensure_ascii=False) if s else 'none'))
say('== scene open to four; 17 split party'); in_ = [U[n] for n in ('Pensa','Folha','Sombra')]
t.ck('MESTRE', 'PPlayService/OpenScene', pointId=T['pt'], audience=dict(userIds=in_))
for w in ('MESTRE','Pensa','Brasa'): short(w)
A = {a['name']: a['id'] for a in sc('MESTRE')['actions']}
say('== 2 player rolls a scene action; twice; typed; hidden one; outsider')
t.ck('Pensa', 'PPlayService/RollSceneCheck', actionId=A['Vasculhar o balcão'], rollInApp=True); t.ck('Pensa', 'PPlayService/RollSceneCheck', actionId=A['Vasculhar o balcão'], rollInApp=True)
t.ck('Folha', 'PPlayService/RollSceneCheck', actionId=A['Ler a runa'], rollInApp=True); t.ck('Brasa', 'PPlayService/RollSceneCheck', actionId=A['Vasculhar o balcão'], rollInApp=True)
t.ck('Folha', 'PPlayService/RollSceneCheck', actionId=A['Vasculhar o balcão'], d20Face=17)
say('== 16 stage and conversation')
t.ck('MESTRE', 'PPlayService/PutOnStage', characterId=T['npc']); t.ck('MESTRE', 'PPlayService/PutOnStage', characterId=T['spy'], hidden=True); t.ck('MESTRE', 'PPlayService/SetSpeaker', characterId=T['npc'])
for w in ('MESTRE','Pensa','Brasa'): short(w)
M = 'PPlayService/SendSessionMessage'; K = 'SESSION_MESSAGE_SPEAKER_KIND_'
t.ck('MESTRE', M, speakerKind=K+'NARRATOR', text='A chuva bate na janela.'); t.ck('MESTRE', M, speakerKind=K+'NPC', speakerId=T['npc'], text='Boa noite, forasteiros!')
t.ck('Pensa', M, speakerKind=K+'CHARACTER', speakerId=C['Pensa'], text='Queremos um quarto.'); t.ck('Pensa', M, speakerKind=K+'OUT_OF_CHARACTER', text='já volto'); t.ck('Pensa', M, speakerKind=K+'CHARACTER', speakerId=C['Brasa'], text='sou o Brasa')
t.ck('MESTRE', M, speakerKind=K+'NARRATOR', text='Você nota o anel dele.', readerUserIds=[U['Pensa']]); t.ck('Folha', M, speakerKind=K+'CHARACTER', speakerId=C['Folha'], text='Roubo a taça.', onlyMaster=True)
for w in ('MESTRE','Pensa','Folha','Brasa'): say(f'  lines {w}: ' + json.dumps([(m['speakerName'] if 'speakerName' in m else '?', m['text']) for m in t(w, 'PPlayService/ListSessionMessages', _q=True).get('messages', [])], ensure_ascii=False))
say('== same send twice, same key'); k = key()
for _ in range(2): t.ck('Pensa', M, speakerKind=K+'OUT_OF_CHARACTER', text='uma vez só', idempotencyKey=k)
say('== 5/6 NPC check in a scene (contest by hand)')
r = t.ck('MESTRE', 'PPlayService/RollNpcCheck', npcCharacterId=T['npc'], checkKey='skill:perception', rollInApp=True); print(json.dumps(r, ensure_ascii=False)[:500])
say('== 20 images'); 
WT = dict(kind='IMAGE_AUDIENCE_KIND_WHOLE_TABLE')
t.ck('MESTRE', 'PPlayService/SetShownImage', imageId=T['img2'], audience=dict(kind='IMAGE_AUDIENCE_KIND_SCENE_PLAYERS'))
img = lambda w: (t(w, 'PPlayService/GetLiveSession', _q=True).get('shownImage') or {}).get('name')
print({w: img(w) for w in ('MESTRE','Pensa','Brasa')})
t.ck('MESTRE', 'PPlayService/SetShownImage', imageId=T['img3'], keep=True, audience=WT); print({w: img(w) for w in ('MESTRE','Pensa','Brasa')})
t.ck('MESTRE', 'PPlayService/SetShownImage'); print({w: img(w) for w in ('MESTRE','Pensa','Brasa')}, 'left', [i.get('name') for i in t('Brasa','PPlayService/ListLeftImages',_q=True).get('images',[])])
say('== 21 table screen'); 
for w in ('MESTRE','Pensa'): print(w, json.dumps(t(w, 'PTableScreenService/GetTableScreen'), ensure_ascii=False)[:700])
say('== scene opened to all'); t.ck('MESTRE', 'PPlayService/SetSceneAudience', audience=dict(everyone=True)); short('Brasa')
s = json.dumps(t('MESTRE', 'PTableScreenService/GetTableScreen', _q=True), ensure_ascii=False); print('stage has Tobias', 'Tobias' in s, 'hidden spy', 'Zorvak4321' in s, 'hidden action', 'runa' in s)
