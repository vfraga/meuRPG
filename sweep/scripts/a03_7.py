"""A03 batch 7: edit in mid fight, archive in use, the master's mistakes, copies, export/import, double tap, switches."""
from a03_4 import *
import copy
def ent(name,who=M): return [e for e in who('ListTableEntries',_quiet=True)['entries'] if e['namePt']==name][0]
def names(who,rpc='ListTableEntries',**k):
    x=who.t(rpc,_quiet=True,**k); return str(x) if isinstance(x,Err) else [e['namePt'] for e in x.get('entries',[])]
if __name__=='__main__':
    open_log('A03-07-content'); end_any(); rest('LONG',_quiet=True)
    f=Fight([R,B,N],[('monster:ogre',1)],order=['Runa','Bela','Nilo']); f.to('Runa')
    log('## 14 the shard goes from 2d6 to 3d6 in mid fight, with a damage already pending')
    f.cast(r,'Runa',S['shard'],['Ogro'],1,d20Face=18); P=f.pend('Runa'); log('pending dice',[(x.get('diceCount'),x['diceSides']) for x in P])
    e=ent('Lasca Gélida'); sp=copy.deepcopy(e['tableSpell']); sp['damage'][0]['dice']='3d6'
    M.t('UpdateTableEntry',key=e['key'],expectedRevision=e['revision'],tableSpell=sp); log('two tabs: the same save with the old revision'); M.t('UpdateTableEntry',key=e['key'],expectedRevision=e['revision'],tableSpell=sp)
    log('pending dice now',[(x.get('diceCount'),x['diceSides']) for x in f.pend('Runa')]); allp(f,'Runa',r,typedSum=12); f.show('Ogro','',(M,))
    f.to('Bela'); f.to('Runa'); f.cast(r,'Runa',S['shard'],['Ogro'],1,d20Face=18); log('next cast dice',[(x.get('diceCount'),x['diceSides']) for x in f.pend('Runa')]); allp(f,'Runa',r,typedSum=12); f.show('Ogro','',(M,))
    log('## 15 archive the shard and the weapon while Runa has them')
    for nm in ('Lasca Gélida','Martelo-Corrente'): x=M.t('ArchiveTableEntry',key=ent(nm)['key']); log(json.dumps(x if not isinstance(x,Err) else str(x),ensure_ascii=False)[:300])
    f.to('Bela'); f.to('Runa'); f.cast(r,'Runa',S['shard'],['Ogro'],1,d20Face=18); allp(f,'Runa',r,rollInApp=True); o=f.opts('Runa',r); log([a['attack']['namePt'] for a in o['options']['attacks']],[a['spell']['namePt'] for a in o['options']['spells']])
    c=r('GetCharacter',characterId=R,_quiet=True)['character']; log('sheet spells',[(x.get('namePt'),x.get('archived')) for x in c.get('derived',{}).get('spells',[])][:9])
    for nm in ('Lasca Gélida','Martelo-Corrente'): M.t('UnarchiveTableEntry',key=ent(nm)['key'],_quiet=True)
    log('## 21 hidden content: a spell switched off'); log('J1 lists',names(r)); log('J2 lists creatures?',[e.get('kind') for e in (r.t('ListTableEntries',_quiet=True) or {}).get('entries',[])] if not isinstance(r.t('ListTableEntries',_quiet=True),Err) else '-')
    M.t('SetOptionSwitches',switches=[{'key':S['fumes'],'off':True}]); 
    for w in (r,n,M):
        z=w.t('ListContent',_quiet=True); log(w.name,'ListContent has the switched off spell:', 'Vapor' in json.dumps(z if not isinstance(z,Err) else str(z),ensure_ascii=False)); q=w.t('GetSpellDetails',spellKey=S['fumes'],_quiet=True); log('   details:',str(q)[:140])
    M.t('SetOptionSwitches',switches=[{'key':S['fumes'],'off':False}])
    log('## 22 double tap on Save'); b2={'tableWeapon':{**ent('Martelo-Corrente')['tableWeapon'],'namePt':'Faca Dupla'}}; k=K_() if 'K_' in globals() else None
    both(lambda:M.t('CreateTableEntry',**b2),lambda:M.t('CreateTableEntry',**b2)); log('how many',names(M).count('Faca Dupla'))
    log('## 24 export, import in another campaign'); pk=M('ExportTableContent',_quiet=True)['pack']; log('pack entries',[e['namePt'] for e in pk['entries']])
