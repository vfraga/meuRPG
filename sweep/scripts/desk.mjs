// Keeps the twelve pages of the evening open (each person on a laptop and a phone) and runs the code it is sent.
import http from 'node:http'; import * as L from './lib.mjs';
const N=['Marta','Rui','Bia','Nina','Davi','Olga']; const A={},G={},T={}; const c=L.st.get().c;
for(let i=0;i<6;i++){const p=await L.person(`devidp-mesa-${i+1}`); A[N[i]]=p; for(const ph of [false,true]){const g=await L.page(p,{phone:ph}); g.setDefaultTimeout(6000); G[N[i]+(ph?'.f':'')]=g; g.taps=0;}}
const go=async(who,path)=>{const g=G[who]; await g.goto(L.BASE+path.replace('$c',L.st.get().c)); };
const txt=async(who,n=1500)=>(await G[who].innerText('body')).replace(/\n+/g,' | ').replace(/^.*?menu \| /,'').slice(0,n);
const tap=async(who,name,o={})=>{const g=G[who]; const r=o.role||'button'; const l=o.sel?g.locator(o.sel).nth(o.nth||0):g.getByRole(r,{name,exact:!!o.exact}).nth(o.nth||0); await l.click(); g.taps++;};
const cap=async(who,n,full=false)=>G[who].screenshot({path:L.SHOTS+n+'.png',fullPage:full});
const F=Object.getPrototypeOf(async()=>{}).constructor;
http.createServer((q,r)=>{let b='';q.on('data',d=>b+=d);q.on('end',async()=>{const out=[];const log=(...a)=>out.push(a.map(x=>typeof x==='string'?x:JSON.stringify(x)).join(' '));
 try{const v=await new F('L','A','G','c','log','go','txt','tap','cap','sleep','S','T',b)(L,A,G,L.st.get().c,log,go,txt,tap,cap,L.sleep,L.st.get(),T); if(v!==undefined)log(v);}catch(e){log('ERRO',String(e).slice(0,900));} r.end(out.join('\n')+'\n');});}).listen(7777);
console.log('up');
