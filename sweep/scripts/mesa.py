"""A table over the public API: one master, five players (two artificers of our own content, a druid, a warlock, a wizard).
Every call is written, with labels in the place of ids, to a transcript. No cookie, invite or link is ever written."""
import json, re, html, uuid, urllib.request, urllib.parse, urllib.error, http.client, zlib, struct, sys, time, threading
BASE='http://localhost:8080'
C,N=28,20
class NoR(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*a,**k): return None
op=urllib.request.build_opener(NoR)
def raw(method,url,data=None,headers={}):
    try: r=op.open(urllib.request.Request(url,data=data,headers=headers,method=method))
    except urllib.error.HTTPError as e: r=e
    return r.status if hasattr(r,'status') else r.code, r.headers, r.read()
def ck(h,name):
    for v in h.get_all('Set-Cookie') or []:
        if v.startswith(name+'='): return v.split(';')[0]
import os
JAR=os.path.expanduser('~/play-6-notes/jar.json')   # outside the repository
def signin(sub):
    d=json.load(open(JAR)) if os.path.exists(JAR) else {}
    if sub not in d:
        d[sub]=signin0(sub); json.dump(d,open(JAR,'w'))
    return d[sub]
def signin0(sub):
    s,h,_=raw('GET',BASE+'/auth/login?return_to=/'); login=ck(h,'__Host-meurpg_login'); at=h['Location']
    s,h,b=raw('GET',at); b=b.decode()
    act=html.unescape(re.search(r'<form method="post" action="([^"]*)"',b).group(1))
    form={'user':sub}
    for k,v in re.findall(r'<input type="hidden" name="([^"]*)" value="([^"]*)">',b): form[k]=html.unescape(v)
    s,h,_=raw('POST',urllib.parse.urljoin(at,act),urllib.parse.urlencode(form).encode(),{'Content-Type':'application/x-www-form-urlencoded'})
    s,h,_=raw('GET',h['Location'],None,{'Cookie':login})
    return ck(h,'__Host-meurpg_session')
class Err(Exception):
    def __init__(s,code,msg,detail): s.code,s.msg,s.detail=code,msg,detail; super().__init__(f'{code}: {msg} {json.dumps(detail,ensure_ascii=False)[:600]}')
SVC={}
for svc,ms in {'play.v1.CombatService':'StartEncounter GetStartRoster GetEncounter SubmitInitiative SetInitiativeOrder BeginCombat EndTurn MoveCombatant GetMoveOptions SpendMovement StandUp OfferOpportunity WithdrawOpportunity SetCombatantSide SetCombatantCover SetCombatantHidden AddCombatants AddMonsters RemoveCombatant EndEncounter GetTurnOptions RollAttack RollDamage ApplyPendingDamage DiscardPendingDamage TakeAction AdjustCombatantHitPoints UndoLastAction CastSpell PreviewSpellArea UseReaction DeclineReaction DeclineOpportunity SkipOpportunity RollDeathSave ConfirmDeath SetCombatantConditions EndConcentration AnswerReaction MarkReactionRolling ResolveConcentrationSave AskConcentrationSave ListCombatLog SetMonsterReactionMode UseCreatureAction RequestRollMode ResolveHiddenReveal UseHitRider EndCombatEffect MoveSpellZone EndSpellZone',
 'play.v1.ContestService':'GetContestState StartContest RespondContest ResolveShove CloseContest ReleaseGrapple Hide ResolveHide RevealHider Help ClearHelp SetSurprised GetSurpriseSuggestion',
 'play.v1.ReadyService':'ReadyAction FireReadied CancelReadied','play.v1.FeatureService':'UseFeature',
 'play.v1.CastingService':'CastOutsideCombat','play.v1.ResourceService':'TakeRest GiveBardicInspiration AnswerHeldRoll ListHeldRolls AnswerLucky',
 'play.v1.PlayService':'StartGameSession EndGameSession GetLiveSession AdjustCharacterVitals SetCurrentMap FireTrap ListTrapDamages ApplyTrapDamage CastSummon AssumeWildShape',
 'campaigns.v1.CampaignService':'CreateCampaign CreateInvite AcceptInvite GetTableRules SetTableRules SetCampaignDiceMode',
 'characters.v1.CharacterService':'CreateCharacter PreviewChoices GetCharacter CreateNpcFromCreature SetPreparedSpells ListCharacters ApproveCharacter',
 'maps.v1.MapService':'CreateMapPoint CreateMap SetMapRevealed SetMapGrid PaintMapCells PlaceMapToken SetMapTokenHidden SetMapFog',
 'rules.v1.TableContentService':'CreateTableEntry','rules.v1.ContentService':'ListTrapPresets ListCreatures ListSpells'}.items():
    for m in ms.split(): SVC[m]=svc
