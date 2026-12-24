"""The table's own content (invented): a rune smith, its subclass, race, spells, feat, weapon and creatures."""
from base import *
def T(text): return [text]
def F(name,text='',effects=(),**kw):
    d={'namePt':name,'descPt':T(text or name),'effects':list(effects)}; d.update(kw); return d
def add(field,body,who=M):
    for e in who('ListTableEntries',_quiet=True).get('entries',[]):
        if e['namePt']==body['namePt']: return e['key']
    try: return who('CreateTableEntry',**{field:body},_quiet=True)['entry']['key']
    except Err as e: print('REFUSED',body['namePt'],json.dumps(e.det,ensure_ascii=False)[:900] or e.msg); return None
def smith():
    lv=[{'features':[
          F('Remendo Rúnico','Com uma ação, uma runa cura 1d8 + Inteligência.',[
            {'type':'resource','resource':'runas','max':'2','recharge':'long_rest'},
            {'type':'grant_action','economy':'action','resource':'runas','heal':'1d8','ability':'int','textPt':'Cura 1d8 + Inteligência.'}]),
          F('Placa de Bolso','+1 na CA com armadura.',[{'type':'modifier','target':'ac','mode':'add','value':'1','when':'armor() != "none"'}])]},
        {'features':[
          F('Infusões do Ferreiro','Conhece infusões.',[{'type':'choice','choice':'feature','count':2}],
            options=[F('Gume Rúnico','Arma +1.',infusion={'accepts':'INFUSION_ACCEPTS_WEAPON','effect':'INFUSION_EFFECT_ITEM_BONUS','bonusSteps':[{'classLevel':2,'bonus':1}]}),
                     F('Couro Rúnico','Armadura +1.',infusion={'accepts':'INFUSION_ACCEPTS_ARMOR_OR_SHIELD','effect':'INFUSION_EFFECT_ITEM_BONUS','bonusSteps':[{'classLevel':2,'bonus':1}]}),
                     F('Lanterna Rúnica','Um objeto brilha.',infusion={'accepts':'INFUSION_ACCEPTS_ANY_OBJECT','effect':'INFUSION_EFFECT_NONE'})],
            infusionRule={'limitSteps':[{'classLevel':2,'active':2}]})]},
        {'features':[]},{'features':[]},{'features':[]}]+[{} for _ in range(15)]
    for i,l in enumerate(lv): l['cantripsKnown']=2
    half=[[0],[2],[3],[3],[4,2],[4,2],[4,3],[4,3],[4,3,2],[4,3,2],[4,3,3],[4,3,3],[4,3,3,1],[4,3,3,1],[4,3,3,2],[4,3,3,2],[4,3,3,3,1],[4,3,3,3,1],[4,3,3,3,2],[4,3,3,3,2]]
    half[0]=[2]
    for l,h in zip(lv,half): l['slots']=(h+[0]*9)[:9]
    return {'namePt':'Ferreiro de Runas','hitDie':8,'savingThrows':['ABILITY_CONSTITUTION','ABILITY_INTELLIGENCE'],'skillChoose':2,
        'skillFrom':['skill:arcana','skill:history','skill:investigation','skill:perception'],
        'proficiencies':['proficiency:light-armor','proficiency:medium-armor','proficiency:shields','proficiency:simple-weapons'],
        'subclassLevel':3,'casting':{'kind':'half','ability':'ABILITY_INTELLIGENCE','preparation':'prepared','startLevel':1,'ritual':True,
        'preparedMax':'max(1, mod("int") + floor(level() / 2))',
        'srdSpellKeys':['spell:cure-wounds','spell:detect-magic','spell:fire-bolt','spell:mending','spell:light','spell:aid','spell:faerie-fire','spell:grease','spell:lesser-restoration','spell:invisibility']},'levels':lv}
