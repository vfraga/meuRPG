// Situation 1: a sixth guest opens the invite on a phone, never signed in.
import {createRequire} from 'node:module'; import {person,key,st,sleep,SHOTS} from './lib.mjs';
const {chromium}=createRequire('/')('playwright'); const M=await person('devidp-mesa-1'); const c=st.get().c;
const inv=await M.do('CreateInvite',{campaignId:c,maxUses:1,expiresIn:'3600s'}); const b=await chromium.launch({args:['--host-resolver-rules=MAP idp.localhost 127.0.0.1']});
const x=await b.newContext({viewport:{width:390,height:844},isMobile:true,hasTouch:true,locale:'pt-BR'}); const g=await x.newPage(); g.setDefaultTimeout(5000); let taps=0; const t0=Date.now();
const url=inv.url||`http://localhost:8080/invite#t=${inv.token}`; await g.goto(url.replace(/^https?:\/\/[^/]+/,'http://localhost:8080')); await sleep(1500); const say=async n=>{console.log(n,'taps',taps,((Date.now()-t0)/1000).toFixed(1)+'s',new URL(g.url()).pathname,'|',(await g.innerText('body')).replace(/\n+/g,' | ').slice(0,700)); };
await say('invite'); const btn=g.getByRole('link',{name:/entrar|google/i}).or(g.getByRole('button',{name:/entrar|google|aceitar/i})).first(); await btn.click(); taps++; await sleep(1500); await say('after');
if(g.url().includes('9090')){await g.getByRole('button',{name:/Mesa 7/}).or(g.getByText(/Mesa 7/)).first().click(); taps++; await sleep(2500); await say('back');}
await g.screenshot({path:SHOTS+'invite-back.png'}); await b.close();
