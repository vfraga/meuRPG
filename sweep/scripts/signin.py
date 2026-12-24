import mp
from concurrent.futures import ThreadPoolExecutor as T
names={'mestre':1,'art1':2,'art2':3,'druida':4,'bruxo':5,'maga':6,'tarde':7}
with T(3) as ex: ck=dict(zip(names,ex.map(lambda i:mp.signin(f'devidp-mesa-{i}'),names.values())))
st=mp.load(); st['cookies']=ck; mp.save(st); print({k:list(v) for k,v in ck.items()})
