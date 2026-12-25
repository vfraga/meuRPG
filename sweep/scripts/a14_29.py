from fight import *
evidence('A14-two-edit-one-sheet')
f=F('b'); M,J=f.M,f.J; S=J[0]; pid=f.st['pcs'][0]
a=M('GetCharacter',quiet=True,characterId=pid)['character']; b=S('GetCharacter',quiet=True,characterId=pid)['character']; say('revisions',a['revision'],b['revision'],'coins',a['sheet']['full'].get('coins'))
a['sheet']['full']['coins']={'gold':80}; b['sheet']['full']['coins']={'gold':45}
up=lambda p,c:R(p.t('UpdateCharacter',_k=False,characterId=pid,revision=c['revision'],name=c['name'],sheet=c['sheet']))
say('master +30',up(M,a)); say('player -5 from the old page',up(S,b)); say('now',S('GetCharacter',quiet=True,characterId=pid)['character']['sheet']['full'].get('coins'))
