from mesa import *
T=Table('/tmp/x.txt',sentinel=True); print(T.spk,T.crk,T.char)
T.fight([('goblin',1,'Goblin')],{'Faisca':(5,5),'Goblin':(12,5)},{'Faisca':20,'Goblin':10,'Pena':5,'Rebite':3,'Musgo':2,'Cinza':1}); T.opts('Faisca','Faisca')
