"""A10 batch 4: undo with a potion in the chain; two actions later; hurt at 0; heals at once; concentration through the end of the fight and a rest."""
from a10 import *
p=S['p']; B,D,I,R,N=p['bela'],p['salvia'],p['ivo'],p['runa'],p['nilo']; r,b,d,i,n=PL
open_log('A10-04-undo'); end_any(); rest('LONG'); f=Fight([R,B,D,I,N],[('monster:goblin',1)],order=['Bela','Sálvia','Ivo','Runa','Nilo'])
G=[c['label'] for c in f.e()['combatants'] if 'Goblin' in c['label']][0]
f.hp('Bela',10); it=[x['id'] for x in items_of(B) if x['key']=='item:potion-of-healing-common']; log('potions',it)
log('Bela walks, then drinks by mistake, then the master undoes')
f.do(b,'MoveCombatant',combatantId=f.c('Bela')['id'],col=5,row=4) if False else f.do(b,'MoveCombatant',combatantId=f.c('Bela')['id'],col=6,row=6)
b.t('UseConsumable',characterId=B,entryId=it[0],typedFaces=[1,1]); f.tail(3)
u=M('ListCombatLog',encounterId=f.id,_quiet=True); log('what the master may undo now:',u.get('undoableEventId'),[(x['kind'],x.get('undoable')) for rr in u['rounds'] for x in rr['entries']])
f.undo(); f.show('Bela','after the undo',(M,b)); log('potions',[x['id'] for x in items_of(B) if x['key']=='item:potion-of-healing-common'])
f.end(b); f.hp('Ivo',2)
log('## 6 druid heals by a cure in the fight; undo two actions later')
x=f.cast(d,'Sálvia','spell:cure-wounds',['Ivo'],1); P=f.pend('Sálvia'); log('pending',P); 
if P: f.dmg(d,P[0]['id'],typedSum=8)
f.show('Ivo','healed',(M,i,b)); f.tail(1,b); f.end(d)
f.cast(i,'Ivo','spell:eldritch-blast',[G],0,d20Face=2); f.show('Ivo','',(M,)); f.end(i)
for _ in range(5):
    q=f.undo()
    if isinstance(q,Err): break
f.show('Ivo','after the undos',(M,i)); V(D,d); log('turn of',f.cur()['label'])
log('## 25 two heals at the same moment near the maximum'); f.to('Sálvia'); f.hp('Ivo',22)
f.close()
both(lambda:d.t('CastSpellOutsideCombat',casterCharacterId=D,spellKey='spell:cure-wounds',slot={'level':1},targetIds=[I],typedSum=8),lambda:b.t('UseConsumable',characterId=B,entryId=(it[1:]or it)[0],targetCharacterId=I,typedFaces=[4,4])); V(I,i); V(D,d)
