import mp, copy
from mp import key, err, short
AB=['strength','dexterity','constitution','intelligence','wisdom','charisma']
def sc(*a): return dict(zip(AB,a))
def full(race,cls,lv,base,skills=(),sub=None,subrace=None,cantrips=(),known=(),prep=(),bg=None,**kw):
    c={'classKey':cls,'level':lv}
    if sub: c['subclassKey']=sub
    f={'baseScores':sc(*base),'raceKey':race,'classes':[c],'skillProficiencyKeys':['skill:'+s for s in skills],
       'hitPoints':{'method':'HIT_POINTS_METHOD_AVERAGE'},'cantripKeys':['spell:'+s for s in cantrips],
       'knownSpellKeys':['spell:'+s for s in known],'preparedSpellKeys':['spell:'+s for s in prep]}
    if subrace: f['subraceKey']=subrace
    f['customBackground']=bg or {'name':'Andarilho','skillKeys':['skill:survival','skill:medicine'],'equipment':'Uma bolsa com 10 po'}
    f.update(kw); return f
def groups(p,camp,f,**kw):
    r=p('PreviewChoices',campaignId=camp,kind='CHARACTER_KIND_PLAYER',sheet={'full':f},**kw); return r
def fill(p,camp,f,prefer=(),asi=None,verbose=False):
    """Answers the open choices, `prefer` first, as a player would."""
    for _ in range(8):
        r=groups(p,camp,f)
        if err(r): print('PreviewChoices',short(r)); return f
        ch=False; taken=set()
        for g in r.get('groups',[]):
            for c in g['choices']:
                if c['kind']=='CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT':
                    if c.get('missing') and asi: f['extraAbilityBonuses']=asi; ch=True; asi=None
                    continue
                need=c.get('missing',0)
                opts=sorted(c.get('options',[]),key=lambda o:0 if any(x in o['key'] for x in prefer) else 1)
                for o in opts:
                    if need<=0: break
                    if o['key'] in c.get('picked',[]) or o.get('reasonPt') or o.get('needsText') or o['key'] in taken or o['storedKey'] in f.setdefault('featureChoiceKeys',[]): continue
                    if verbose: print('  pick',c['titlePt'],'->',o['namePt'])
                    taken.add(o['key']); f['featureChoiceKeys'].append(o['storedKey']); need-=1; ch=True
        if not ch: return f
    return f
def create(p,camp,name,f,**kw):
    return p('CreateCharacter',campaignId=camp,kind=kw.pop('kind','CHARACTER_KIND_PLAYER'),name=name,sheet={'full':f},idempotencyKey=key(),**kw)
def getc(p,camp,cid): 
    r=p('GetCharacter',campaignId=camp,characterId=cid); return r if err(r) else r['character']
def derived(c): return c.get('derived') or c.get('derivedSheet') or {}
def brief(c):
    if err(c): return short(c)
    d=derived(c); f=c.get('sheet',{}).get('full',{})
    ab={a.get('namePt',a.get('ability'))[:14]:a.get('score') for a in d.get('abilities',[])}
    return dict(name=c['name'],st=c['state'][16:],rev=c.get('revision'),lvl=d.get('totalLevel'),pb=d.get('proficiencyBonus'),hp=d.get('hitPointsMax'),ac=d.get('armorClass'),acd=d.get('armorClassDescription'),ab=ab,
      slots=[(s.get('level'),s.get('slots',s.get('total',s.get('count')))) for s in d.get('spellSlots',[])],pact=d.get('pactMagic'),casting=[{k:v for k,v in s.items() if k not in('spells',)} for s in d.get('spellcasting',[])],
      issues=[i.get('messagePt',i) for i in d.get('issues',[])],hints=[h.get('textPt',h) for h in d.get('hints',[])],xp=f.get('experiencePoints'))
