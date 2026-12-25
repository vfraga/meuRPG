from fight import *
evidence('A14-reinforcements')
f=F('b'); M,J=f.M,f.J
def undo():
    u=M.e('ListCombatLog',_k=False).get('undoableEventId'); return R(M.e('UndoLastAction',expectedEventId=u)) if u else 'nothing undoable'
f.win(); f.end(); f.win(); say('turn',f.cur())
r=M.e('AddMonsters',creatureKey='monster:goblin',count=2,hidden=False,hitPoints='MONSTER_HIT_POINTS_AVERAGE'); say('two goblins join by mistake',R(r)); L=[(c['label'],c.get('initiativeTotal') or c.get('initiative')) for c in f.e()['combatants']]; say(json.dumps(L,ensure_ascii=False)); say('J2 order',[c['label'] for c in J[1].e('GetEncounter',_k=False)['encounter']['combatants']])
say('undo',undo())
new=[l for l,_ in L if l.startswith('Goblin') and l!='Goblin']; say(new)
for l in new: say('remove',l,R(M.e('RemoveCombatant',combatantId=f.id(l))))
say('undo a removal',undo()); say([c['label'] for c in f.e()['combatants']]); log(J[1],M.enc,3)
say('J2 joins? remove a player character by mistake',R(M.e('RemoveCombatant',combatantId=f.id('Pavio')))); say('undo',undo()); say([c['label'] for c in f.e()['combatants']])
r=M.e('AddCombatants',participants=[dict(characterId=f.st['pcs'][4])]); say('Pavio joins again',R(r)); say([(c['label'],c.get('position') or c.get('col'),(c.get('initiativeTotal') or c.get('initiative'))) for c in f.e()['combatants'] if c['label']=='Pavio'])
