# a home-made inventor and one spell of its own (invented here, from no book), with six wolves... goblins to hit
from a09 import *
def before(t):
    d=t.M('GetClassTableDefaults',campaignId=t.c,castingKind='half') if 0 else None
    pb=lambda l:2+(l-1)//4
    half=[[],[2],[3],[3],[4,2],[4,2],[4,3],[4,3],[4,3,2],[4,3,2],[4,3,3],[4,3,3],[4,3,3,1],[4,3,3,1],[4,3,3,2],[4,3,3,2],[4,3,3,3,1],[4,3,3,3,1],[4,3,3,3,2],[4,3,3,3,2]]
    cls={'namePt':'Inventora de Teste','hitDie':8,'savingThrows':['ABILITY_CONSTITUTION','ABILITY_INTELLIGENCE'],'skillChoose':2,'skillFrom':['skill:arcana','skill:investigation','skill:perception'],'proficiencies':['proficiency:light-armor','proficiency:simple-weapons'],'subclassLevel':3,'aslLevels':None,'asiLevels':[4,8,12,16,19],'casting':{'kind':'half','ability':'ABILITY_INTELLIGENCE','preparation':'prepared','preparedMax':'max(1, mod("int") + floor(level()/2))','startLevel':1},
      'levels':[{'profBonus':pb(i+1),'cantripsKnown':2,'slots':((half[i] or [2])+[0]*9)[:9]} for i in range(20)]}; cls.pop('aslLevels')
    ok,j=t.M.try_('CreateTableEntry',campaignId=t.c,tableClass=cls,idempotencyKey=str(uuid.uuid4())); print('class',ok,(j.get('entry',{}).get('key') if ok else J(j,1500)))
    if not ok: raise SystemExit
    t.k=j['entry']['key']
    sp={'namePt':'Estilhaço Latejante','level':1,'schoolKey':'school:evocation','castingTime':{'unit':'CASTING_TIME_UNIT_ACTION','amount':1},'range':{'kind':'SPELL_RANGE_KIND_RANGED','distanceFt':60},'duration':{'kind':'SPELL_DURATION_KIND_INSTANTANEOUS'},'components':{'verbal':True,'somatic':True},'classKeys':[t.k],'descPt':['Uma esfera de lascas estoura num ponto que você vê.'],'target':{'kind':'TABLE_SPELL_TARGET_KIND_AREA','shape':'TABLE_AREA_SHAPE_SPHERE','sizeFt':10},'save':{'ability':'ABILITY_DEXTERITY','onSuccess':'SPELL_SAVE_SUCCESS_HALF'},'damage':[{'damageTypeKey':'damage-type:thunder','dice':'2d8','perSlotLevel':'1d8'}]}
    ok,j=t.M.try_('CreateTableEntry',campaignId=t.c,tableSpell=sp,idempotencyKey=str(uuid.uuid4())); print('spell',ok,(j.get('entry',{}).get('key') if ok else J(j,1500)))
    if not ok: raise SystemExit
    t.s=j['entry']['key']
    INV['sheet']['full']['classes'][0]['classKey']=t.k; INV['sheet']['full']['preparedSpellKeys']=[t.s]
INV=full('Vela','race:human','class:x',5,[8,14,14,15,12,10],skills=['skill:arcana','skill:investigation'],weaponKeys=['equipment:dagger'])
t=Table('A09-inventora',chars=(INV,LOCK,DRU),before=before); t.start(3); t.to('Vela')
o=t.opt('Vela')['options']; print([(s.get('spell',s)).get('key') for s in o.get('spells',[])]); print(t.c)
