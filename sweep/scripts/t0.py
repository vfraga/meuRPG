from mesa import *
T=Table("/root/p6/sweep/evidence/t0.txt",guard=True)
e=T.fight([('goblin',3,'Goblin'),('ogre',1,'Ogro')],{'Faisca':(5,5),'Rebite':(6,5),'Musgo':(4,8),'Cinza':(4,10),'Pena':(5,9),'Goblin 1':(7,5),'Goblin 2':(7,6),'Goblin 3':(16,9),'Ogro':(12,10)},
 {'Faisca':18,'Rebite':15,'Musgo':13,'Cinza':11,'Pena':9})
T.show()
for n in ['Faisca','Rebite','Musgo','Cinza','Pena']: T.opts(n,n)
print(json.dumps(T.opts('Mestre','Goblin 1')['options'],ensure_ascii=False)[:1500])
T.close()
