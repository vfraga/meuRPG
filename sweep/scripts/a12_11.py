exec(open('a12_1.py').read().split("say('== 11/1")[0].replace('T2.json','T1.json').replace('a12-1-fall','a12-11-bless-secret'))
t('MESTRE', 'PLastingEffectService/SetExhaustion', combatantId=t.id('Brasa'), encounterId=t.e, level=0, expectedLevel=t.cb('Brasa').get('exhaustionLevel', 0)); t.show('Brasa', 'MESTRE')
say('== 25 bless, then a death save of 8'); t.put('Vela', 3, 6); t.cast('Vela', 'bless', ['Pensa', 'Brasa', 'Folha'], 1); t.hp('Pensa', hitPoints=0); t.until('Pensa'); 
r = save('Pensa', 'Pensa', d20Face=8); log_(n=1); t.show('Pensa', 'MESTRE')
say('== 28 secret counts by the table rule'); r = t('MESTRE', 'CCampaignService/GetTableRules'); R = r.get('rules') or r.get('tableRules'); print(json.dumps(r, ensure_ascii=False)[:500])
if R:
    old = dict(R); R['deathSaves'] = 'DEATH_SAVE_VISIBILITY_OWNER_AND_MASTER'; q = t('MESTRE', 'CCampaignService/SetTableRules', rules=R); print('set', err(q) or 'ok'); t.end(); t.until('Pensa'); save('Pensa', 'Pensa', d20Face=1); t.show('Pensa', *M); log_('Brasa', 2); print(json.dumps(t.cb('Pensa', 'Brasa'), ensure_ascii=False)[:500])
    q = t('MESTRE', 'CCampaignService/SetTableRules', rules=old); print('back', err(q) or 'ok')
