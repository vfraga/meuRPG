const {open,text}=require('./ui'); const [,,c,shot]=process.argv;
(async()=>{const o=await open({M:{},vela:{phone:1},brasa:{phone:1}},`/campaigns/${c}/session`);
 await new Promise(r=>setTimeout(r,3500));
 for(const k of ['M','vela','brasa']){console.log('=====',k,o[k].url());console.log((await text(o[k])).slice(0,3500));console.log('errs',o[k].errs);await o[k].screenshot({path:`/tmp/o/${shot}-${k}.png`,fullPage:false});}
 await o.b.close();})();
