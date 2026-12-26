// Canopy Transaction sign-bytes encoder (protobuf, signature omitted).
// Field numbers from canopy lib/tx.pb.go:
// 1 message_type (string), 2 msg (Any), 4 created_height, 5 time,
// 6 fee, 7 memo, 8 network_id, 9 chain_id, 10 nonce.
// Any: 1 type_url, 2 value. MessageSend: 1 from, 2 to, 3 amount.
const enc = new TextEncoder();
function varint(n) {
  const out = [];
  let v = BigInt(n);
  while (v > 0x7fn) { out.push(Number(v & 0x7fn) | 0x80); v >>= 7n; }
  out.push(Number(v));
  return Uint8Array.from(out);
}
function tag(field, wire) { return varint((field << 3) | wire); }
function bytes(field, data) {
  const d = typeof data === "string" ? enc.encode(data) : data;
  return concat([tag(field, 2), varint(d.length), d]);
}
function uint(field, n) {
  if (!n) return new Uint8Array(0); // proto3 omits zero
  return concat([tag(field, 0), varint(n)]);
}
function concat(parts) {
  const len = parts.reduce((a, p) => a + p.length, 0);
  const out = new Uint8Array(len);
  let off = 0;
  for (const p of parts) { out.set(p, off); off += p.length; }
  return out;
}
export function messageSendBytes(from, to, amount) {
  return concat([bytes(1, from), bytes(2, to), uint(3, amount)]);
}
export function anyBytes(typeUrl, value) {
  return concat([bytes(1, typeUrl), bytes(2, value)]);
}
export function txSignBytes({ messageType, msgAny, createdHeight, time, fee, memo, networkId, chainId, nonce }) {
  return concat([
    bytes(1, messageType),
    bytes(2, msgAny),
    uint(4, createdHeight),
    uint(5, time),
    uint(6, fee),
    memo ? bytes(7, memo) : new Uint8Array(0),
    uint(8, networkId),
    uint(9, chainId),
    uint(10, nonce),
  ]);
}
export const hexOf = buf => [...buf].map(b => b.toString(16).padStart(2, "0")).join("");
export const fromHex = h => Uint8Array.from(h.match(/../g).map(x => parseInt(x, 16)));
