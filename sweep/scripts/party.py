from content import *
from fight import *
def party(smith=True,lv=(3,5,3,3,4)):
    P={}
    if smith:
        base=dict(race=S['race'],skills=['skill:arcana','skill:perception'],armorKey='equipment:scale-mail',shield=True,cantripKeys=['spell:fire-bolt','spell:mending'],_asi='intelligence')
        spells=[S['shard'],S['burst'],'spell:cure-wounds',S['temper']]
        P['runa']=create(PL[0],'Runa',sheet(S['smith'],lv[0],(10,14,14,15,12,8),sub=S['sub'],weaponKeys=[S['weapon'],'equipment:crossbow-light'],preparedSpellKeys=spells,**base),prefer=('Gume Rúnico','Couro Rúnico'))
        P['nilo']=create(PL[4],'Nilo',sheet(S['smith'],lv[4],(8,14,14,15,12,10),sub=S['sub'],weaponKeys=['equipment:mace'],preparedSpellKeys=[S['mender'],S['fumes'],'spell:cure-wounds'],**base),prefer=('Gume Rúnico','Couro Rúnico'))
    P['bela']=create(PL[1],'Bela',sheet('class:wizard',lv[1],(8,14,14,16,12,10),race='race:gnome',subrace='subrace:rock-gnome',sub='subclass:evocation',skills=['skill:arcana','skill:history'],weaponKeys=['equipment:dagger'],
        cantripKeys=['spell:fire-bolt','spell:ray-of-frost','spell:light','spell:mending'],knownSpellKeys=(W:=['spell:magic-missile','spell:shield','spell:mage-armor','spell:detect-magic','spell:find-familiar','spell:sleep','spell:scorching-ray','spell:web','spell:hold-person','spell:fireball','spell:haste','spell:thunderwave','spell:burning-hands','spell:misty-step']),
        preparedSpellKeys=['spell:magic-missile','spell:shield','spell:mage-armor','spell:scorching-ray','spell:fireball','spell:haste'],_asi='dexterity'))
    P['salvia']=create(PL[2],'Sálvia',sheet('class:druid',lv[2],(10,14,14,12,16,8),race='race:human',sub='subclass:land',skills=['skill:nature','skill:perception'],armorKey='equipment:leather-armor',shield=True,weaponKeys=['equipment:quarterstaff'],
        cantripKeys=['spell:shillelagh','spell:produce-flame'],preparedSpellKeys=['spell:cure-wounds','spell:healing-word','spell:goodberry','spell:entangle','spell:moonbeam','spell:lesser-restoration'],_asi='wisdom'))
    P['ivo']=create(PL[3],'Ivo',sheet('class:warlock',lv[3],(8,14,14,10,12,15),race='race:tiefling',sub='subclass:fiend',skills=['skill:arcana','skill:deception'],armorKey='equipment:leather-armor',weaponKeys=['equipment:dagger'],
        cantripKeys=['spell:eldritch-blast','spell:chill-touch'],knownSpellKeys=['spell:hellish-rebuke','spell:charm-person','spell:hold-person','spell:invisibility'],_asi='charisma'))
    return P
if __name__=='__main__':
    open_log('A03-00-setup')
    try: S['p']=party()
    except Err as e: print(e.code,e.msg,json.dumps(e.det,ensure_ascii=False)[:2500]); raise SystemExit
    S['map']=make_map()
    for i,(k,c) in enumerate(S['p'].items()): place(S['map'],c,3,3+i)
    S['sess']=session(S['map']); save(); print(S)
