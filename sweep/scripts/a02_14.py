from base import *
P_=P['tarde']; r=P_('ListCharacters',campaignId=C); me=[x for x in r['characters'] if x['name']=='Sem Escola'][0]['id']; ids['tarde']=me; mp.save(st)
print(short(M('AwardXP',campaignId=C,mode='XP_AWARD_MODE_MANUAL',reason='Reforço',amount=2700,characterIds=[me],idempotencyKey=key()),120))
o=P_('GetLevelUpOptions',campaignId=C,characterId=me,classKey='class:wizard'); o=o.get('options',o); print({k:(v if k!='classChoices' else '..') for k,v in o.items()} if not err(o) else short(o,400))
from lib import full, fill, create
def mk(name,f,pref=()):
    fill(M,C,f,pref); r=create(M,C,name,f)
    if err(r): return print(name,short(r,500))
    ch=r['character']; d=derived(ch); print(name,ch['state'][16:],'issues',[i['message'] for i in d.get('issues',[]) if 'antecedente' not in i['message']],'hints',[h['text'][:90] for h in d.get('hints',[])]); return ch['id']
mk('Sem Arquétipo',full('race:human',c['class'],3,(8,14,14,15,12,10),('arcana','investigation'),cantrips=('fire-bolt','mending'),prep=('cure-wounds','faerie-fire','grease','identify')))
mk('Couraça',full('race:dwarf','class:druid',3,(10,13,14,8,15,12),('nature','perception'),sub='subclass:land',subrace='subrace:hill-dwarf',cantrips=('produce-flame','shillelagh'),prep=('cure-wounds','healing-word','entangle','moonbeam','heat-metal','goodberry'),armorKey='equipment:breastplate',shield=True))
