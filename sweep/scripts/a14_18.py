from fight import *
evidence('A14-gifts-and-sheet')
f=F('b'); M,J=f.M,f.J; S=J[0]; pid=f.st['pcs'][0]
say('### S21'); c=M('GetCharacter',quiet=True,characterId=pid)['character']; full=c['sheet']['full']; full.setdefault('coins',{})['gold']=50; full['equipment']=(full.get('equipment') or [])+['Corda de cânhamo (15 m)'] if isinstance(full.get('equipment'),list) else full.get('equipment')
say('master gives 50 PO',R(M.t('UpdateCharacter',_k=False,characterId=pid,revision=c['revision'],name=c['name'],sheet=c['sheet'])))
say('J1 sheet',S('GetCharacter',quiet=True,characterId=pid)['character']['sheet']['full'].get('coins')); say('J2 asks for the sheet',{k:str(v)[:200] for k,v in J[1].t('GetCharacter',_k=False,characterId=pid).items()})
say('inspiration',R(M.t('GrantFavor',characterId=pid))); 
for p in (M,S,J[1]): say(p.name,p.t('GetFavor',_k=False,characterId=pid))
say('restore a slot spent by mistake',R(M.t('AdjustCharacterVitals',characterId=pid,expectedRevision=[v for v in M('GetLiveSession',quiet=True)['vitals'] if v['name']=='Sálvia'][0]['revision'],spellSlotsUsed=[dict(level=2,used=0)])))
