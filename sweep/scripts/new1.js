const {open,done,camp}=require('./br'); (async()=>{const c=camp('um');
 const p=await open('tarde',{w:390}); await p.go(`/campaigns/${c.id}`); console.log((await p.text()).slice(0,1200)); await p.shot('a02-tarde-campanha-390');
 await p.go(`/campaigns/${c.id}/characters/new`); await p.shot('a02-editor-1-390'); console.log('-----\n'+await p.text()); 
 console.log(await p.locator('main button, main a, main select, main input').evaluateAll(x=>x.map(e=>[e.tagName,e.type||'',(e.innerText||e.getAttribute('aria-label')||e.id||'').slice(0,50),e.disabled?'off':''].join('|')).join('\n')));
 await done()})().catch(e=>{console.log(String(e));process.exit(1)});
