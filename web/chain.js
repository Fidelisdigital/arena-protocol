// Browser chain signing: Canopy tx sign-bytes + Ed25519, submit via API proxy.
const encT = new TextEncoder();
function varintB(n){const o=[];let v=BigInt(n);while(v>0x7fn){o.push(Number(v&0x7fn)|0x80);v>>=7n;}o.push(Number(v));return Uint8Array.from(o);}
function tagB(f,w){return varintB((f<<3)|w);}
function bytesB(f,d){const x=typeof d==="string"?encT.encode(d):d;return concatB([tagB(f,2),varintB(x.length),x]);}
function uintB(f,n){return n?concatB([tagB(f,0),varintB(n)]):new Uint8Array(0);}
function concatB(ps){const l=ps.reduce((a,p)=>a+p.length,0);const o=new Uint8Array(l);let f=0;for(const p of ps){o.set(p,f);f+=p.length;}return o;}
const hexB=b=>[...b].map(x=>x.toString(16).padStart(2,"0")).join("");
const fromHexB=h=>Uint8Array.from(h.match(/../g).map(x=>parseInt(x,16)));

async function unlockWallet(password){
  const saved=JSON.parse(localStorage.getItem("arena-wallet")||"null");
  if(!saved) throw new Error("No wallet yet — create one in Wallet section first");
  if(!saved.publicKey) throw new Error("Old wallet format — create a new wallet in Wallet section, then retry");
  const km=await crypto.subtle.importKey("raw",encT.encode(password),"PBKDF2",false,["deriveKey"]);
  const key=await crypto.subtle.deriveKey({name:"PBKDF2",salt:fromHexB(saved.salt),iterations:150000,hash:"SHA-256"},km,{name:"AES-GCM",length:256},false,["decrypt"]);
  const pkcs8=await crypto.subtle.decrypt({name:"AES-GCM",iv:fromHexB(saved.iv)},key,fromHexB(saved.cipher));
  const priv=await crypto.subtle.importKey("pkcs8",pkcs8,{name:"Ed25519"},false,["sign"]);
  return {priv,address:saved.address,publicKey:saved.publicKey};
}

async function signAndSubmit(password,type,msgFields,msgBytes,fee=10000){
  const {priv,address,publicKey}=await unlockWallet(password);
  const status=await (await fetch("/api/status")).json();
  const height=status.node.height||1;
  const acct=await (await fetch("/api/chain/account?address="+address)).json();
  const nonce=(acct.nonce||0)+1;
  const typeUrl="type.googleapis.com/types.Message"+type.split("_").map(w=>w[0].toUpperCase()+w.slice(1)).join("");
  const any=concatB([bytesB(1,typeUrl),bytesB(2,msgBytes)]);
  const time=Date.now()*1000;
  const signBytes=concatB([bytesB(1,type),bytesB(2,any),uintB(4,height),uintB(5,time),uintB(6,fee),bytesB(7,"arena-browser"),uintB(8,1),uintB(9,1),uintB(10,nonce)]);
  const sig=new Uint8Array(await crypto.subtle.sign("Ed25519",priv,signBytes));
  const tx={type,msg:msgFields,signature:{publicKey,signature:hexB(sig)},
    createdHeight:height,time,fee,memo:"arena-browser",networkID:1,chainID:1,nonce};
  const r=await fetch("/api/tx/submit",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(tx)});
  const d=await r.json();
  return {hash:typeof d==="string"?d:d.hash||JSON.stringify(d),address};
}

window.arenaChain={
  async faucet(password,amount){
    const saved=JSON.parse(localStorage.getItem("arena-wallet"));
    const addr=fromHexB(saved.address);
    const msg=concatB([bytesB(1,addr),uintB(2,amount)]);
    return signAndSubmit(password,"faucet_mint",{address:saved.address,amount},msg,0);
  },
  async register(password,name,division){
    const saved=JSON.parse(localStorage.getItem("arena-wallet"));
    const addr=fromHexB(saved.address);
    const msg=concatB([bytesB(1,addr),bytesB(2,name),bytesB(3,division),bytesB(4,"browser")]);
    return signAndSubmit(password,"register_competitor",
      {address:saved.address,name,division,strategy:"browser"},msg);
  },
  async back(password,battleId,competitorAddress,amount){
    const saved=JSON.parse(localStorage.getItem("arena-wallet"));
    const msg=concatB([bytesB(1,fromHexB(saved.address)),bytesB(2,battleId),bytesB(3,fromHexB(competitorAddress)),uintB(4,amount)]);
    return signAndSubmit(password,"back_competitor",
      {backerAddress:saved.address,battleId,competitor:competitorAddress,amount},msg);
  }
};
