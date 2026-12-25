const u = require('./ui'); const { table, open, shot, text, cast, dlg, dbtn, tap, tab, api, square, logs, run, nt } = u;
// a fight without a map: the wizard's fireball and web on a phone
run(async () => { console.log(api('v', `r=t.M.raw(C,'GetEncounter',dict(campaignId=t.camp))[1].get('encounter')
if r and not r.get('endedAt') and r.get('id'): t.enc=r['id']; t.end()
r=t.M(C,'StartEncounter',campaignId=t.camp,idempotencyKey=idk(),name='Luta sem mapa',mode='ENCOUNTER_MODE_THEATRE',monstersHidden=False,monsters=[dict(creatureKey='monster:orc',count=2)],monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE'); t.enc=r['encounter']['id']; t.lab={}
for x in r['encounter']['combatants']:
    t.lab[x['label']]=x['id']
    for k,v in t.ch.items():
        if x.get('characterId')==v: t.lab[k]=x['id']; t.lab.pop(x['label'],0)
for i,k in enumerate(['W','D','K','B']+[l for l in t.lab if l not in 'WDKB']): t.M(C,'SubmitInitiative',campaignId=t.camp,encounterId=t.enc,combatantId=t.id(k),idempotencyKey=idk(),d20Face=20-3*i)
t.M(C,'BeginCombat',campaignId=t.camp,encounterId=t.enc,idempotencyKey=idk()); t.nt('W'); print(t.cur(), t.vit('W')['spellSlots'])`));
 const tb = table('v'); const [w, m] = await Promise.all([open(tb, 'W', 1), open(tb, 'M', 0)]);
 await cast(w, 'Bola de Fogo'); console.log('FB', (await dlg(w)).slice(0, 1300)); await tap(w, /Orc 1/).catch(e => console.log(String(e).slice(0, 80))); await tap(w, /Orc 2/).catch(e => console.log(String(e).slice(0, 80))); await tap(w, /onjurar Bola/, 1).catch(e => console.log(String(e).slice(0, 80))); await w.waitForTimeout(900); console.log('AFTER', (await dlg(w)).slice(0, 500)); await tap(w, /Rolar 8d6/).catch(e => console.log(String(e).slice(0, 80))); await w.waitForTimeout(900); console.log('ROLLED', (await dlg(w)).slice(0, 500)); await shot(w, 'ui-W-theatre-fireball'); await u.shut(w);
 console.log(api('v', "t.dmg(); t.nt('W'); print(t.cur())")); await w.waitForTimeout(1200); await cast(w, 'Teia'); console.log('WEB', (await dlg(w)).slice(0, 900)); await tap(w, /Orc/).catch(e => console.log(String(e).slice(0, 80))); await tap(w, /onjurar Teia/, 1).catch(e => console.log(String(e).slice(0, 80))); await w.waitForTimeout(900); console.log('WEBBED', (await dlg(w)).slice(0, 600)); await shot(w, 'ui-W-theatre-web'); });
