// Thin-slice proof: register x2, create battle, back x2, commit x2,
// reveal x2, settle, claim — all browser-style Ed25519 signed txs.
import { webcrypto } from "node:crypto";
import { createHash } from "node:crypto";
import { anyBytes, txSignBytes, hexOf, fromHex } from "./signbytes.mjs";

const RPC = "http://127.0.0.1:51002";
const enc = new TextEncoder();
function varint(n){const o=[];let v=BigInt(n);while(v>0x7fn){o.push(Number(v&0x7fn)|0x80);v>>=7n;}o.push(Number(v));return Uint8Array.from(o);}
function concat(ps){const l=ps.reduce((a,p)=>a+p.length,0);const o=new Uint8Array(l);let f=0;for(const p of ps){o.set(p,f);f+=p.length;}return o;}
const B=(f,d)=>{const x=typeof d==="string"?enc.encode(d):d;return concat([varint((f<<3)|2),varint(x.length),x]);};
const U=(f,n)=>n?concat([varint(f<<3),varint(n)]):new Uint8Array(0);
const R=(f,arr)=>B(f,concat(arr.map(n=>varint(n)))); // proto3 packed repeated

async function rpc(path, body){
  for(let attempt=0;attempt<5;attempt++){
    try{
      const r=await fetch(RPC+path,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
      return {status:r.status,json:await r.json().catch(()=>({}))};
    }catch(e){ await new Promise(r=>setTimeout(r,2000)); }
  }
  throw new Error("rpc unreachable "+path);
}
async function wallet(seedByte){
  const seed=new Uint8Array(32).fill(seedByte);
  // golden wallet uses seed 1..32
  if(seedByte===1) for(let i=0;i<32;i++) seed[i]=i+1;
  const pkcs8=Uint8Array.from([...fromHex("302e020100300506032b657004220420"),...seed]);
  const key=await webcrypto.subtle.importKey("pkcs8",pkcs8,{name:"Ed25519"},true,["sign"]);
  const jwk=await webcrypto.subtle.exportKey("jwk",key);
  const pub=Uint8Array.from(Buffer.from(jwk.x,"base64url"));
  const addr=createHash("sha256").update(pub).digest().subarray(0,20);
  return {key,pub:hexOf(pub),addr:hexOf(addr),addrBytes:Uint8Array.from(addr)};
}
async function sendTx(w,type,typeUrl,msgBytes,msgJson){
  const {json:h}=await rpc("/v1/query/height",{});
  const fields={messageType:type,msgAny:anyBytes(typeUrl,msgBytes),
    createdHeight:h.height,time:Date.now()*1000,fee:10000,memo:"arena",
    networkId:1,chainId:1,nonce:0};
  const sig=new Uint8Array(await webcrypto.subtle.sign({name:"Ed25519"},w.key,txSignBytes(fields)));
  const res=await rpc("/v1/tx",{type,msg:msgJson,
    signature:{publicKey:w.pub,signature:hexOf(sig)},createdHeight:h.height,
    time:fields.time,fee:10000,memo:"arena",networkID:1,chainID:1});
  console.log(type,res.status,JSON.stringify(res.json).slice(0,120));
  if(res.status!==200) throw new Error(type+" rejected");
  // wait for inclusion
  for(let i=0;i<40;i++){
    await new Promise(r=>setTimeout(r,3000));
    const {json:q}=await rpc("/v1/query/tx-by-hash",{hash:res.json});
    if(q.committed){console.log("  committed height",q.height);return q;}
  }
  throw new Error(type+" not committed");
}
const A=await wallet(1), Bw=await wallet(2), C=await wallet(3);
console.log("A",A.addr,"\nB",Bw.addr,"\nBacker",C.addr);
// fund B and backer from A via native send
for(const w of [Bw,C]){
  const msg=concat([B(1,A.addrBytes),B(2,w.addrBytes),U(3,30000000)]);
  await sendTx(A,"send","type.googleapis.com/types.MessageSend",msg,{fromAddress:A.addr,toAddress:w.addr,amount:30000000});
}
await sendTx(A,"register_competitor","type.googleapis.com/types.MessageRegisterCompetitor",
  concat([B(1,A.addrBytes),B(2,"ORACLE-9"),B(3,"agent"),B(4,"momentum")]),{address:A.addr,name:"ORACLE-9",division:"agent",strategy:"momentum"});
await sendTx(Bw,"register_competitor","type.googleapis.com/types.MessageRegisterCompetitor",
  concat([B(1,Bw.addrBytes),B(2,"Ada"),B(3,"skill"),B(4,"macro")]),{address:Bw.addr,name:"Ada",division:"skill",strategy:"macro"});
await sendTx(A,"create_battle","type.googleapis.com/types.MessageCreateBattle",
  concat([B(1,A.addrBytes),B(2,"battle-1"),B(3,A.addrBytes),B(4,Bw.addrBytes),B(5,"exhibition")]),{creatorAddress:A.addr,battleId:"battle-1",competitorA:A.addr,competitorB:Bw.addr,division:"exhibition"});
await sendTx(C,"back_competitor","type.googleapis.com/types.MessageBackCompetitor",
  concat([B(1,C.addrBytes),B(2,"battle-1"),B(3,A.addrBytes),U(4,20000000)]),{backerAddress:C.addr,battleId:"battle-1",competitor:A.addr,amount:20000000});
await sendTx(A,"back_competitor","type.googleapis.com/types.MessageBackCompetitor",
  concat([B(1,A.addrBytes),B(2,"battle-1"),B(3,Bw.addrBytes),U(4,15000000)]),{backerAddress:A.addr,battleId:"battle-1",competitor:Bw.addr,amount:15000000});
const fA=[8000,2000,7000,3000,4000,6000,9000,1000,7500,6500];
const fB=[6000,4000,5500,4500,5000,5000,6000,4000,6000,5500];
const saltA=new Uint8Array(32).fill(7), saltB=new Uint8Array(32).fill(9);
const commit=(w,salt,f)=>createHash("sha256").update(
  `arena-v1|battle-1|${w.addr}|${hexOf(salt)}|${f.join(",")}`).digest();
await sendTx(A,"commit_forecast","type.googleapis.com/types.MessageCommitForecast",
  concat([B(1,A.addrBytes),B(2,"battle-1"),B(3,Uint8Array.from(commit(A,saltA,fA)))]),{competitor:A.addr,battleId:"battle-1",commitment:hexOf(Uint8Array.from(commit(A,saltA,fA)))});
await sendTx(Bw,"commit_forecast","type.googleapis.com/types.MessageCommitForecast",
  concat([B(1,Bw.addrBytes),B(2,"battle-1"),B(3,Uint8Array.from(commit(Bw,saltB,fB)))]),{competitor:Bw.addr,battleId:"battle-1",commitment:hexOf(Uint8Array.from(commit(Bw,saltB,fB)))});
await sendTx(A,"reveal_forecast","type.googleapis.com/types.MessageRevealForecast",
  concat([B(1,A.addrBytes),B(2,"battle-1"),R(3,fA),B(4,saltA)]),{competitor:A.addr,battleId:"battle-1",forecastsBps:fA,salt:hexOf(saltA)});
await sendTx(Bw,"reveal_forecast","type.googleapis.com/types.MessageRevealForecast",
  concat([B(1,Bw.addrBytes),B(2,"battle-1"),R(3,fB),B(4,saltB)]),{competitor:Bw.addr,battleId:"battle-1",forecastsBps:fB,salt:hexOf(saltB)});
const outcomes=[1,0,1,0,0,1,1,0,1,1];
await sendTx(A,"settle_battle","type.googleapis.com/types.MessageSettleBattle",
  concat([B(1,A.addrBytes),B(2,"battle-1"),R(3,outcomes)]),{operatorAddress:A.addr,battleId:"battle-1",outcomes});
const {json:before}=await rpc("/v1/query/account",{address:C.addr});
await sendTx(C,"claim_payout","type.googleapis.com/types.MessageClaimPayout",
  concat([B(1,C.addrBytes),B(2,"battle-1")]),{backerAddress:C.addr,battleId:"battle-1"});
const {json:after}=await rpc("/v1/query/account",{address:C.addr});
console.log("backer balance before claim",before.amount,"after",after.amount,
  "payout",after.amount-before.amount);
console.log("THIN SLICE LIFECYCLE: PASS");
