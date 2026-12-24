import sys; sys.argv=['x','um']
from base import *
import copy
f=copy.deepcopy(G('druida','druida')['sheet']['full'])
f.update(armorKey='equipment:breastplate'); f.pop('knownIssues',None)
r=P['druida']('PreviewCharacter',campaignId=C,kind='CHARACTER_KIND_PLAYER',sheet={'full':f}); d=r.get('derived',r); print('couraça',d.get('armorClass'),d.get('armorClassDescription'),[i['message'] for i in d.get('issues',[])],[h['text'] for h in d.get('hints',[])])
g=copy.deepcopy(G('druida','druida')['sheet']['full']); print('featureChoiceKeys',g.get('featureChoiceKeys'),'cantrips',g['cantripKeys'])
r=P['druida']('PreviewChoices',campaignId=C,kind='CHARACTER_KIND_PLAYER',sheet={'full':g}); 
for G_ in r.get('groups',[]):
    for c_ in G_['choices']:
        for o in c_.get('options',[]):
            if o['key'].endswith('shillelagh') or o['key'].endswith('produce-flame'): print(c_['titlePt'],o['namePt'],o.get('reasonPt'))
# amulet
x=G('mestre','druida'); print('amulet', [m for m in x['sheet']['full']['magicItems'] if 'health' in m['key']], {a['namePt']:a['score'] for a in derived(x)['abilities']}['Constituição'], derived(x)['hitPointsMax'])
print('unattuned staff charge',short(P['druida']('SpendCharges',campaignId=C,characterId=ids['druida'],entryId='m6',amount=1,idempotencyKey=key()),200))
print('attuned?',[(m['id'],m.get('attuned')) for m in x['sheet']['full']['magicItems']])
