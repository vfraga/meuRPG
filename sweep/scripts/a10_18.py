"""A10 extra batch 18: haste whose caster stays out of the fight; two concentration spells; prepare on two devices; hit dice in setup; false life and rests; dead characters and healing."""
from a10_14 import *
if __name__=='__main__':
    open_log('A10-32-extra'); end_any(); EX(0); rest('LONG',_quiet=True)
    log('## 27 the caster stays out of the fight and is hurt or drops'); b.t('CastSpellOutsideCombat',casterCharacterId=B,spellKey='spell:haste',slot={'level':3},targetIds=[R],_quiet=True)
    f=Fight([R,D],[('monster:goblin',1)],order=['Runa','Sálvia'],name='Sem a maga'); f.show('Runa','hasted',(M,)); vitals(B,hitPointsCurrent=0,_quiet=True); log('casts running',str(M('ListSpellCasts',_quiet=True).get('active'))[:160]); f.show('Runa','Bela is at 0, outside',(M,r)); f.close(); E_('after')
    vitals(B,hitPointsCurrent=32,_quiet=True); rest('LONG',_quiet=True)
    log('## 28 a new concentration spell in the fight by a late caster'); b.t('CastSpellOutsideCombat',casterCharacterId=B,spellKey='spell:haste',slot={'level':3},targetIds=[R],_quiet=True)
    f=Fight([R,D],[('monster:goblin',1)],order=['Runa','Sálvia'],name='Outra'); f.do(M,'AddCombatants',participants=[{'characterId':B}],_quiet=True); f.do(b,'SubmitInitiative',combatantId=f.c('Bela')['id'],d20Face=10,_quiet=True); f.to('Bela'); x=f.cast(b,'Bela','spell:haste',['Bela'],3); [f.show(q,'two hastes?',(M,)) for q in ('Runa','Bela')]; f.close()
    log('## 29 hit dice while a fight is being set up; then begun'); rest('SHORT',_quiet=True); vitals(R,hitPointsCurrent=10,_quiet=True)
    f=Fight([R],[('monster:goblin',1)],name='Preparando',begin=False); r.t('SpendHitDice',characterId=R,faces=8,typedFace=3); 
    for c in f.e()['combatants']: M.t('SubmitInitiative',encounterId=f.id,combatantId=c['id'],d20Face=10,_quiet=True)
    M.t('BeginCombat',encounterId=f.id,_quiet=True); r.t('SpendHitDice',characterId=R,faces=8,typedFace=3); f.close(); r.t('SpendHitDice',characterId=R,faces=8,typedFace=3)
    log('## 30 prepare on two devices at once'); rest('LONG',_quiet=True); c=d('GetCharacter',characterId=D,_quiet=True)['character']; 
    both(lambda:d.t('SetPreparedSpells',characterId=D,preparedSpellKeys=['spell:goodberry','spell:cure-wounds'],revision=c['revision']),lambda:d.t('SetPreparedSpells',characterId=D,preparedSpellKeys=['spell:entangle','spell:healing-word'],revision=c['revision'])); log(d('GetCharacter',characterId=D,_quiet=True)['character']['sheet']['full']['preparedSpellKeys'])
    log('## 31 a character whose death was confirmed: cure, potion, rest'); f=Fight([I,B,D],[('monster:ogre',1)],order=['Ivo','Bela','Sálvia'],name='Morte'); f.hp('Ivo',0); 
    for face in (1,5):
        f.to('Ivo'); i.t('RollDeathSave',encounterId=f.id,combatantId=f.c('Ivo')['id'],d20Face=face,_quiet=True); f.show('Ivo','',(M,b)); f.end(i,_quiet=True)
    M.t('ConfirmDeath',encounterId=f.id,combatantId=f.c('Ivo')['id']); f.show('Ivo','dead',(M,i,b)); f.to('Sálvia'); f.cast(d,'Sálvia','spell:healing-word',['Ivo'],1); f.close(); d.t('CastSpellOutsideCombat',casterCharacterId=D,spellKey='spell:healing-word',slot={'level':1},targetIds=[I],typedSum=3); rest('LONG',_quiet=True); V(I,i); V(I,M); x=vitals(I,hitPointsCurrent=1); V(I,M); rest('LONG',_quiet=True); V(I,i)
