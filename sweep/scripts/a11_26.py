from at import *
t = open_tab('a11-24-form-back.txt'); C = t.T['ch']; print('cur', t.cur()); gs = ['Goblin 1', 'Goblin 2']; pos = lambda: {n: (t.cb(n).get('col'), t.cb(n).get('row'), t.cb(n)['size'][14:]) for n in ('Lia', 'Rocha', *gs)}
print(pos()); r = t('Lia', 'PPlayService/AssumeWildShape', characterId=C['Lia'], beastKey='monster:riding-horse'); print('horse between three', err(r) or 'ok', pos()); shape(t, 'Lia'); last(t, 1)
say('== 5 and back by the bonus action'); eco = lambda: {k: v for k, v in t.cb('Lia').items() if 'sed' in k or 'conomy' in k}; print('eco', eco())
r = t('Lia', 'PPlayService/LeaveWildShape', characterId=C['Lia']); print('leave', err(r) or 'ok', pos(), eco()); shape(t, 'Lia', 'MESTRE')
r = t('Lia', 'PPlayService/AssumeWildShape', characterId=C['Lia'], beastKey='monster:wolf'); print('again, same turn', err(r) or 'ok')
