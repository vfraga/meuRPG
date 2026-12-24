"""A03 batch 8: import in another campaign, twice; a copy of an SRD creature; the level-up's options."""
from a03_7 import *
import p as cl
if __name__=='__main__':
    open_log('A03-08-import'); end_any(); pk=M('ExportTableContent',_quiet=True)['pack']
    c2=M('CreateCampaign',name='Mesa p3 outra',xpMode='XP_MODE_ENEMIES',_quiet=True)['campaign']['id']
    for mode in ('PREVIEW','APPLY','APPLY'):
        x=M.t('ImportTableContent',campaignId=c2,pack=pk,mode='TABLE_IMPORT_MODE_'+mode,_quiet=True); log(mode,str(x)[:300] if isinstance(x,Err) else json.dumps(x.get('totals'),ensure_ascii=False))
    got=M('ListTableEntries',campaignId=c2,_quiet=True)['entries']; log(len(got),'of',len(pk['entries']))
    A={e['namePt']:e for e in pk['entries']}; B2={e['namePt']:e for e in got}
    for nme in A:
        a={k:v for k,v in A[nme].items() if k.startswith('table')}; z={k:v for k,v in B2.get(nme,{}).items() if k.startswith('table')}; log(nme,'same' if a==z else 'DIFFERENT '+json.dumps(z,ensure_ascii=False)[:300])
    log('## 18 level-up'); 
    for w,cid in ((r,R),(n,N)): 
        x=w.t('GetLevelUpOptions',characterId=cid,_quiet=True); log(w.name,json.dumps(x if not isinstance(x,Err) else str(x),ensure_ascii=False)[:1500])
    M.t('AwardXP',mode='XP_AWARD_MODE_MANUAL',reason='teste',amount=7000,characterIds=[R,N])
    x=M.t('GetCampaignExperience',_quiet=True); log(str(x)[:300])
    for w,cid in ((r,R),(n,N)): 
        x=w.t('GetLevelUpOptions',characterId=cid,_quiet=True); log(w.name,json.dumps(x if not isinstance(x,Err) else str(x),ensure_ascii=False)[:2500])
