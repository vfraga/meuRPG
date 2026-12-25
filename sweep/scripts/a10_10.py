"""A10 batch 10: a one-minute effect past the fight; Healing Word and a potion at once; the druid in beast form."""
from a10_7 import *
if __name__=='__main__':
    open_log('A10-17-minute-and-beast'); f=F2(); log('## 25 Healing Word and a potion at the same moment on Ivo at 18 of 24'); f.hp('Ivo',18); f.to('Bela')
    pot=[q['id'] for q in items_of(B) if 'healing' in q['key']]; f.close(); vitals(I,hitPointsCurrent=18,_quiet=True); V(D,d)
    both(lambda:d.t('CastSpellOutsideCombat',casterCharacterId=D,spellKey='spell:healing-word',slot={'level':1},targetIds=[I],typedSum=3),lambda:b.t('UseConsumable',characterId=B,entryId=pot[0],targetCharacterId=I,typedFaces=[1,1])); V(I,i); V(D,d); log('potions',len(pot),'->',len([q for q in items_of(B) if 'healing' in q['key']]))
    log('## 16 Entangle and a one-minute condition; the fight ends; ten minutes pass')
    f=Fight([R,B,D,I],[('monster:ogre',1)],order=['Bela','Sálvia','Ivo','Runa'],name='Minuto'); f.to('Runa')
    x=M.t('ApplyEffect',encounterId=f.id,targetIds=[f.c('Runa')['id']],catalogKey='condition:frightened',durationKind='EFFECT_DURATION_KIND_ROUNDS',rounds=10) if 'ApplyEffect' in __import__('p').SVC else None; log(str(x)[:200])
    f.show('Runa','',(M,r,b)); f.to('Bela'); f.cast(b,'Bela','spell:haste',['Runa'],3); f.show('Runa','hasted',(M,r,b)); f.close(); E_('after the fight'); log(str(M('ListSpellCasts',_quiet=True).get('active'))[:500])
    M.t('AdvanceGameTime',seconds=600); E_('ten minutes later'); log('running',M('ListSpellCasts',_quiet=True).get('active'))
