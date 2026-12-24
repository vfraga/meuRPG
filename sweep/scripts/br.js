// Opens the app as one person of the table: const {open}=require('./br')
const {chromium}=require('playwright'); const fs=require('fs'),os=require('os');
let b;
async function open(who,o={}){ b=b||await chromium.launch();
  const st=JSON.parse(fs.readFileSync(os.homedir()+'/p2-notes/state.json'));
  const c=await b.newContext({viewport:{width:o.w||1280,height:o.h||(o.w&&o.w<500?844:900)},locale:'pt-BR',deviceScaleFactor:o.dsf||1,hasTouch:!!(o.w&&o.w<500)});
  await c.addCookies(Object.entries(st.cookies[who]).map(([name,value])=>({name,value,domain:'localhost',path:'/',secure:true,httpOnly:true,sameSite:'Lax'})));
  const p=await c.newPage(); p.setDefaultTimeout(8000); p.on('pageerror',e=>console.log('PAGEERROR',who,String(e).slice(0,200)));
  p.go=async u=>{await p.goto('http://localhost:8080'+u); await p.waitForLoadState('networkidle',{timeout:6000}).catch(()=>{});};
  p.text=async(sel='main')=>(await p.locator(sel).first().innerText()).replace(/\n+/g,'\n');
  p.shot=async(n,full=true)=>p.screenshot({path:__dirname+'/../evidence/'+n+'.png',fullPage:full});
  return p; }
module.exports={open,done:async()=>{if(b)await b.close()},camp:t=>JSON.parse(fs.readFileSync(os.homedir()+'/p2-notes/state.json')).camps[t]};
