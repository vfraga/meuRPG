"""A10 batch 3: a fight with someone down, potions, healing, death saves, an undo two actions later, and what goes on after it."""
from a10 import *
def main():
    p=S['p']; B,D,I,R,N=p['bela'],p['salvia'],p['ivo'],p['runa'],p['nilo']; r,b,d,i,n=PL
    open_log('A10-03-fight'); end_any(); rest('LONG')
    give(B,['item:potion-of-healing-common']*3)
    cols={R:(4,4),B:(5,5),D:(5,6),I:(6,5),N:(5,4)}
    for c,(x,y) in cols.items(): place(S['map'],c,x,y)
    f=Fight([R,B,D,I,N],[('monster:goblin',2)],order=['Bela','Sálvia','Ivo','Runa','Nilo'])
    log([(c['label'],c.get('col'),c.get('row'),c.get('initiative')) for c in f.e()['combatants']])
    log('## 5 potion to a fallen ally'); f.hp('Ivo',0); f.show('Ivo','down',(M,i,b))
    k=[x['id'] for x in items_of(B) if x['key']=='item:potion-of-healing-common']
    log('targets offered',b('ListConsumableTargets',characterId=B,entryId=k[0]))
    b.t('UseConsumable',characterId=B,entryId=k[0],targetCharacterId=I,typedFaces=[3,2]); f.show('Ivo','after the potion',(M,i,b)); f.tail(1,M); f.tail(1,d)
    log('second potion in the same turn'); b.t('UseConsumable',characterId=B,entryId=k[1],rollInApp=True)
    log('undo by the master'); f.undo(); f.show('Ivo','after undo',(M,i,b)); log('items',[x['id'] for x in items_of(B)]==k, len(items_of(B)))
    b.t('UseConsumable',characterId=B,entryId=k[0],targetCharacterId=I,typedFaces=[3,2]); f.show('Ivo','given again',(M,i))
    f.end(b)
    log('## 6 healing in the fight + undo two actions later'); f.hp('Ivo',2); 
    f.cast(d,'Sálvia','spell:healing-word',['Ivo'],1,poolSum=4); f.show('Ivo','healed',(M,i,b)); f.tail(1,b); 
    f.cast(d,'Sálvia','spell:cure-wounds',['Ivo'],1,poolSum=8); f.end(d)
    log('Ivo acts: cantrip'); f.cast(i,'Ivo','spell:eldritch-blast',[c['label'] for c in f.e()['combatants'] if c['label'].startswith('Goblin')][:1],0,d20Face=15)
    f.tail(2); V(D,d,'before undo')
    for _ in range(3): f.undo()
    f.show('Ivo','after 3 undos',(M,i,b)); V(D,d,'after 3 undos'); f.show('Sálvia','',(M,d))
    S['f']=f.id; save()
    log('## 7 death saves'); f.hp('Ivo',0); f.show('Ivo','down again',(M,i,b)); 
    f.to('Ivo'); log('due?',f.c('Ivo').get('deathSaveDue')); f.do(i,'RollDeathSave',combatantId=f.c('Ivo')['id'],d20Face=1); f.show('Ivo','nat 1',(M,i,b)); f.tail(1,b)
    log('attack at 0 by a goblin, crit'); f.to('Runa'); 
    f.to('Ivo'); f.do(i,'RollDeathSave',combatantId=f.c('Ivo')['id'],d20Face=20); f.show('Ivo','nat 20',(M,i,b))
    log('## 25 two heal at once'); f.to('Bela'); f.hp('Ivo',f.c('Ivo')['hitPointsMax']-3)
    f.close(); log('after the fight'); V(I,i); V(D,d)
if __name__=='__main__': main()
