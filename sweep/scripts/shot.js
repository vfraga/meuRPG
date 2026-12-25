// node shot.js <person 1-7> <width> <path> <out.png> [actions as JSON: [["click","text"],["wait",ms],["fill","label","v"],["text"]]]
const {chromium}=require('playwright');const fs=require('fs');const os=require('os');
(async()=>{const [,,n,w,path,out,acts='[]']=process.argv;const c=fs.readFileSync(`${os.homedir()}/play-3-notes/cookie${n}`,'utf8');const [name,...v]=c.split('=');
const b=await chromium.launch({args:['--host-resolver-rules=MAP *.localhost 127.0.0.1']});const x=await b.newContext({viewport:{width:+w,height:+w<600?844:900},reducedMotion:'reduce',locale:'pt-BR',isMobile:+w<600,hasTouch:+w<600});
await x.addCookies([{name,value:v.join('='),domain:'localhost',path:'/',secure:true,httpOnly:true}]);const p=await x.newPage();p.setDefaultTimeout(3500);
p.on('pageerror',e=>console.log('PAGEERROR',e.message));
await p.goto('http://localhost:8080'+path);await p.waitForLoadState('networkidle').catch(()=>{});await p.waitForTimeout(700);for(const n of ["Voltar à sessão","Fechar"]){const e=p.getByRole("button",{name:n,exact:true}).first();if(await e.isVisible().catch(()=>false)){await e.click().catch(()=>{});await p.waitForTimeout(400)}}
try{for(const a of JSON.parse(acts)){const [k,s,t]=a;
 if(k=='click')await p.getByRole('button',{name:s,exact:t===1}).or(p.getByRole('tab',{name:s})).or(p.getByRole('link',{name:s})).or(p.getByRole('radio',{name:s})).first().click();
 else if(k=='opt'){const o=p.locator('option').filter({hasText:s}).last();const v=await o.getAttribute('value');const e=p.locator('select').filter({has:p.locator('option').filter({hasText:s})}).last();await e.selectOption(v)}else if(k=='type')await p.locator('input:visible:not([type=radio]):not([type=checkbox])').nth(+(t||0)).fill(s);else if(k=='reload'){await p.reload();await p.waitForLoadState('networkidle').catch(()=>{});await p.waitForTimeout(600)}else if(k=='dbl'){const e=p.getByRole('button',{name:s}).first();await Promise.all([e.click(),e.click({force:true}).catch(()=>{})])}else if(k=='css')await p.locator(s).first().click();else if(k=='tx')await p.getByText(s,{exact:t===1}).first().click();
 else if(k=='fill')await p.getByLabel(s).first().fill(t);else if(k=='select')await p.getByLabel(s).first().selectOption({label:t});
 else if(k=='wait')await p.waitForTimeout(+s);else if(k=='text')console.log(await p.locator(s||'main').first().innerText());
 else if(k=='btns')console.log((await p.getByRole('button').allInnerTexts()).map(x=>x.replace(/\s+/g,' ')).join(' | '));
 else if(k=='shot')await p.screenshot({path:s,fullPage:!!t});await p.waitForTimeout(350)}}catch(e){console.log('ACTFAIL',e.message.slice(0,400))}
if(out!='-')await p.screenshot({path:out,fullPage:acts.includes('"full"')});await b.close()})();
