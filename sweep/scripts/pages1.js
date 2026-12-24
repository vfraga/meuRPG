const {open,done,camp}=require('./br'); (async()=>{const c=camp('um');
 const p=await open('maga'); await p.go(`/campaigns/${c.id}/characters/${c.chars.maga}`); await p.shot('a02-sheet-maga'); console.log(await p.text());
 const q=await open('druida',{w:390}); await q.go(`/campaigns/${c.id}/characters/${c.chars.druida}`); await q.shot('a02-sheet-druida-390'); 
 await done()})().catch(e=>{console.log(String(e));process.exit(1)});
