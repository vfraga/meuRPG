"""A10 batch 5: Goodberry, Aid, Mage Armor, Hex, a ritual, a poison with a clock, exhaustion: over a short and a long rest."""
from a10 import *
from a03_2 import R,B,D,I,N,r,b,d,i,n
def out(who,cid,spell,lvl=0,targets=None,**k):
    b2={'casterCharacterId':cid,'spellKey':'spell:'+spell,'targetIds':targets or [cid]}
    if lvl: b2['slot']={'level':lvl}
    if lvl=='pact': b2['slot']={'level':2,'pact':True}
    x=who.t('CastSpellOutsideCombat',**(b2|k)); 
    if not isinstance(x,Err): log('   answer',json.dumps(x,ensure_ascii=False)[:500])
    return x
def E_(label=''): log('  ',label,'effects:',[(e['characterName'],e.get('sourceNamePt'),e.get('titlePt'),e.get('durationTextPt'),e.get('secondsLeft')) for e in eff()],'spells running:',[(c.get('spellNamePt'),c.get('timeLeftPt') or c.get('leftPt'),c.get('active')) for c in (M.t('ListSpellCasts',_quiet=True) or {}).get('casts',[])][:6])
def prep(who,cid,keys):
    c=who('GetCharacter',characterId=cid,_quiet=True)['character']; x=who.t('SetPreparedSpells',characterId=cid,preparedSpellKeys=keys,revision=c['revision'],_quiet=True); log(who.name,'prepares',keys,str(x)[:300] if isinstance(x,Err) else 'ok')
if __name__=='__main__':
    open_log('A10-05-clocks'); end_any(); rest('LONG',_quiet=True)
    prep(b,B,['spell:mage-armor','spell:detect-magic','spell:shield','spell:magic-missile','spell:fireball','spell:haste','spell:mirror-image','spell:misty-step']); prep(d,D,['spell:goodberry','spell:cure-wounds','spell:healing-word','spell:lesser-restoration','spell:entangle','spell:detect-poison-and-disease']); prep(n,N,['spell:aid','spell:cure-wounds',S['fumes']])
    log('## 9'); out(d,D,'goodberry',1); log('druid bag',[(x['namePt'],x['id']) for x in items_of(D)][:14]); V(D,d)
    log('## 10 Aid on Ivo at 0, Bela, Nilo'); vitals(I,hitPointsCurrent=0,_quiet=True); vitals(B,hitPointsCurrent=10,_quiet=True); out(n,N,'aid',2,[I,B,N]); [V(x,M) for x in (I,B,N)]
    log('## 11'); out(b,B,'mage-armor',1); 
    for w in (b,M): log(w.name,'AC of Bela',w('GetCharacter',characterId=B,_quiet=True)['character']['derived'].get('armorClass'))
    log('## 12'); out(i,I,'hex','pact',[I]); 
    log('## 15'); V(B,b); out(b,B,'detect-magic',0,None,asRitual=True); V(B,b)
    log('## 17'); M.t('AddCharacterEffect',characterIds=[I],catalogKey='condition:poisoned',durationKind='EFFECT_DURATION_KIND_SECONDS',seconds=3600); 
    log('## 18'); M.t('SetExhaustion',characterId=R,level=2); E_('before'); 
    log('SHORT REST'); rest('SHORT',_quiet=True); E_('after 1 h'); V(R,r)
    log('LONG REST'); vitals(B,hitPointsCurrent=37,_quiet=True); rest('LONG',_quiet=True); E_('after 8 h'); [V(x,M) for x in (R,I,B,N)]
    for w in (b,): log(w.name,'AC of Bela',w('GetCharacter',characterId=B,_quiet=True)['character']['derived'].get('armorClass')); 
    log('druid bag',[x['namePt'] for x in items_of(D)][:14])
