from rig import *
t=Table('Dividido'); r=t.M('StartEncounter',campaignId=t.c,idempotencyKey=str(uuid.uuid4()),name='Andar de baixo',participants=[{'characterId':t.ch['Vela']},{'characterId':t.npc['Goblin'],'count':1,'hidden':False}]); t.e=r['encounter']['id']
for l,f in (('Vela',17),('Goblin',3)): t(t.M,'SubmitInitiative',combatantId=t.id(l),d20Face=f)
t(t.M,'BeginCombat')
print('brasa casts outside',why(t.P['Brasa'].try_('CastSpellOutsideCombat',campaignId=t.c,casterCharacterId=t.ch['Brasa'],spellKey='spell:invisibility',slot={'level':3,'pact':True},targetIds=[t.ch['Brasa']],rollInApp=True,idempotencyKey=str(uuid.uuid4()))[1]))
print('musgo cures outside',why(t.P['Musgo'].try_('CastSpellOutsideCombat',campaignId=t.c,casterCharacterId=t.ch['Musgo'],spellKey='spell:cure-wounds',slot={'level':1},targetIds=[t.ch['Brasa']],rollInApp=True,idempotencyKey=str(uuid.uuid4()))[1]))
print('group check of the others',why(t.M.try_('RequestGroupCheck',campaignId=t.c,idempotencyKey=str(uuid.uuid4()),skillKey='skill:stealth',dc=12,characterIds=[t.ch['Brasa'],t.ch['Musgo']])[1]))
t.save('A07-28-outside.json'); print(t.c)
