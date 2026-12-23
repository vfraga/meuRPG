// Opens the app as the people of one table, side by side. node: const {open}=require('./ui')
const {chromium}=require('playwright'); const fs=require('fs'), os=require('os'), path=require('path');
const dir=path.join(os.homedir(),'sweep-1-notes/cookies');
exports.open=async function(people,url){ const b=await chromium.launch(); const out={b};
  for(const [tag,o] of Object.entries(people)){ const phone=o.phone; const c=await b.newContext({viewport:phone?{width:390,height:844}:{width:1366,height:800},hasTouch:!!phone,isMobile:!!phone,locale:'pt-BR',deviceScaleFactor:2});
    const v=fs.readFileSync(path.join(dir,tag+'.txt'),'utf8').trim(); const cookies=v.split(/;\s*/).filter(Boolean).map(x=>{const i=x.indexOf('=');return {name:x.slice(0,i),value:x.slice(i+1),url:'https://localhost:8080',secure:true,httpOnly:true}});
    await c.addCookies(cookies); const p=await c.newPage(); p.setDefaultTimeout(6000); p.errs=[]; p.on('pageerror',e=>p.errs.push(String(e).slice(0,200))); await p.goto('http://localhost:8080'+url,{waitUntil:'domcontentloaded'}); out[tag]=p;}
  return out;};
exports.text=async p=>(await p.locator('body').innerText()).replace(/\n{2,}/g,'\n');
