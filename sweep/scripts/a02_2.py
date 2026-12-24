import mp, copy
from lib import *
P=mp.people(); M=P['mestre']; st=mp.load(); c=st['camps']['um']; C=c['id']; ids=c['chars']
def upd(who,cid,f,name,rev): return P[who]('UpdateCharacter',campaignId=C,characterId=cid,revision=rev,name=name,sheet={'full':f})
def res(t,r): print('##',t,'->',('REFUSED '+short(r,700)) if err(r) else 'OK '+short(brief(r['character']) if 'character' in r else r,420)); return r
G=lambda who,w: getc(P[who],C,ids[w])
# what others read of a sheet
for who in ('mestre','art1'): r=G(who,'maga'); print(who,'reads maga:',short(r,300) if err(r) else (list(r.keys())))
r=P['art1']('ListCharacters',campaignId=C); print('art1 list',short(r,1500))
# S16 stale edit
a=G('maga','maga'); f1=copy.deepcopy(a['sheet']['full']); f2=copy.deepcopy(f1); f1['coins']={'gold':10}; f2['equipment']=[{'name':'Corda','quantity':1}]
r=res('S16 laptop saves coins',upd('maga',ids['maga'],f1,'Sálvia',a['revision'])); res('S16 phone saves older copy',upd('maga',ids['maga'],f2,'Sálvia',a['revision']))
# S3/S4 player refused things
a=G('maga','maga'); f=copy.deepcopy(a['sheet']['full']); 
def tryf(t,who,w,**ch):
    a=G(who,w); f=copy.deepcopy(a['sheet']['full']); 
    for k,v in ch.items(): f[k]=v(f.get(k)) if callable(v) else v
    r=res(t,upd(who,ids[w],f,a['name'],a['revision']))
    if not err(r):
        d=r['character']; iss=[i['message'] for i in derived(d).get('issues',[]) if 'custom_background' not in i.get('field','')]; print('    issues',iss)
        b=copy.deepcopy(a['sheet']['full']); rr=upd(who,ids[w],b,a['name'],d['revision']); 
        if err(rr): print('    could not restore',short(rr,300))
    return r
tryf('S7 druid prepares 7 of 6','druida','druida',preparedSpellKeys=lambda l:l+['spell:goodberry','spell:faerie-fire'])
tryf('S7 druid prepares a circle spell (barkskin) too','druida','druida',preparedSpellKeys=lambda l:l+['spell:barkskin'])
tryf('S3 warlock 5 known','bruxo','bruxo',knownSpellKeys=lambda l:l+['spell:suggestion'])
tryf('S3 warlock learns fireball','bruxo','bruxo',knownSpellKeys=lambda l:l[:3]+['spell:fireball'])
tryf('S3 warlock patron burning-hands','bruxo','bruxo',knownSpellKeys=lambda l:l[:3]+['spell:burning-hands'])
tryf('S5 skill twice/3 skills','maga','maga',skillProficiencyKeys=lambda l:l+['skill:history'])
tryf('S5 skill off list','maga','maga',skillProficiencyKeys=['skill:arcana','skill:stealth'])
tryf('S4 L5 by editing own draft level','maga','maga',classes=[{'classKey':'class:wizard','level':5,'subclassKey':'subclass:evocation'}])
tryf('S4 book with 14 at level 3','maga','maga',knownSpellKeys=lambda l:l+['spell:grease','spell:jump','spell:alarm','spell:invisibility'])
tryf('S4 book with 3 at level 3','maga','maga',knownSpellKeys=lambda l:['spell:mage-armor','spell:shield','spell:sleep'],preparedSpellKeys=['spell:mage-armor'])
tryf('S4 XP 6500 written by the player','maga','maga',experiencePoints=6500)
tryf('S12 player adds +3 armor','art1','art1',itemBonuses=[{'key':'equipment:chain-shirt','bonus':3}])
tryf('S20 INT 18','maga','maga',baseScores=sc(8,14,14,18,12,10))
print(short(P['maga']('GetTableRules',campaignId=C),1200))
print(short(M('GetCampaignOpenChoices',campaignId=C),1200))
