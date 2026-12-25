exec(open('a15_14.py').read().split("print('ids'")[0])
x=a(); print(short(P['art1']('EndInfusion',campaignId=C,characterId=ids['art1'],infusionId=x[0]['id'],revision=G('art1','art1')['revision']),80))
sa=lambda: [(s.get('spellAttackBonus'),s.get('attackBonus')) for s in derived(G('art1','art1')).get('spellcasting',[])]
print('before',sa()); print('focus+attune in the rest window',inf('foco-afinado',objectNamePt='Luneta de latão',attuneNow=True)); show('focus'); print('after',sa())
print('armor',inf('defesa-reforcada',itemKey='equipment:chain-shirt')); show('armor')
f=G('mestre','art1'); r=M('SetEquipped',campaignId=C,characterId=ids['art1'],key='equipment:chain-shirt',equipped=False); show('armor stowed'); M('SetEquipped',campaignId=C,characterId=ids['art1'],key='equipment:chain-shirt',equipped=True); show('worn again')
