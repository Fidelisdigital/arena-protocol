// Step 2 proof: browser-style Ed25519 signing (WebCrypto) -> POST /v1/tx
// -> tx lands in a block -> recipient balance changes.
// Uses the golden-vector seed (01..20) funded in local genesis. TEST ONLY.
import { webcrypto } from "node:crypto";
import { messageSendBytes, anyBytes, txSignBytes, hexOf, fromHex } from "./signbytes.mjs";

const RPC = process.env.ARENA_RPC || "http://localhost:51002";
const FROM = "65b60673d6ed884bf01c2c222d82ada0740f29ac";
const PUB = "79b5562e8fe654f94078b112e8a98ba7901f853ae695bed7e0e3910bad049664";
const TO = "abababababababababababababababababababab";

async function rpc(path, body) {
  const r = await fetch(RPC + path, { method: "POST",
    headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  return { status: r.status, json: await r.json().catch(() => ({})) };
}

const { json: h } = await rpc("/v1/query/height", {});
const { json: acct } = await rpc("/v1/query/account", { address: FROM });
console.log("height before:", h.height, "sender balance:", acct.amount, "nonce:", acct.nonce);

const txFields = {
  messageType: "send",
  msgAny: anyBytes("type.googleapis.com/types.MessageSend",
    messageSendBytes(fromHex(FROM), fromHex(TO), 1000000)),
  createdHeight: h.height, time: Date.now() * 1000, fee: 10000,
  memo: "arena-step2", networkId: 1, chainId: 1, nonce: acct.nonce || 0,
};
const signBytes = txSignBytes(txFields);
const seed = Uint8Array.from({ length: 32 }, (_, i) => i + 1);
const pkcs8 = Uint8Array.from([...fromHex("302e020100300506032b657004220420"), ...seed]);
const key = await webcrypto.subtle.importKey("pkcs8", pkcs8, { name: "Ed25519" }, false, ["sign"]);
const sig = new Uint8Array(await webcrypto.subtle.sign({ name: "Ed25519" }, key, signBytes));

const txJson = {
  type: "send",
  msg: { fromAddress: FROM, toAddress: TO, amount: 1000000 },
  signature: { publicKey: PUB, signature: hexOf(sig) },
  createdHeight: txFields.createdHeight, time: txFields.time, fee: txFields.fee,
  memo: txFields.memo, networkID: 1, chainID: 1, nonce: txFields.nonce,
};
const res = await rpc("/v1/tx", txJson);
console.log("broadcast status:", res.status, JSON.stringify(res.json));

for (let i = 0; i < 30; i++) {
  await new Promise(r => setTimeout(r, 4000));
  const { json: hh } = await rpc("/v1/query/height", {});
  const { json: to } = await rpc("/v1/query/account", { address: TO });
  console.log("height:", hh.height, "recipient balance:", to.amount || 0);
  if ((to.amount || 0) >= 1000000) {
    const { json: from } = await rpc("/v1/query/account", { address: FROM });
    console.log("PROOF recipient funded:", to.amount, "sender now:", from.amount,
      "sender nonce:", from.nonce, "at height:", hh.height);
    process.exit(0);
  }
}
console.log("FAILED: recipient not funded in time");
process.exit(1);
