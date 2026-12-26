// Phase 1 wallet-signing spike (Node, same WebCrypto API as browsers).
// Canopy accepts Ed25519 public keys (32 bytes) for tx signatures:
// lib/crypto/key.go NewPublicKeyFromBytes switches on length.
// Address = first 20 bytes of SHA256(publicKey). SignBytes = protobuf
// Transaction with signature omitted (lib/tx.go GetSignBytes).
import { webcrypto } from "node:crypto";
const subtle = webcrypto.subtle;
const hex = buf => [...new Uint8Array(buf)].map(b => b.toString(16).padStart(2, "0")).join("");

const pair = await subtle.generateKey({ name: "Ed25519" }, true, ["sign", "verify"]);
const pubRaw = await subtle.exportKey("raw", pair.publicKey);
const hash = await subtle.digest("SHA-256", pubRaw);
const address = hex(hash.slice(0, 20));
const msg = new TextEncoder().encode("arena-protocol phase1 sign-bytes placeholder");
const sig = await subtle.sign({ name: "Ed25519" }, pair.privateKey, msg);
const ok = await subtle.verify({ name: "Ed25519" }, pair.publicKey, sig, msg);
console.log("publicKey:", hex(pubRaw));
console.log("address:  ", address);
console.log("signature:", hex(sig));
console.log("verify:   ", ok);
if (!ok || address.length !== 40) process.exit(1);
