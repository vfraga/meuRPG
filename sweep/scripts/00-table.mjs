import {person,key,st} from './lib.mjs';
const S={}; const M=await person('devidp-mesa-1'); const names=['Tila','Bento','Iara','Caio','Lena'];
const P=[]; for(let i=0;i<5;i++)P.push(await person(`devidp-mesa-${i+2}`));
const c=(await M.do('CreateCampaign',{name:'A Torre Afogada',xpMode:'XP_MODE_ENEMIES',idempotencyKey:key()})).campaign.id; S.c=c;
for(const p of P){const t=(await M.do('CreateInvite',{campaignId:c,maxUses:1,expiresIn:'3600s'})).token; await p.do('AcceptInvite',{token:t});}
console.log('members',(await M.do('ListMembers',{campaignId:c})).members.map(m=>[m.displayName,m.role]));
st.set(S);
const d=await M.do('GetClassTableDefaults',{campaignId:c}); console.log(d.profBonus?.join(),d.aslLevels,d.asiLevels,d.subclassLevel); for(const t of d.tables)console.log(t.kind,t.preparation,t.startLevel,t.referenceClassKey,JSON.stringify(t.rows.slice(0,5)));
const m=await M.do('GetEffectMenu',{campaignId:c}); for(const t of m.types)console.log(t.type,'|',t.namePt,'|',(t.fields||[]).map(f=>f.name+(f.required?'*':'')+(f.list?':'+f.list:'')).join(' '));
