import mp, copy
from lib import *
P=mp.people(); M=P['mestre']; st=mp.load(); c=st['camps']['um']; C=c['id']; ids=c['chars']
G=lambda who,w: getc(P[who],C,ids[w])
def upd(who,w,name=None,**ch):
    a=G(who,w); f=copy.deepcopy(a['sheet']['full'])
    for k,v in ch.items(): f[k]=v(f.get(k)) if callable(v) else v
    return a,P[who]('UpdateCharacter',campaignId=C,characterId=ids[w],revision=a['revision'],name=name or a['name'],sheet={'full':f})
def back(who,w,a): 
    x=G(who,w); r=P[who]('UpdateCharacter',campaignId=C,characterId=ids[w],revision=x['revision'],name=a['name'],sheet=a['sheet']); 
    if err(r): print('restore?',short(r,300))
iss=lambda d:[i['message'] for i in derived(d).get('issues',[]) if 'custom_background' not in i.get('field','')]
print('## short book: 3 spells of 10, 1 cantrip of 3')
a,r=upd('maga','maga',knownSpellKeys=['spell:mage-armor','spell:shield','spell:sleep'],preparedSpellKeys=['spell:mage-armor'],cantripKeys=['spell:light'])
print(short(r,300) if err(r) else iss(r['character'])); print('open',short(M('GetCampaignOpenChoices',campaignId=C),900)); print('list open',[ (x['name'],x.get('openChoices')) for x in M('ListCharacters',campaignId=C)['characters']]); back('maga','maga',a)
print('## druid no circle spell doubled'); 
print('## L5 all together'); a,r=upd('maga','maga',classes=[{'classKey':'class:wizard','level':5,'subclassKey':'subclass:evocation'}],extraAbilityBonuses={'intelligence':2})
print(short(r,300) if err(r) else (brief(r['character'])['hp'],iss(r['character']))); print('list open',[ (x['name'],x.get('openChoices')) for x in M('ListCharacters',campaignId=C)['characters']]); print(short(M('GetCampaignOpenChoices',campaignId=C),900)); back('maga','maga',a)
print('## magic items'); a,r=upd('druida','druida',magicItems=[{'key':'item:'+k} for k in ('cloak-of-protection','ring-of-protection','wand-of-the-war-mage-1','amulet-of-health','potion-of-healing-common','staff-of-the-woodlands')])
print(short(r,600) if err(r) else '')
d=G('druida','druida'); f=d['sheet']['full']; print([(m['key'],m.get('requiresAttunement'),m.get('restrictionPt'),m.get('restriction'),m.get('id','')[:8]) for m in f.get('magicItems',[])]); 
it={m['key'][5:]:m['id'] for m in f.get('magicItems',[])}
def att(who,k,on=True,w='druida'):
    x=G(who,w); r=P[who]('SetAttunement',campaignId=C,characterId=ids[w],entryId=it[k],attuned=on,revision=x['revision'])
    print('  attune',who,k,on,'->',short(r,400) if err(r) else ('AC',derived(r['character']).get('armorClass'),'saves',[s.get('bonus',0) for s in derived(r['character'])['savingThrows']],'mods',short(derived(r['character']).get('itemModifiers'),300)))
att('druida','cloak-of-protection'); att('mestre','cloak-of-protection'); att('mestre','ring-of-protection'); att('mestre','wand-of-the-war-mage-1'); att('mestre','amulet-of-health'); att('mestre','wand-of-the-war-mage-1',False); att('mestre','amulet-of-health')
x=G('druida','druida'); print('CON with amulet',brief(x)['ab'],brief(x)['hp'])
