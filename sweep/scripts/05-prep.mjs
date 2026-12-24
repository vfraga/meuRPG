import {person,key,st} from './lib.mjs'; const S=st.get(),c=S.c,[A,B]=S.maps; const M=await person('devidp-mesa-1');
const nm=['Marta','Rui','Bia','Nina','Davi','Olga','Zeca']; for(let i=0;i<7;i++){const p=await person(`devidp-mesa-${i+1}`); const r=await p.try('UpdateProfile',{displayName:nm[i]}); if(!r.ok)console.log(JSON.stringify(r.e).slice(0,300));}
const W=39,H=31; export const bp=(i,n)=>Math.round((2*i+1)*10000/(2*n)); const at=(x,y)=>({xBp:bp(x,W),yBp:bp(y,H)});
const T=async(m,b)=>{const r=await M.try(m,{campaignId:c,...b}); console.log(m,r.ok?'ok':JSON.stringify(r.e).slice(0,400),r.ms+'ms'); return r.v;};
for(const m of [A,B]) await T('SetMapRevealed',{mapId:m,revealed:true});
await T('SetMapFog',{mapId:A,fogEnabled:true,baseLight:'LIGHT_LEVEL_DIM'}); await T('SetMapFog',{mapId:B,fogEnabled:true,baseLight:'LIGHT_LEVEL_DARK'});
const down=await T('CreateMapPoint',{mapId:A,kind:'MAP_POINT_KIND_SUBMAP',name:'Escada para o porão',...at(35,19),targetMapId:B,idempotencyKey:key()});
const trap=await T('CreateMapPoint',{mapId:A,kind:'MAP_POINT_KIND_TRAP',name:'Fosso escondido',description:'Só o mestre lê isto.',...at(10,6),trap:{noticeDc:18,findDc:12,areaSize:2,trigger:'TRAP_TRIGGER_ENTER',effect:{targets:'TRAP_TARGETS_AREA',save:{ability:'ABILITY_DEXTERITY',dc:13,appliesTo:'TRAP_SAVE_APPLIES_CAUGHT',onFail:{damage:[{dice:'2d6',damageTypeKey:'damage-type:bludgeoning'}],condition:{conditionKey:'condition:prone'}},onPass:'TRAP_PASS_OUTCOME_NONE'}}},idempotencyKey:key()});
const tre=await T('CreateMapPoint',{mapId:B,kind:'MAP_POINT_KIND_TREASURE',name:'Arca do moleiro',description:'120 PO, uma poção de cura',...at(29,6),treasureValuePo:120,idempotencyKey:key()});
await T('PutPartyOnMap',{mapId:A,characterIds:Object.values(S.ids),formation:'MAP_FORMATION_BLOCK',...at(9,14)});
await T('SetCurrentMap',{mapId:A});
st.set({trap:trap?.point?.id,down:down?.point?.id,tre:tre?.point?.id});
