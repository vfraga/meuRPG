import mp, copy
from lib import *
P=mp.people(); st=mp.load(); c=st['camps']['um']; C=c['id']; ck,sk=c['class'],c['sub']
def prev(who,f,**kw):
    r=P[who]('PreviewCharacter',campaignId=C,kind='CHARACTER_KIND_PLAYER',sheet={'full':f},**kw)
    return r if err(r) else r.get('derived') or r
def show(t,d,keys=('hitPointsMax','armorClass','armorClassDescription','speedWalkFt','preparedSpellsCounted','proficiencyBonus')):
    if err(d): print('##',t,'ERR',short(d,500)); return d
    print('##',t,{k:d.get(k) for k in keys}); 
    iss=[i['message'] for i in d.get('issues',[]) if 'custom_background' not in i.get('field','')]
    if iss: print('   issues',iss)
    h=[x['text'] for x in d.get('hints',[])]; print('   hints',h)
    return d
def atk(d): print('   attacks',[(a.get('namePt'),a.get('attackBonus',a.get('toHit')),a.get('damageDice',a.get('damage'))) for a in d.get('attacks',[])])
me={w:P[w]('GetCharacter',campaignId=C,characterId=i)['character'] for w,i in c['chars'].items()}
F=lambda w: copy.deepcopy(me[w]['sheet']['full'])
d=prev('maga',F('maga')); print(list(d.keys())); print(short(d.get('attacks'),900)); print(short(d.get('skills',[])[:3],500)); print(short(d.get('gear'),700))
# 4 wizard 5
f=F('maga'); f['classes'][0]['level']=5; show('S4 wizard L5, no ASI',prev('maga',f))
f['extraAbilityBonuses']={'intelligence':2}; x=prev('maga',f); show('S4 wizard L5 +2 INT',x); print(x.get('spellSlots'),x.get('spellcasting'))
f2=copy.deepcopy(f); f2['baseScores']['intelligence']=20; show('S4 INT 20+1+2',prev('maga',f2)); 
f2=copy.deepcopy(f); f2['knownSpellKeys']+=['spell:cure-wounds','spell:wall-of-fire']; show('S4 cure wounds, wall of fire on wizard 5',prev('maga',f2))
# 6 CON
f=F('maga'); f['classes'][0]['level']=4; a=prev('maga',f); f['extraAbilityBonuses']={'constitution':2}; b=prev('maga',f); print('S6 CON 14->16 L4:',a['hitPointsMax'],b['hitPointsMax'])
# 5 duplicate skill
f=F('maga'); f['customBackground']['skillKeys']=['skill:arcana','skill:history']; show('S5 bg gives Arcana that class picked',prev('maga',f))
# 10 armor
f=F('art1'); f['weaponKeys']=['equipment:mace']; x=show('S10 chain shirt+shield',prev('art1',f)); atk(x)
f['shield']=False; show('S10 no shield',prev('art1',f)); f['armorKey']='equipment:plate-armor'; x=show('S10 plate, no prof, STR 9',prev('art1',f)); atk(x)
# 11
f=F('druida'); f['weaponKeys']=['equipment:longsword','equipment:dagger','equipment:scimitar']; x=show('S11',prev('druida',f)); atk(x)
f['armorKey']='equipment:breastplate'; show('S11 druid in metal',prev('druida',f))
# 21 mountain dwarf not SRD ; dwarven toughness at 4
f=F('druida'); f['classes'][0]['level']=4; f['extraAbilityBonuses']={'wisdom':2}; show('S21 druid 4',prev('druida',f))
# 22 quarterstaff
f=F('druida'); f['shield']=False; f['weaponKeys']=['equipment:quarterstaff']; x=prev('druida',f); print('S22 one staff no shield',short(x['attacks'][0],700)); f['shield']=True; x=prev('druida',f); print('S22 with shield',short(x['attacks'][0],700))
# 23 warlock
x=prev('bruxo',F('bruxo')); print('S23 L3',short([a for a in x.get('spells',[]) if 'eldritch' in a.get('key',a.get('spellKey',''))],900))
f=F('bruxo'); f['classes'][0]['level']=5; f['extraAbilityBonuses']={'charisma':2}; x=show('S23 L5',prev('bruxo',f)); print(short([a for a in x.get('spells',[]) if 'eldritch' in a.get('key',a.get('spellKey',''))],900), x.get('pactMagic'))
# 14 amulet
f=F('maga'); f['classes'][0]['level']=5; f['magicItems']=[{'key':'item:amulet-of-health'}]; x=show('S14 amulet unattuned',prev('maga',f)); f['itemAbilityScores']={'constitution':19}; x=show('S14 amulet + valor com item 19',prev('maga',f))
