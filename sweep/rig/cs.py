from a09 import *
t=go('contra',[MK('mage')]); t(t.M,'MoveCombatant',combatantId=t.id('Mago'),col=12,row=9); t.to('Vela'); print(t.tcast('Vela','haste',3,['Musgo'])[0]) if 0 else print(t.tcast('Vela','web',2,origin={'col':18,'row':3})[0]); t.to('Mago'); print(t.tcast('Mago','cone-of-cold',5,direction={'dx':-1,'dy':0})[0]); t.logs(2,('Vela',)); print(t.c)
