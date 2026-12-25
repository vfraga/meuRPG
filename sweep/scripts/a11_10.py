from at import *
t = open_tab('a11-10-owl-help.txt'); C = t.T['ch']; O = 'basic:0'
print('open windows', json.dumps(t.enc().get('reactionWindows', []), ensure_ascii=False)[:900])
for w in t.enc().get('reactionWindows', []): print('pass', err(t('MESTRE', 'PCombatService/AnswerReaction', encounterId=t.e, windowId=w['id'], answer='REACTION_CHOICE_PASS')) or 'ok')
t.until('Rocha'); t.end(); t.put('Coruja', 4, 5); print(t.until('Coruja'), t.cur())
r = t('Pensa', 'PCombatService/MoveCombatant', encounterId=t.e, combatantId=t.id('Coruja'), col=8, row=5); print('fly', err(r) or 'ok')
B = dict(encounterId=t.e, combatantId=t.id('Coruja'), helperId=t.id('Coruja'), allyId=t.id('Rocha'), targetId=t.id('Ogro'))
import subprocess