NOKEY=set('ListTrapPresets GetStartRoster GetEncounter GetMoveOptions GetTurnOptions ListCombatLog PreviewSpellArea GetContestState GetSurpriseSuggestion ListHeldRolls GetLiveSession ListTrapDamages GetTableRules SetTableRules SetCampaignDiceMode PreviewChoices GetCharacter ListCharacters SetMapRevealed SetMapGrid PaintMapCells PlaceMapToken SetMapTokenHidden SetMapFog CreateInvite AcceptInvite SetCurrentMap ListCreatures ListSpells MarkReactionRolling EndGameSession SetPreparedSpells ApproveCharacter'.split())
class Person:
    def __init__(s,name,sub): s.name=name; s.cookie=signin(sub); s.t=None
    def call(s,m,**b):
        if m not in NOKEY and 'idempotencyKey' not in b: b['idempotencyKey']=str(uuid.uuid4())
        st,h,d=raw('POST',f'{BASE}/meurpg.{SVC[m]}/{m}',json.dumps(b).encode(),{'Content-Type':'application/json','Connect-Protocol-Version':'1','Cookie':s.cookie})
        try: d=json.loads(d)
        except Exception: d={'raw':d[:300].decode('utf8','replace')}
        if s.t: s.t.note(s,m,b,st,d)
        if st!=200:
            raise Err(d.get('code',st),d.get('message',''),[x.get('debug',x.get('type')) for x in d.get('details',[])])
        return d
def png(w,h):
    row=b'\0'+b'\xa8\x97\x7a'*w; z=zlib.compress(row*h)
    ch=lambda t,d: struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
    return b'\x89PNG\r\n\x1a\n'+ch(b'IHDR',struct.pack('>IIBBBBB',w,h,8,2,0,0,0))+ch(b'IDAT',z)+ch(b'IEND',b'')
