from table import *
t = load('t'); c = lambda *a, **k: tr(t.cast, *a, **k)
LE='play.v1.LastingEffectService'
def eff(k): print('  effects of',k,[(x['sourceNamePt'],x.get('conditionKeys') or [m['kind'][21:] for m in x.get('modifiers',[])]) for x in t.cb(k).get('effects',[])], t.cb(k).get('conditions'))
t.fight([('ogre','Og',(8,8)),('bandit','Ba',(6,12))], first=['W','D','K','B','Og','Ba'], pos={'W':(4,8),'D':(4,10),'K':(2,6),'B':(3,12)})
r=c('W','web',lvl=2,at=(8,8))
def turn(face):
    t.nt('Og') if t.cur()!='Og' else 0
for i in range(3):
    t.to('B') if False else 0
    while True:   # to the ogre's turn with a typed 2
        w=[x for x in t.windows() if 'effectSave' in x]
        for x in w: t.answer(x)
        t.settle()
        if t.cur()=='Og': break
        t.endturn()
    eff('Og')
    if i<2: t.endturn()
o=t.opts('Og'); print('effectNotes', short(o.get('effectNotes'),1500)); print(json.dumps(t.cb('Og').get('effects'),ensure_ascii=False)[:2500])
