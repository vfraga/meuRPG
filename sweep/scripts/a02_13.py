from base import *
from lib import full, fill, create
P_=P['tarde']; ck,sk=c['class'],c['sub']
def mk(name,f,pref=()):
    fill(P_,C,f,pref); r=create(P_,C,name,f)
    if err(r): return print(name,short(r,500)) or None
    ch=r['character']; d=derived(ch); print(name,ch['state'][16:],'issues',[i['message'] for i in d.get('issues',[]) if 'antecedente' not in i['message']],'hints',[h['text'][:90] for h in d.get('hints',[])]); return ch['id']
bg={'name':'Andarilho','skillKeys':['skill:survival','skill:medicine'],'equipment':'10 po'}
a=mk('Sem Escola',full('race:elf','class:wizard',3,(8,14,14,15,12,10),('arcana','investigation'),subrace='subrace:high-elf',cantrips=('fire-bolt','mage-hand','light'),known=('mage-armor','magic-missile','shield'),prep=('mage-armor','magic-missile','shield')))
b=mk('Sem Arquétipo',full('race:human',ck,3,(8,14,14,15,12,10),('arcana','investigation'),cantrips=('fire-bolt','mending'),prep=('cure-wounds','faerie-fire','grease','identify')))
d=mk('Couraça',full('race:dwarf','class:druid',3,(10,13,14,8,15,12),('nature','perception'),sub='subclass:land',subrace='subrace:hill-dwarf',cantrips=('produce-flame','shillelagh'),prep=('cure-wounds','healing-word','entangle','moonbeam','heat-metal','goodberry'),armorKey='equipment:breastplate',shield=True))
r=M('GetCampaignOpenChoices',campaignId=C); print('open choices',short(r,1500))
for i,n in ((a,'escola'),(b,'arq')):
    x=P_('GetCharacter',campaignId=C,characterId=i)['character']; f=x['sheet']['full']; print(n,f['classes'],'known',len(f.get('knownSpellKeys',[])))
