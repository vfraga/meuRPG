from table import *
t = load()
t.fight([('goblin','Gob1',(8,4)),('skeleton','Esq',(5,6)),('hobgoblin','Hob',(3,3)),('ogre','Ogro',(8,8))])
at = lambda k,s,tg,f=15,**kw: tr(t.hit,k,tg,f,'spell:'+s,**kw)
def full(k,s,tg,f=15,who='WB',**kw):
    r = at(k,s,tg,f,**kw)
    if r: 
        d=[x for x in t.dmg()]
        show(t, f'{k} {s} -> {tg} d20 {f}', who, 2); st(t); 
    return r
full('W','ray-of-frost','Gob1'); 
print('speed', t.cb('Gob1').get('speedFt'))
print(short(tr(t.cast,'W','acid-splash',['Gob1','Esq'])))
t.to('K'); print('K opts', [(a['attack']['key'],a['attack'].get('damage'),a.get('attacksLeft'),a.get('enabled'),a.get('reason')) for a in t.opts('K','K')['options']['attacks']])
r=full('K','eldritch-blast','Esq',who='KB'); print(short({k:v for k,v in r.items() if k!='encounter'},900))
full('K','eldritch-blast','Ogro',who='KB')
at('K','eldritch-blast','Ogro')
t.to('D'); print(short(tr(t.cast,'D','poison-spray',['Esq']))); 
print(short(tr(t.cast,'D','shillelagh',['D']),900)); print([(a['attack']['key'],a['attack'].get('attackBonus'),a['attack'].get('damage')) for a in t.opts('D','D')['options']['attacks']])
st(t)
