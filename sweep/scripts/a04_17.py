from fight import *
evidence('A04-npc-bow')
f=F('a'); M,J=f.M,f.J; bat=f.st['bat']; M.e('EndEncounter')
f.start('Arqueira',[],parts=f.st['pcs']+[f.st['npc']],mapPointId=bat); f.begin([]); f.to('Dona Ismália'); f.put('Dona Ismália',9,8); f.put('Sálvia',9,12-3+3) if 0 else None
o=M('GetTurnOptions',encounterId=M.enc,combatantId=f.id('Dona Ismália')); say([a['attack'] for a in o['options']['attacks']]); say([ (t['attackKey'],[(x['label'],x.get('distanceFt'),x.get('tooFar')) for x in t['targets']]) for t in o['attackTargets']])
f.put('Dona Ismália',2,8); k=[a['attack']['key'] for a in o['options']['attacks'] if a['attack']['name']=='Arco longo'][0]
say(M.e('RollAttack',attackerId=f.id('Dona Ismália'),attackKey=k,targetId=f.id('Rocha'),rollInApp=True).get('details'))
