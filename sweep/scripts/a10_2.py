"""A10 batch 2: potions, scrolls, items, inside and outside a fight."""
from a10 import *
def main():
    p=S['p']; B,D,I=p['bela'],p['salvia'],p['ivo']; b,d,i=PL[1],PL[2],PL[3]
    open_log('A10-02-items'); end_any()
    give(B,['item:potion-of-healing-common','item:potion-of-healing-common','item:potion-of-healing-greater','item:potion-of-heroism','item:potion-of-giant-strength-hill','item:potion-of-resistance-fire','item:spell-scroll-2nd','item:spell-scroll-1st','item:wand-of-magic-missiles','item:oil-of-slipperiness'])
    log('items',items_of(B,b))
    log('## 4 outside a fight, hurt, then at full'); vitals(B,hitPointsCurrent=8)
    k=entry(B,'item:potion-of-healing-common'); key=K()
    both(lambda:b.t('UseConsumable',characterId=B,entryId=k,rollInApp=True,idempotencyKey=key),lambda:b.t('UseConsumable',characterId=B,entryId=k,rollInApp=True,idempotencyKey=key)); V(B,b)
    log('two people use the same potion at once:'); k=entry(B,'item:potion-of-healing-greater'); vitals(B,hitPointsCurrent=8)
    both(lambda:b.t('UseConsumable',characterId=B,entryId=k,typedFaces=[4,4,4,4]),lambda:M.t('UseConsumable',characterId=B,entryId=k,typedFaces=[4,4,4,4])); V(B,b)
    log('## 13, 24 text items'); 
    for x in('item:potion-of-heroism','item:potion-of-giant-strength-hill','item:potion-of-resistance-fire','item:spell-scroll-2nd','item:oil-of-slipperiness'): b.t('UseConsumable',characterId=B,entryId=entry(B,x),rollInApp=True)
    log('effects the player reads',eff(b)); log('effects another reads',eff(d)); V(B,b)
    log('hours pass'); M.t('AdvanceGameTime',seconds=3600); log('effects after 1 hour',eff(b))
    log('## 20 wand'); w=entry(B,'item:wand-of-magic-missiles'); b.t('SpendCharges',characterId=B,entryId=w,amount=3); log(items_of(B,b)); b.t('SetAttunement',characterId=B,entryId=w,attuned=True)
    rest('LONG'); log('after a long rest',items_of(B,b)); M.t('Dawn'); log('after dawn',items_of(B,b))
if __name__=='__main__': main()
