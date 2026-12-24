import json,sys,os
p=os.path.join(os.path.dirname(__file__),'..','findings.json'); L=json.load(open(p))
for f in json.load(sys.stdin):
    n=sum(x['area']==f['area'] for x in L)+1; f={'id':f"p4-{f['area']}-{n}",**f}; f.setdefault('by_hand','none'); f.setdefault('sure','yes'); L.append(f); print(f['id'],f['title'])
json.dump(L,open(p,'w'),ensure_ascii=False,indent=1)
