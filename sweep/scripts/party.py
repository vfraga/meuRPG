"""Makes a campaign with a party of five and leaves the ids in the state folder."""
from lib import *
SC=lambda *a: dict(zip(['strength','dexterity','constitution','intelligence','wisdom','charisma'],a))
PARTY=[
 dict(name='Sálvia',raceKey='race:elf',subraceKey='subrace:high-elf',cls='class:wizard',sub='subclass:evocation',lv=5,sc=SC(8,14,14,15,12,10),skills=['skill:arcana','skill:investigation'],weapons=['equipment:dagger'],can=['spell:fire-bolt','spell:ray-of-frost','spell:light','spell:mage-hand'],sp=['spell:magic-missile','spell:shield','spell:burning-hands','spell:misty-step','spell:web','spell:fireball','spell:fly','spell:sleep']),
 dict(name='Urze',raceKey='race:human',cls='class:druid',sub='subclass:land',lv=4,sc=SC(10,13,14,10,15,12),skills=['skill:perception','skill:nature'],armor='equipment:leather-armor',weapons=['equipment:quarterstaff'],can=['spell:produce-flame','spell:shillelagh','spell:guidance'],sp=['spell:cure-wounds','spell:entangle','spell:moonbeam','spell:faerie-fire','spell:thunderwave']),
 dict(name='Breu',raceKey='race:tiefling',cls='class:warlock',sub='subclass:fiend',lv=5,sc=SC(8,14,14,12,10,15),skills=['skill:deception','skill:arcana'],armor='equipment:leather-armor',weapons=['equipment:crossbow-light','equipment:dagger'],can=['spell:eldritch-blast','spell:minor-illusion','spell:chill-touch'],sp=['spell:hellish-rebuke','spell:hold-person','spell:misty-step','spell:fly','spell:invisibility','spell:charm-person']),
 dict(name='Rocha',raceKey='race:half-orc',cls='class:fighter',sub='subclass:champion',lv=4,sc=SC(15,13,14,8,12,10),skills=['skill:athletics','skill:survival'],armor='equipment:chain-mail',shield=True,weapons=['equipment:longsword','equipment:javelin'],can=[],sp=[]),
 dict(name='Pavio',raceKey='race:dwarf',subraceKey='subrace:hill-dwarf',cls='class:cleric',sub='subclass:life',lv=3,sc=SC(14,10,14,8,15,12),skills=['skill:medicine','skill:religion'],armor='equipment:chain-mail',shield=True,weapons=['equipment:warhammer'],can=['spell:sacred-flame','spell:guidance','spell:light'],sp=['spell:bless','spell:cure-wounds','spell:healing-word','spell:guiding-bolt','spell:spiritual-weapon']),
]
def sheet(c):
    s=dict(baseScores=c['sc'],raceKey=c['raceKey'],classes=[dict(classKey=c['cls'],level=c['lv'],subclassKey=c['sub'])],customBackground=dict(name='Aventureiro',skillKeys=['skill:insight','skill:animal-handling']),skillProficiencyKeys=c['skills'],hitPoints=dict(method='HIT_POINTS_METHOD_AVERAGE'),weaponKeys=c['weapons'],cantripKeys=c['can'],knownSpellKeys=c['sp'],preparedSpellKeys=c['sp'],featureChoiceKeys=[],extraAbilityBonuses={},coins=dict(gp=50))
    for a,b in (('subraceKey','subraceKey'),('armor','armorKey'),('shield','shield')):
        if c.get(a): s[b]=c[a]
    return s
def choose(p,s):
    for _ in range(12):
        g=p('PreviewChoices',quiet=True,kind='CHARACTER_KIND_PLAYER',sheet=dict(full=s)).get('groups',[]); n=len(s['featureChoiceKeys']); x=dict(s['extraAbilityBonuses']); taken=set()
        for gr in g:
            for ch in gr.get('choices',[]):
                need=ch.get('missing',0)
                if ch['kind'].endswith('ABILITY_SCORE_IMPROVEMENT'):
                    order=sorted(s['baseScores'],key=lambda a:s['baseScores'][a])
                    for a in order:
                        while need>0 and s['baseScores'][a]>8: s['baseScores'][a]-=1; s['extraAbilityBonuses'][a]=s['extraAbilityBonuses'].get(a,0)+1; need-=1
                    continue
                for o in ch.get('options',[]):
                    if need<=0: break
                    if o['key'] in ch.get('picked',[]) or o.get('storedKey') in s['featureChoiceKeys'] or o['key'] in taken or o.get('reasonPt') or o.get('needsText'): continue
                    if o['key'].startswith(('language:','proficiency:')): taken.add(o['key'])
                    s['featureChoiceKeys'].append(o['storedKey']); need-=1
        if len(s['featureChoiceKeys'])==n and x==s['extraAbilityBonuses']: return
def people():
    return [P('M','devidp-mesa-1')]+[P(f'J{i}',f'devidp-mesa-{i+1}') for i in range(1,6)]
def make(name,state):
    ps=people(); M=ps[0]
    camp=M.k('CreateCampaign',name=name,xpMode='XP_MODE_ENEMIES')['campaign']['id']
    for p in ps: p.camp=camp
    ids=[]
    for p,c in zip(ps[1:],PARTY):
        tok=M('CreateInvite',quiet=True,maxUses=1,expiresIn='3600s')['token']; p('AcceptInvite',quiet=True,token=tok)
        s=sheet(c); choose(p,s)
        ids.append(p.k('CreateCharacter',kind='CHARACTER_KIND_PLAYER',name=c['name'],sheet=dict(full=s))['character']['id'])
        try: M('ApproveCharacter',quiet=True,characterId=ids[-1])
        except Err: pass
    st=dict(camp=camp,pcs=ids); save(st,state); return ps,st
def table(state):
    st=load(state); ps=people()
    for p in ps: p.camp=st['camp']; p.enc=st.get('enc')
    return ps,st
def makemap(M,name,cols=20,rows=14,walls=(),fog=True,light='LIGHT_LEVEL_BRIGHT',reveal=True):
    img=upload(M,png(cols,rows,walls=walls))[1]['id']
    m=M.k('CreateMap',name=name,imageId=img)['map']['id']
    if reveal: M('SetMapRevealed',mapId=m,revealed=True)
    M('SetMapGrid',mapId=m,columns=cols)
    if walls: M('PaintMapCells',mapId=m,layer='MAP_LAYER_WALL',value=1,squares=[dict(col=c,row=r) for c,r in walls])
    M('SetMapFog',mapId=m,fogEnabled=fog,baseLight=light)
    return m
def place(M,m,cid,c,r,cols=20,rows=14,show=False):
    M('PlaceMapToken',mapId=m,characterId=cid,xBp=bp(c,cols),yBp=bp(r,rows))
    if show: M('SetMapTokenHidden',mapId=m,characterId=cid,hidden=False)
if __name__=='__main__':
    ps,st=make(sys.argv[1],sys.argv[2]); print(st)
