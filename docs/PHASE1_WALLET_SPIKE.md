# Phase 1 — Wallet-signing spike (findings from Canopy repo, commit 864354c)

## Verified in source
- Tx signature public keys are dispatched by length (`lib/crypto/key.go`):
  Ed25519 (32B), ETH secp256k1, secp256k1, BLS12-381 (48B). **Browser signing does
  not need BLS** — an embedded Ed25519 wallet is a first-class Canopy signer.
- Address = first 20 bytes of SHA256(publicKey) (`lib/crypto/ed25519.go`, `bls.go`).
- SignBytes = protobuf `Transaction` with signature omitted; fields: messageType,
  msg (Any), createdHeight, time, fee, memo, networkId, chainId, nonce (`lib/tx.go`).
- Broadcast: `POST /v1/tx` (single) / `/v1/txs` (batch) with JSON transaction
  (`cmd/rpc/routes.go`, `cmd/rpc/query.go`). Queries: `/v1/query/account|height|...`.
- Admin keystore/tx endpoints exist but are node-operator tools, not for end users.

## Spike result
`chain/wallet-spike/spike.mjs` (Node WebCrypto = browser API): generates Ed25519
keypair, derives Canopy address, signs, verifies — PASS.

## Remaining to prove (needs local node, Phase 2 setup on Damilola's terminal)
1. Protobuf-encode a real Transaction (msg Any for plugin tx) in JS and match
   Go `GetSignBytes` byte-for-byte (golden-vector test).
2. Broadcast signed tx to local node `/v1/tx`, see it in a block.
3. Confirm testnet/Terminal deployment mechanics with Canopy docs/team:
   Nested Chain deployment, committee requirements, chainId/symbol registration,
   funding/faucet, RPC endpoints, graduation threshold.

## Decision
Embedded Ed25519 wallet in browser (WebCrypto, key encrypted at rest with user
password/passkey later); external Canopy wallet linking optional. No custodial
server signing needed for test phase.
