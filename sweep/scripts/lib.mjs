// A small client of the public API and of the page, for the evening of A16.
import fs from 'node:fs'; import os from 'node:os'; import {randomUUID} from 'node:crypto'; import {createRequire} from 'node:module';
export const BASE='http://localhost:8080', IDP='http://idp.localhost:9090';
const DIR=os.homedir()+'/p9'; export const SHOTS=new URL('../evidence/',import.meta.url).pathname;
const svcOf={}; const root=new URL('../../proto/meurpg/',import.meta.url).pathname;
for(const p of fs.readdirSync(root)) if(fs.statSync(root+p).isDirectory()) for(const f of fs.readdirSync(`${root}${p}/v1`)){
  let s=null; const t=fs.readFileSync(`${root}${p}/v1/${f}`,'utf8'); const pk=t.match(/^package (.*);/m)[1];
  for(const l of t.split('\n')){let m=l.match(/^service (\w+)/); if(m)s=m[1]; m=l.match(/^\s+rpc (\w+)/); if(m)svcOf[m[1]]=`${pk}.${s}`;}}
const jarF=DIR+'/jar.json'; const jar=fs.existsSync(jarF)?JSON.parse(fs.readFileSync(jarF)):{};
const cks=r=>Object.fromEntries((r.headers.getSetCookie()||[]).map(c=>{const p=c.split(';')[0];const i=p.indexOf('=');return[p.slice(0,i),p.slice(i+1)]}));
export async function signIn(sub){
  const M={redirect:'manual'}; const a=await fetch(BASE+'/auth/login?return_to=/',M); const lc=cks(a)['__Host-meurpg_login'];
  const loc=a.headers.get('location'); const pg=await(await fetch(loc)).text(); const act=pg.match(/<form method="post" action="([^"]*)"/)[1].replaceAll('&amp;','&');
  const f=new URLSearchParams({user:sub}); for(const m of pg.matchAll(/<input type="hidden" name="([^"]*)" value="([^"]*)">/g)) f.set(m[1],m[2].replaceAll('&amp;','&').replaceAll('&#43;','+').replaceAll('&#34;','"'));
  const b=await fetch(new URL(act,loc),{...M,method:'POST',body:f}); const c=await fetch(b.headers.get('location'),{...M,headers:{cookie:'__Host-meurpg_login='+lc}});
  const s=cks(c)['__Host-meurpg_session']; if(!s) throw Error('no session '+c.status); return s;}
export async function person(sub,dev='a'){const k=sub+':'+dev; if(!jar[k]){jar[k]=await signIn(sub); fs.writeFileSync(jarF,JSON.stringify(jar));} return new P(sub,jar[k]);}
export class P{constructor(n,c){this.n=n;this.c=c;this.calls=[]}
  async try(m,b={}){const t=Date.now(); const r=await fetch(`${BASE}/${svcOf[m]}/${m}`,{method:'POST',headers:{'content-type':'application/json','connect-protocol-version':'1',cookie:'__Host-meurpg_session='+this.c,origin:BASE},body:JSON.stringify(b)}); const x=await r.text(); let j; try{j=JSON.parse(x)}catch{j={raw:x}}
    return {ok:r.ok,ms:Date.now()-t,...(r.ok?{v:j}:{e:j,status:r.status})};}
  async do(m,b={}){const r=await this.try(m,b); if(!r.ok) throw Error(`${this.n} ${m}: ${JSON.stringify(r.e).slice(0,1500)}`); return r.v;}}
export const key=()=>randomUUID();
export const st={f:DIR+'/state.json',get(){return fs.existsSync(this.f)?JSON.parse(fs.readFileSync(this.f)):{}},set(o){fs.writeFileSync(this.f,JSON.stringify({...this.get(),...o},null,1))}};
let br; export async function page(p,{phone=false,dark=false}={}){const {chromium}=createRequire('/')('playwright'); br??=await chromium.launch();
  const c=await br.newContext({viewport:phone?{width:390,height:844}:{width:1366,height:768},hasTouch:phone,isMobile:phone,locale:'pt-BR',deviceScaleFactor:1,colorScheme:dark?'dark':'light'});
  await c.addCookies([{name:'__Host-meurpg_session',value:p.c,url:BASE.replace('http','https'),secure:true,httpOnly:true,sameSite:'Lax'}]).catch(async()=>{await c.addCookies([{name:'__Host-meurpg_session',value:p.c,domain:'localhost',path:'/',secure:true,httpOnly:true,sameSite:'Lax'}])});
  const g=await c.newPage(); g.errs=[]; g.on('console',m=>m.type()==='error'&&g.errs.push(m.text().slice(0,200))); g.on('pageerror',e=>g.errs.push('PAGEERR '+String(e).slice(0,200))); return g;}
export const close=()=>br?.close();
export const shot=(g,n,o={})=>g.screenshot({path:SHOTS+n+'.png',...o});
// What a person reads of a fight, in one line per creature.
export const show=e=>{const cur=new Set([e.currentCombatantId,...(e.turnGroupIds||[])]); return [`# ${e.status?.slice(17)} r${e.round||0} ${e.masterTurn?'(vez do mestre)':''} ${e.turnHeld?'[turno preso]':''} wait=${e.reactionWait?JSON.stringify(e.reactionWait).slice(0,120):'-'}`,
 ...(e.combatants||[]).map(c=>`${cur.has(c.id)?'>':' '} ${c.label} ini=${c.initiative??'?'} (${c.col??0},${c.row??0}) pv=${c.hitPointsCurrent??'-'}/${c.hitPointsMax??'-'}${c.hitPointsTemporary?'+'+c.hitPointsTemporary:''} ${c.state?.slice(16)||''} ${c.hidden?'OCULTO ':''}${c.defeated?'DERROTADO ':''}${(c.conditions||[]).join(',')} ${c.concentrationSpell||''}${c.concentrating?'*':''} mov=${c.movementLeftFt??'-'}${c.actionUsed?' A':''}${c.bonusActionUsed?' B':''}${c.reactionUsed?' R':''} ${(c.effectLabels||[]).map(x=>x.labelPt||JSON.stringify(x)).join(';')}`),
 ...(e.reactionWindows||[]).filter(w=>!/CLOSED|ANSWERED|DONE/.test(w.status||'')).map(w=>`  janela ${w.kind} ${w.reactorLabel} foryou=${!!w.forYou} ${w.status}`), ...(e.zones||[]).map(z=>'  zona '+(z.spellNamePt||z.spellKey)+' '+(z.squares?.length||''))].join('\n');};
export const sleep=ms=>new Promise(r=>setTimeout(r,ms));
