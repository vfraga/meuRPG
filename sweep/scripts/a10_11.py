"""A10 batch 11: the druid as a wolf: healed, over a short and a long rest, dropped to 0 in a fight; and a rest asked for while a fight waits to begin."""
from a10_7 import *
if __name__=='__main__':
    open_log('A10-18-beast'); end_any(); vitals(I,hitPointsCurrent=5,_quiet=True); rest('LONG',_quiet=True); vitals(D,hitPointsCurrent=9,_quiet=True)
    def W(l):
        for w in (M,d,b):
            v=vit(D,w); log('  ',l,w.name,{k:x for k,x in (v or {}).items() if k in('hitPointsCurrent','hitPointsMax','hitDiceUsed') or 'wild' in k.lower() or 'beast' in k.lower() or 'form' in k.lower()},[q for q in short(v)['res'].items()] if v else '')
    x=d.t('AssumeWildShape',characterId=D,beastKey='monster:wolf'); W('wolf')
    log('master hurts the wolf by hand to 4, then the wizard gives a potion'); 
    pot=[q['id'] for q in items_of(B) if 'healing' in q['key']]; b.t('UseConsumable',characterId=B,entryId=pot[0],targetCharacterId=D,typedFaces=[4,4]); W('after a potion on a full wolf')
    rest('SHORT'); W('after a short rest'); 
    d.t('SpendHitDice',characterId=D,faces=8,typedFace=5); W('hit die as a wolf')
    f=Fight([D,B],[('monster:ogre',1)],order=['Bela','Sálvia'],name='Lobo'); x=M.t('TakeRest',kind='REST_KIND_LONG'); f.show('Sálvia','in the fight',(M,d,b)); f.to('Ogro')
    P=None; f.attack(M,'Ogro','Sálvia','basic:1',19); P=f.pend('Ogro')
    if P: f.dmg(M,P[0]['id'],typedSum=12); M.t('ApplyPendingDamage',encounterId=f.id,pendingDamageId=P[0]['id'])
    f.show('Sálvia','hit for 16',(M,d,b)); W('hit for 16'); f.tail(2,b); f.close(); rest('LONG'); W('after the night')
