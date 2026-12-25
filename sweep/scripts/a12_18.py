from tab import *
t = Tab('~/T2.json', 'a12-20-pit.txt'); T = t.T; C = T['ch']
r = t.p['MESTRE'].call('RContentService/ListTrapPresets', dict(campaignId=t.c)); r = r if not err(r) else t.p['MESTRE'].call('RContentService/ListTrapPresets', {})
print(err(r)); P = r.get('presets') or r.get('traps') or []; print([(x.get('key'), x.get('namePt')) for x in P][:14]); pit = next((x for x in P if 'pit' in x.get('key', '')), P[0] if P else None); print(json.dumps(pit, ensure_ascii=False)[:900])
import copy
say('== 31 the pit in a fight: Vela at 4 hit points walks in'); sp = {k: v for k, v in pit.items() if k in ('noticeDc', 'findDc', 'areaSize', 'trigger', 'effect')}; sp['presetKey'] = pit['key']
for d in sp['effect'].get('damage', []): d['dice'] = '2d6'
r = t('MESTRE', 'MMapService/CreateMapPoint', mapId=T['map'], kind='MAP_POINT_KIND_TRAP', name='Fosso', xBp=(2*4+1)*10000//48, yBp=(2*13+1)*10000//32, trap=sp); print('trap', err(r) or 'ok', (r.get('point') or {}).get('id')); pid = (r.get('point') or {}).get('id')
t.fight([('goblin', 1)], chars=['Vela', 'Folha', 'Brasa', 'Sombra', 'Rocha'], inits=dict(Vela=20, Folha=18, Brasa=4, Sombra=5, Rocha=6)); t.hp('Folha', hitPoints=48); t.until('Vela'); t.hp('Vela', hitPoints=2)
c = t.cb('Vela'); print('Vela at', c['col'], c['row']); t.put('Vela', 4, 11)
r = t('Vela', 'PCombatService/MoveCombatant', encounterId=t.e, combatantId=t.id('Vela'), col=4, row=13); print('walk', err(r) or 'ok'); t.show('Vela', 'MESTRE', 'Vela', 'Brasa')
r = t('MESTRE', 'PPlayService/ListTrapDamages'); print(err(r), json.dumps(r, ensure_ascii=False)[:500])
for d in r.get('damages', r.get('trapDamages', [])):
    if d.get('status', '').endswith(('APPLIED', 'DISCARDED')): continue
    q = t('MESTRE', 'PPlayService/ApplyTrapDamage', trapDamageId=d['id']); print('apply', err(q) or 'ok')
t.show('Vela', 'MESTRE', 'Vela', 'Brasa'); e = t.enc(); print('due', t.cb('Vela').get('deathSaveDue'), 'turn', t.cur()); print('end', err(t.end('Vela')) or 'ok', t.cur())
