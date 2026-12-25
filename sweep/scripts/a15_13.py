from base import *
F='feature:class-engenhoqueiro-cb6ab6--'
def show(t): 
    r=P['art1']('ListCharacterInfusions',campaignId=C,characterId=ids['art1']); d=derived(G('art1','art1')); print(t,'| active',[(a.get('infusionNamePt') or a.get('namePt') or a.get('infusionKey'),a.get('itemKey') or a.get('objectNamePt'),{k:v for k,v in a.items() if k in('valid','attuned','reasonPt','state')}) for a in r.get('active',[])],'AC',d['armorClass'],[(a['namePt'],a['attackBonus'],a['damage']) for a in d['attacks'][:3]])
def inf(k,who='art1',**z): 
    r=P[who]('InfuseItem',campaignId=C,characterId=ids['art1'],holderCharacterId=ids['art1'],infusionKey=F+k+'@mesa',idempotencyKey=z.pop('kk',None) or key(),revision=G('art1','art1')['revision'],**z); return short(r,260) if err(r) else 'ok ended '+str([x.get('namePt') for x in r.get('ended',[])] if isinstance(r.get('ended'),list) else r.get('ended'))
show('start'); T=P['art1']('ListInfusionTargets',campaignId=C,characterId=ids['art1'],holderCharacterId=ids['art1'],infusionKey=F+'defesa-reforcada@mesa'); print(short(T,700))
k=key(); print('shield',inf('defesa-reforcada',itemKey='equipment:shield',kk=k)); print('same key',inf('defesa-reforcada',itemKey='equipment:shield',kk=k)); show('1')
print('weapon',inf('arma-agucada',itemKey='equipment:mace')); show('2')
print('third, limit 2',inf('defesa-reforcada',itemKey='equipment:chain-shirt')); show('3')
print("druid's shield",short(P['art1']('InfuseItem',campaignId=C,characterId=ids['art1'],holderCharacterId=ids['druida'],infusionKey=F+'defesa-reforcada@mesa',itemKey='equipment:shield',idempotencyKey=key(),revision=G('art1','art1')['revision']),260))
print('focus attune now',inf('foco-afinado',objectNamePt='Luneta de latão',attuneNow=True)); show('4')
print('other player',inf('arma-agucada',who='maga',itemKey='equipment:mace'))