def spell(name,level,target,classes,**kw):
    d={'namePt':name,'level':level,'schoolKey':'school:evocation','castingTime':{'unit':'CASTING_TIME_UNIT_ACTION','amount':1},
       'range':{'kind':'SPELL_RANGE_KIND_RANGED','distanceFt':60},'duration':{'kind':'SPELL_DURATION_KIND_INSTANTANEOUS'},'components':{'verbal':True,'somatic':True},
       'classKeys':classes,'descPt':T(name+' (magia da mesa).'),'target':target}; d.update(kw); return d
def build():
    S['smith']=add('tableClass',smith())
    S['race']=add('tableRace',{'namePt':'Povo do Bronze','size':'Medium','speedFt':25,'abilityBonuses':scores(0,0,1,2,0,0),'darkvisionFt':60,'languages':['language:common'],
        'traits':[F('Sangue de Bronze','Resistência a veneno.',[{'type':'resistance','kind':'resist','damageTypes':['damage-type:poison']}])]})
    c=[S['smith'],'class:wizard']
    S['shard']=add('tableSpell',spell('Lasca Gélida',1,{'kind':'TABLE_SPELL_TARGET_KIND_CREATURE'},c,attack='ranged',
        damage=[{'damageTypeKey':'damage-type:cold','dice':'2d6','perSlotLevel':'1d6'}],duration={'kind':'SPELL_DURATION_KIND_TIMED','amount':1,'unit':'SPELL_DURATION_UNIT_ROUND'},
        effect={'applies':'TABLE_EFFECT_APPLIES_HIT','modifiers':[{'kind':'TABLE_EFFECT_MODIFIER_KIND_ATTACK_DISADVANTAGE'}],'playerLabelPt':'Gelado','visibility':'TABLE_EFFECT_AUDIENCE_PUBLIC'}))
    S['burst']=add('tableSpell',spell('Estouro de Faíscas',1,{'kind':'TABLE_SPELL_TARGET_KIND_AREA','shape':'TABLE_AREA_SHAPE_SPHERE','sizeFt':10},c,
        save={'ability':'ABILITY_DEXTERITY','onSuccess':'SPELL_SAVE_SUCCESS_HALF'},damage=[{'damageTypeKey':'damage-type:fire','dice':'3d6','perSlotLevel':'1d6'}],higherLevelPt=T('+1d6 por círculo.')))
    S['temper']=add('tableSpell',spell('Têmpera',1,{'kind':'TABLE_SPELL_TARGET_KIND_CREATURE'},c,concentration=True,
        duration={'kind':'SPELL_DURATION_KIND_TIMED','amount':1,'unit':'SPELL_DURATION_UNIT_MINUTE','upTo':True},
        effect={'applies':'TABLE_EFFECT_APPLIES_ALL','modifiers':[{'kind':'TABLE_EFFECT_MODIFIER_KIND_ROLL_DIE','die':4,'sign':1,'appliesTo':['TABLE_EFFECT_ROLL_KIND_ATTACK']}],'playerLabelPt':'Temperado','visibility':'TABLE_EFFECT_AUDIENCE_PUBLIC'}))
    S['fumes']=add('tableSpell',spell('Vapor Tóxico',1,{'kind':'TABLE_SPELL_TARGET_KIND_CREATURE'},c,
        save={'ability':'ABILITY_CONSTITUTION','onSuccess':'SPELL_SAVE_SUCCESS_NONE'},duration={'kind':'SPELL_DURATION_KIND_TIMED','amount':1,'unit':'SPELL_DURATION_UNIT_MINUTE'},
        effect={'applies':'TABLE_EFFECT_APPLIES_FAILED_SAVE','conditions':['condition:poisoned'],'playerLabelPt':'Intoxicado','visibility':'TABLE_EFFECT_AUDIENCE_PUBLIC'}))
    S['mender']=add('tableSpell',spell('Solda Viva',1,{'kind':'TABLE_SPELL_TARGET_KIND_CREATURES','count':2,'perSlotLevel':1},c,heal={'dice':'1d6','perSlotLevel':'1d6','addsModifier':True}))
    S['automaton']=add('tableCreature',{'namePt':'Autômato de Cobre','baseKey':'monster:animated-armor','hitPoints':22,'armorClass':15,
        'attacks':[{'namePt':'Pancada de Cobre','melee':True,'reachFt':5,'diceCount':1,'diceSides':8,'damageBonus':'2','damageType':'damage-type:bludgeoning','toHit':'4'}],
        'damageMods':[{'kind':'resist','damageTypes':['damage-type:lightning']}],
        'traits':[{'namePt':'Corpo de Cobre','textPt':'Não dorme nem respira.'}],'textActions':[{'namePt':'Apito de Alarme','textPt':'Apita e todos ouvem.'}]})
    S['cannon']=add('tableCreature',{'namePt':'Canhão Rúnico','baseKey':'monster:animated-armor','hitPoints':10,'hitPointsFormula':'5 * level()','armorClass':18,'size':'CREATURE_SIZE_SMALL',
        'speeds':{'walkFt':15},'mendingDice':'2d6','attacks':[{'namePt':'Raio Rúnico','rangeFt':120,'diceCount':2,'diceSides':8,'damageType':'damage-type:force','toHit':'prof() + mod("int")'}],
        'textActions':[{'namePt':'Clarão','textPt':'Ilumina 6 m.'}]})
    S['sub']=add('tableSubclass',{'namePt':'Bombardeiro','classKey':S['smith'],'level':3,'descPt':T('Constrói canhões.'),
        'levels':[{'level':3,'features':[F('Canhão de Bolso','Cria um canhão.',[{'type':'resource','resource':'canhoes','max':'1','recharge':'long_rest'}],
              summon={'creatureKeys':[S['cannon']],'count':'1','turnMode':'TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION','role':'TABLE_SUMMON_ROLE_COMPANION','maxLive':1,'replaces':'TABLE_SUMMON_REPLACES_SAME_SUMMON',
                 'resourceKey':'canhoes','resourceCost':1,'castingTime':{'unit':'CASTING_TIME_UNIT_ACTION','amount':1},'duration':{'kind':'SPELL_DURATION_KIND_TIMED','amount':1,'unit':'SPELL_DURATION_UNIT_HOUR'},'commandRangeFt':60,'slotMinLevel':1}),
            F('Barreira de Faíscas','Aliados a 3 m ganham PV temporários.',[{'type':'resource','resource':'barreiras','max':'2','recharge':'long_rest'},{'type':'grant_action','economy':'bonus_action','resource':'barreiras',
               'use':{'targets':{'min':1,'max':6,'who':'FEATURE_TARGET_WHO_ALLY','rangeFt':10},'applies':{'tempHp':'5 + mod("int")'}}}])]},
          {'level':5,'features':[F('Ataque Duplo','Ataca duas vezes.',[{'type':'extra_attack','count':2}]),
            F('Golpe Carregado','+1d8 de força uma vez por turno.',[{'type':'extra_damage','applies':'any_target','dice':'1','diceSides':8,'damageType':'damage-type:force','frequency':'once_per_turn'}])]}],
        'alwaysPrepared':[{'classLevel':3,'spellKey':'spell:shield'},{'classLevel':3,'spellKey':'spell:thunderwave'}]})
    S['feat']=add('tableFeat',{'namePt':'Mente de Ferro','descPt':T('+1 CON e vantagem para manter a concentração.'),'effects':[
        {'type':'modifier','target':'score.con','mode':'add','value':'1','cap':20},{'type':'modifier','target':'initiative','mode':'add','value':'5'}]})
    S['weapon']=add('tableWeapon',{'namePt':'Martelo-Corrente','descPt':T('Um martelo preso a uma corrente.'),'category':'WEAPON_CATEGORY_SIMPLE','damage':'1d10','damageType':'damage-type:bludgeoning','properties':['weapon-property:reach'],'weightOz':96,'priceCp':1500})
    save()
if __name__=='__main__':
    try: build()
    except Err as e: save(); print(e.code,e.msg,json.dumps(e.det,ensure_ascii=False)[:3000])
    print(S)
