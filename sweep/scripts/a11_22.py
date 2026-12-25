from at import *
t = open_tab('a11-22-standard.txt'); print('cur', t.cur()); o = t('Sombra', 'PCombatService/GetTurnOptions', _q=True, encounterId=t.e, combatantId=t.id('Diabrete')); say('imp standard: ' + json.dumps(o['options']['standardActions'], ensure_ascii=False)[:900])
sa = o['options']['standardActions'][2]; r = t('Sombra', 'PCombatService/TakeAction', encounterId=t.e, combatantId=t.id('Diabrete'), actionKey=(sa.get('action') or {}).get('key') or sa.get('actionKey')); print('imp takes it', err(r) or 'ok'); last(t, 1); t.undo()