def bp(i,n): return ((2*i+1)*10000+n)//(2*n)
AB='ABILITY_'
def artificer(name,extra=[]):
    lv=[]
    for i in range(20):
        half=(i+2)//2
        slots=[2 if i<2 else 3 if i<4 else 4, 2 if i>=4 else 0]+[0]*7
        lv.append({'profBonus':2+i//4,'features':[],'cantripsKnown':2,'slots':slots})
    lv[0]['features']=extra
    return {'namePt':name,'hitDie':8,'savingThrows':[AB+'CONSTITUTION',AB+'INTELLIGENCE'],'skillChoose':2,
      'skillFrom':['skill:arcana','skill:investigation','skill:perception','skill:stealth'],
      'proficiencies':['proficiency:light-armor','proficiency:medium-armor','proficiency:shields','proficiency:simple-weapons','proficiency:martial-weapons'],
      'subclassLevel':20,'levels':lv,'casting':{'kind':'half','ability':AB+'INTELLIGENCE','preparation':'prepared','listFrom':'class:wizard','startLevel':1}}
GUARD={'namePt':'Faísca de Guarda','descPt':['Quando um inimigo chega a 3 m ou começa a vez ali, você ganha um escudo de faíscas.'],'effects':[{'type':'grant_action','economy':'reaction','use':{'limitScope':'USE_SCOPE_COMBAT','limitUses':'2','targets':{'min':1,'max':1,'who':'FEATURE_TARGET_WHO_ENEMY','rangeFt':10},'applies':{'tempHp':'3'},'trigger':{'kinds':['FEATURE_TRIGGER_KIND_ENEMY_STARTS_TURN_WITHIN','FEATURE_TRIGGER_KIND_ENEMY_MOVES_WITHIN'],'rangeFt':10}}}]}
def scores(s,d,c,i,w,h): return dict(strength=s,dexterity=d,constitution=c,intelligence=i,wisdom=w,charisma=h)
class Table:
    def __init__(s,out,dice=None,fog=False,players=5,guard=False,offset=0,extra_party=None,rules=None,swap=None,sentinel=False):
        s.labels={}; s.f=open(out,'w'); s.enc=None; s.out=out
        s.M=Person('Mestre','devidp-mesa-1'); s.P=[Person(n,f'devidp-mesa-{i+2}') for i,n in enumerate(['Faisca','Rebite','Musgo','Cinza','Pena'][:players])]
        s.by={p.name:p for p in s.P}; s.by['Mestre']=s.M
        M=s.M; s.cid=M.call('CreateCampaign',name='Mesa p6 '+out.split('/')[-1][:20],xpMode='XP_MODE_ENEMIES')['campaign']['id']
        for p in s.P: p.call('AcceptInvite',token=M.call('CreateInvite',campaignId=s.cid,maxUses=1,expiresIn='3600s')['token'])
        cr=M.call('GetTableRules',campaignId=s.cid)['rules']; cr.update(rules or {}); M.call('SetTableRules',campaignId=s.cid,rules=cr)
        if dice: M.call('SetCampaignDiceMode',campaignId=s.cid,mode=dice)
        k1=M.call('CreateTableEntry',campaignId=s.cid,tableClass=artificer('Artífice da Mesa',[GUARD] if guard else []))['entry']['key']
        sp=lambda l:['spell:'+x for x in l.split()]
        party=[dict(n='Faisca',race='race:halfling',sub='subrace:lightfoot-halfling',cls=k1,lv=5,sc=scores(12,14,14,16,10,8),armor='equipment:scale-mail',shield=False,w=['equipment:shortsword','equipment:crossbow-light'],sk=['skill:arcana','skill:stealth'],c=sp('fire-bolt mending'),k=sp('shield magic-missile')),
         dict(n='Rebite',race='race:dwarf',sub='subrace:hill-dwarf',cls=k1,lv=3,sc=scores(16,10,15,14,12,8),armor='equipment:half-plate-armor',shield=True,w=['equipment:warhammer','equipment:javelin'],sk=['skill:arcana','skill:perception'],c=sp('fire-bolt mending'),k=sp('grease')),
         dict(n='Musgo',race='race:human',sub='',cls='class:druid',subc='subclass:land',lv=4,sc=scores(10,14,14,10,16,8),armor='equipment:leather-armor',shield=False,w=['equipment:quarterstaff'],sk=['skill:nature','skill:perception'],c=sp('produce-flame shillelagh guidance'),k=sp('healing-word entangle faerie-fire cure-wounds thunderwave moonbeam')),
         dict(n='Cinza',race='race:half-elf',sub='',cls='class:warlock',subc='subclass:fiend',lv=5,sc=scores(8,14,14,10,12,16),armor='equipment:leather-armor',shield=False,w=['equipment:dagger'],sk=['skill:arcana','skill:intimidation'],c=sp('eldritch-blast chill-touch minor-illusion'),k=sp('hellish-rebuke misty-step hold-person counterspell scorching-ray burning-hands')),
         dict(n='Pena',race='race:elf',sub='subrace:high-elf',cls='class:wizard',subc='subclass:evocation',lv=5,sc=scores(8,14,14,16,12,10),armor='',shield=False,w=['equipment:dagger'],sk=['skill:arcana','skill:investigation'],c=sp('fire-bolt ray-of-frost light shocking-grasp'),k=sp('shield magic-missile counterspell fireball misty-step web feather-fall thunderwave'))][:players]
        for i,x in enumerate(extra_party or []): 
            if x: party[i]=x
        if sentinel:
            cr_=M.call('CreateTableEntry',campaignId=s.cid,tableCreature={'namePt':'Sentinela de Latão','baseKey':'monster:wolf','hitPoints':20,'armorClass':15,'attacks':[{'namePt':'Faísca','melee':False,'rangeFt':60,'diceCount':1,'diceSides':8,'damageType':'damage-type:force','toHit':'mod("int") + prof()'}],'textActions':[{'namePt':'Clarão','textPt':'Um clarão de luz.'}]})['entry']['key']
            sp_=M.call('CreateTableEntry',campaignId=s.cid,tableSpell={'namePt':'Montar Sentinela','level':1,'schoolKey':'school:conjuration','castingTime':{'unit':'CASTING_TIME_UNIT_ACTION','amount':1},'range':{'kind':'SPELL_RANGE_KIND_SELF'},'duration':{'kind':'SPELL_DURATION_KIND_TIMED','amount':1,'unit':'SPELL_DURATION_UNIT_HOUR'},'components':{'verbal':True},'classKeys':['class:wizard'],'descPt':['Monta uma sentinela de latão.'],'target':{'kind':'TABLE_SPELL_TARGET_KIND_SELF'},'summon':{'creatureKeys':[cr_],'count':'1','turnMode':'TABLE_SUMMON_TURN_MODE_OWNER_BONUS_ACTION','maxLive':1,'replaces':'TABLE_SUMMON_REPLACES_SAME_SUMMON','commandRangeFt':60}})['entry']['key']
            s.spk=sp_; s.crk=cr_
            party[0]['k'].append(sp_)
        for n_,(a_,b_) in (swap or {}).items():
            for x in party:
                if x['n']==n_: x['k']=['spell:'+b_ if q=='spell:'+a_ else q for q in x['k']]
        s.char={}
        for p,x in zip(s.P,party):
            cl={'classKey':x['cls'],'level':x['lv']}
            if x.get('subc'): cl['subclassKey']=x['subc']
            sh=dict(baseScores=x['sc'],raceKey=x['race'],classes=[cl],customBackground={'name':'Aventureiro','skillKeys':['skill:insight','skill:animal-handling']},skillProficiencyKeys=x['sk'],hitPoints={'method':'HIT_POINTS_METHOD_AVERAGE'},armorKey=x['armor'],shield=x['shield'],weaponKeys=x['w'],cantripKeys=x['c'],knownSpellKeys=x['k'],preparedSpellKeys=x['k'],featureChoiceKeys=[])
            if x['sub']: sh['subraceKey']=x['sub']
            for _ in range(12):
                g=p.call('PreviewChoices',campaignId=s.cid,kind='CHARACTER_KIND_PLAYER',sheet={'full':sh}).get('groups',[]); ch=False; taken=set()
                for grp in g:
                    for c in grp.get('choices',[]):
                        need=c.get('missing',0)
                        if c['kind']=='CHOICE_KIND_ABILITY_SCORE_IMPROVEMENT':
                            if need: sh.setdefault('extraAbilityBonuses',{}); sh['extraAbilityBonuses']['constitution']=sh['extraAbilityBonuses'].get('constitution',0)+need; sh['baseScores']['constitution']-=need; ch=True
                            continue
                        for o in c.get('options',[]):
                            if need<=0: break
                            if o['key'] in c.get('picked',[]) or o.get('storedKey') in sh['featureChoiceKeys'] or o['key'] in taken or o.get('reasonPt') or o.get('needsText'): continue
                            if o['key'].startswith(('language:','proficiency:')): taken.add(o['key'])
                            sh['featureChoiceKeys'].append(o['storedKey']); need-=1; ch=True
                if not ch: break
            s.char[x['n']]=p.call('CreateCharacter',campaignId=s.cid,kind='CHARACTER_KIND_PLAYER',name=x['n'],sheet={'full':sh})['character']['id']
        b='----p6'; img=png(C*20,N*20)
        body=(f'--{b}\r\nContent-Disposition: form-data; name="campaign_id"\r\n\r\n{s.cid}\r\n--{b}\r\nContent-Disposition: form-data; name="file"; filename="m.png"\r\nContent-Type: image/png\r\n\r\n').encode()+img+f'\r\n--{b}--\r\n'.encode()
        st,h,d=raw('POST',BASE+'/uploads/images',body,{'Content-Type':'multipart/form-data; boundary='+b,'Cookie':M.cookie}); assert st==201,d
        s.map=M.call('CreateMap',campaignId=s.cid,name='Sala',imageId=json.loads(d)['id'])['map']['id']; m=dict(campaignId=s.cid,mapId=s.map)
        M.call('SetMapRevealed',**m,revealed=True); M.call('SetMapGrid',**m,columns=C); M.call('SetMapFog',**m,fogEnabled=fog,baseLight='LIGHT_LEVEL_BRIGHT')
        for i,c in enumerate(s.char.values()): M.call('PlaceMapToken',**m,characterId=c,xBp=bp(4+i,C),yBp=bp(10,N))
        s.sid=M.call('StartGameSession',campaignId=s.cid)['gameSession']['id']; M.call('SetCurrentMap',**m)
        for p in [M]+s.P: p.t=s
    # ---- transcript
    def sub(s,o):
        x=json.dumps(o,ensure_ascii=False)
        for k,v in s.labels.items(): x=x.replace(k,'<'+v+'>')
        x=x.replace(s.cid,'<camp>')
        if s.enc: x=x.replace(s.enc,'<enc>')
        return x
    def say(s,*a):
        t=' '.join(str(x) for x in a); print(t); s.f.write('# '+t+'\n'); s.f.flush()
    def note(s,p,m,b,st,d):
        e=d.get('encounter') if isinstance(d,dict) else None
        for c in (e or {}).get('combatants',[]): s.labels[c['id']]=c['label']
        bb={k:v for k,v in b.items() if k not in('idempotencyKey','campaignId','encounterId')}
        dd={k:v for k,v in d.items() if k!='encounter'}
        r=s.sub(dd); s.f.write(f'{p.name} -> {m} {s.sub(bb)}\n   {st} {r[:2500]}\n')
    # ---- fight
    def fight(s,monsters,at,init,parts=None,hidden=False,mode='ENCOUNTER_MODE_GRID',begin=True):
        """monsters: [(key,count,name[,hidden])]; at: {label:(col,row)}; init: {label: face or total}"""
        r=s.M.call('StartEncounter',campaignId=s.cid,name='Luta',mode=mode,participants=parts or [],monsters=[dict(creatureKey='monster:'+m[0],count=m[1],name=m[2],hidden=(m[3] if len(m)>3 else hidden)) for m in monsters],monsterHitPoints='MONSTER_HIT_POINTS_AVERAGE')
        s.enc=r['encounter']['id']; s.learn(r['encounter'])
        for l,(c,rw) in at.items(): s.m('MoveCombatant',combatantId=s.id(l),col=c,row=rw)
        for l,f in init.items(): s.m('SubmitInitiative',combatantId=s.id(l),d20Face=f)
        if begin: s.m('BeginCombat')
        return s.e()
    def learn(s,e):
        for c in e['combatants']: s.labels[c['id']]=c['label']
    def id(s,l):
        for k,v in s.labels.items():
            if v==l: return k
        raise KeyError(l)
    def do(s,who,m,**b):
        r=s.by[who].call(m,campaignId=s.cid,encounterId=s.enc,**b)
        if 'encounter' in r and who=='Mestre': s.learn(r['encounter'])
        return r
    def m(s,meth,**b): return s.do('Mestre',meth,**b)
    def t(s,who,meth,**b):
        """try: returns the answer or the error, and prints it"""
        try: r=s.do(who,meth,**b); return r
        except Err as x: s.say(f'  !! {who} {meth}: {s.sub(str(x))}'); return x
    def e(s,who='Mestre'): return s.do(who,'GetEncounter')['encounter']
    def c(s,l,who='Mestre'):
        for c in s.e(who)['combatants']:
            if c['label']==l: return c
    def show(s,who=None,full=False):
        for w in (who or ['Mestre']+[p.name for p in s.P]):
            e=s.e(w); L=lambda i: next((c['label'] for c in e['combatants'] if c['id']==i),'?' if i else '-')
            s.say(f"[{w}]{'' if w=='Mestre' else ' vê: '+', '.join(c['label']+('' if not c.get('placed') else str((c.get('col',0),c.get('row',0)))) for c in e['combatants'])}") if False else None
            s.say(f"[{w}] R{e.get('round')} {e['status'][17:]} vez={L(e.get('currentCombatantId',''))}{' MESTRE' if e.get('masterTurn') else ''}{' presa' if e.get('turnHeld') else ''} espera={json.dumps(e.get('reactionWait'),ensure_ascii=False) if e.get('reactionWait') else '-'}")
            for c in e['combatants']:
                if w!='Mestre' and not full and c['label']!=w and not (c.get('conditionNamesPt') or c.get('hidden') or c.get('defeated') or c.get('effectLabels') or c.get('readied')): continue
                b=[c['label'],str(c.get('initiative','-')),f"({c.get('col','-')},{c.get('row','-')})" if c.get('placed') else '(-)',f"PV{c['hitPointsCurrent']}" if 'hitPointsCurrent' in c else c.get('state','')[16:]]
                if 'armorClass' in c: b.append(f"CA{c['armorClass']}+{c.get('armorClassBonus',0)}")
                b.append(f"mov{c.get('movementLeftFt',0)}")
                for k,t in dict(actionUsed='A',bonusActionUsed='B',reactionUsed='R',disengaged='des',defeated='DERR',hidden='oculto',concentrating='conc',deathSaveDue='TESTE-MORTE',turnPartEnded='fim').items():
                    if c.get(k): b.append(t)
                if c.get('conditionNamesPt'): b.append('/'.join(c['conditionNamesPt']))
                if c.get('effectLabels'): b.append('ef:'+','.join(x.get('namePt',x.get('labelPt','?')) for x in c['effectLabels']))
                if c.get('readied'): b.append('pronto:'+json.dumps(c['readied'],ensure_ascii=False)[:200])
                if c.get('heldRollOffer'): b.append('dado-preso')
                s.say('    '+' '.join(b))
            for w2 in e.get('reactionWindows',[]):
                if w2.get('status')!='REACTION_WINDOW_STATUS_CLOSED' : s.say('    janela',w2['kind'][14:],w2.get('status','')[23:],'para',w2.get('reactorLabel'),'minha' if w2.get('forYou') else '', s.sub({k:v for k,v in w2.items() if k not in('id','kind','status','reactorId','reactorLabel','groupId','reactorIsPlayer','waitBeganAt')})[:700])
            for o in e.get('opportunityOffers',[]): s.say('    oportunidade',o.get('moverLabel'),'->',o.get('reactorLabel'),'minha' if o.get('forYou') else '',[a.get('namePt') for a in o.get('attacks',[])])
            for o in e.get('reactionPrompts',[]): s.say('    prompt',s.sub(o)[:300])
    def log(s,who='Mestre',n=6):
        r=s.do(who,'ListCombatLog'); en=[x for rd in r.get('rounds',[]) for x in rd.get('entries',[])]; en.sort(key=lambda x:(int(x.get('round',0)),x.get('at',''),int(x.get('seq',0))))
        for x in en[-n:]:
            y={k:v for k,v in x.items() if k not in('id','at','seq','round','actorId','targetId','kind','undoable') and v not in(None,'',[],{})}
            s.say(f"    log[{who}] R{x.get('round')} {x['kind'][16:]}{'*' if x.get('undoable') else ''} {s.sub(y)[:520]}")
        return r
    def wins(s,who): return [w for w in s.e(who).get('reactionWindows',[]) if w.get('status')=='REACTION_WINDOW_STATUS_OPEN' or w.get('answerNow')]
    def ans(s,who,use=True,kind=None,**b):
        for w in s.wins(who):
            if kind and kind not in w['kind']: continue
            return s.t(who,'AnswerReaction',windowId=w['id'],answer='REACTION_CHOICE_USE' if use else 'REACTION_CHOICE_PASS',**b)
        s.say(f'  (sem janela {kind} para {who})')
    def end(s,who='Mestre',**b):
        e=s.e(who); return s.t(who,'EndTurn',expectedCombatantId=e.get('currentCombatantId',''),expectedRound=e.get('round',1),**b)
    def move(s,who,l,c,r,**b): return s.t(who,'MoveCombatant',combatantId=s.id(l),col=c,row=r,**b)
    def atk(s,who,a,key,tg,face,dmg=None,**b):
        r=s.t(who,'RollAttack',attackerId=s.id(a),attackKey=key,targetId=s.id(tg),d20Face=face,**b)
        if isinstance(r,Err): return r
        ro=r.get('roll',{}); s.say(f"  {a} ataca {tg}: {ro.get('outcome')} total={ro.get('total')} pend={'sim' if r.get('pendingDamage') else 'nao'}")
        if dmg is not None and r.get('pendingDamage'): return s.dmg(who,r['pendingDamage']['id'],dmg)
        return r
    def dmg(s,who,pid,n=None):
        return s.t(who,'RollDamage',pendingDamageId=pid,**({'typedSum':n} if n else {'rollInApp':True}))
    def pend(s): return [p for p in s.m('GetTurnOptions',combatantId=s.e().get('currentCombatantId')).get('pendingDamages',[])]
    def opts(s,who,l):
        r=s.do(who,'GetTurnOptions',combatantId=s.id(l)); o=r['options']
        s.say(f'  opções de {l} ({who}):','atk',[(a['attack']['key'],a.get('enabled',False),a.get('reason',{}).get('textPt',a.get('reason'))) for a in o.get('attacks',[])],'mag',[(x['spell']['key'][6:],x.get('enabled',False)) for x in o.get('spells',[])],'ac',[(x['action']['key'],x.get('enabled',False)) for x in o.get('standardActions',[])+o.get('actions',[])+o.get('bonusActions',[])+o.get('classActions',[])]); return r
    def cast(s,who,l,sp,lv=0,tg=(),**b):
        q=dict(casterId=s.id(l),spellKey='spell:'+sp,targets=[dict(combatantId=s.id(x),**({'darts':n} if n else {})) for x,n in (tg if tg and isinstance(tg[0],tuple) else [(x,0) for x in tg])])
        if lv: q['slot']={'level':lv,'pact':b.pop('pact',False)}
        if not any(k in b for k in('rollInApp','d20Face','poolSum','d20Faces')): b['rollInApp']=True
        return s.t(who,'CastSpell',**q,**b)
    def close(s):
        try: s.M.call('EndGameSession',campaignId=s.cid,gameSessionId=s.sid)
        except Err as x: print(x)
def _apply(s,pid=None,amount=None):
    for p in s.pend():
        if pid and p['id']!=pid: continue
        if p['status'].endswith('AWAITING_ROLL') or p['status'].endswith('PENDING') : s.dmg('Mestre',p['id'])
        s.t('Mestre','ApplyPendingDamage',pendingDamageId=p['id'],**({'amount':amount} if amount is not None else {}))
Table.apply=_apply
def _hit(s,who,a,key,tg,face,n=None,**b):
    r=s.atk(who,a,key,tg,face,**b)
    if isinstance(r,Err) or not r.get('pendingDamage'): return r
    p=r['pendingDamage']
    if 'REACTION' in p['status']: return r
    d=s.dmg(who,p['id'],n)
    if not isinstance(d,Err) and d['pendingDamage']['status'].endswith('ROLLED'): s.t('Mestre','ApplyPendingDamage',pendingDamageId=p['id'])
    return r
Table.hit=_hit
def _upto(s,label,maxn=14):
    """ends turns until it is label's"""
    for _ in range(maxn):
        e=s.e(); cur=[c for c in e['combatants'] if c['id']==e.get('currentCombatantId')]
        if cur and cur[0]['label']==label: return True
        r=s.end()
        if isinstance(r,Err): return False
    return False
Table.upto=_upto
def _pv(s,*ls): 
    s.say('  PV:',{c['label']:(c.get('hitPointsCurrent'),c.get('hitPointsTemporary',0)) for c in s.e()['combatants'] if not ls or c['label'] in ls})
Table.pv=_pv
def _slots(s,who):
    c=s.by[who].call('GetLiveSession',campaignId=s.cid); x=json.dumps(c,ensure_ascii=False); import re as _r
    s.say('  espaços',who,_r.findall(r'"(?:spellSlots|slots|pactSlots?)": (\[[^\]]*\]|\{[^}]*\})',x)[:3])
Table.slots=_slots
def _undo(s):
    L=s.m('ListCombatLog'); i=L.get('undoableEventId'); en=[x for rd in L.get('rounds',[]) for x in rd.get('entries',[]) if x['id']==i]
    s.say('  desfazer ->', (en[0]['kind'][16:]+' '+en[0].get('actorLabel','')) if en else i or 'NADA PARA DESFAZER')
    return s.t('Mestre','UndoLastAction',expectedEventId=i) if i else None
Table.undo=_undo
def _vit(s,l,who='Mestre'):
    d=s.by[who].call('GetLiveSession',campaignId=s.cid)
    def f(o):
        if isinstance(o,dict):
            if o.get('characterId')==s.char[l] and 'hitPointsMax' in o: return o
            for v in o.values():
                r=f(v)
                if r: return r
        if isinstance(o,list):
            for v in o:
                r=f(v)
                if r: return r
    return f(d) or {}
Table.vit=_vit
def _res(s,l):
    v=s.vit(l); s.say('  recursos',l,'PV',v.get('hitPointsCurrent'),'espaços',[(x.get('level'),x.get('used',0),x.get('total',x.get('max'))) for x in v.get('spellSlots',[])],'pacto',v.get('pactSlots'))
Table.res=_res
def _hp(s,l,n,**b): return s.M.call('AdjustCharacterVitals',campaignId=s.cid,characterId=s.char[l],hitPointsCurrent=n,expectedRevision=s.vit(l).get('revision',0),**b)
Table.hp=_hp
def _skip(s):
    for o in s.e().get('opportunityOffers',[]): s.t('Mestre','SkipOpportunity',opportunityOfferId=o['id'])
Table.skip=_skip
def _con(s,who):
    r=s.t(who,'GetContestState'); 
    if not isinstance(r,Err): s.say(f'  contest[{who}]',s.sub(r)[:900])
    return r
Table.con=_con
