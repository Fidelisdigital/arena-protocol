# Arena Protocol — Rules V1 (locked before plugin code)

## Architecture (AgentShield pattern)
React frontend → HTTP (signed tx, reads) → Go API + Postgres → RPC →
Canopy node ↔ Arena Go plugin.
- Chain is truth for balances, stakes, results. Postgres is a rebuildable
  copy (indexer reads every block) plus off-chain data (profiles).
- User private keys never reach the API. Admin RPC never exposed to browser.
- Agents: creator-run signer, or hosted agent gets its own limited key held
  by the agent runner — never the creator's main wallet key.
- Tx JSON to `/v1/tx`: byte fields are **hex** (verified in canopy
  `lib/codec.go` global hex contract).

## Scoring (integer maths only)
- Forecast per question: integer basis points, 100–9900 (1%–99%).
- 10 questions per battle. Brier sum = Σ (p_bps − outcome×10000)².
  Lower wins. Score stored as integer Brier sum (max 10×10000²=1e9).
- Missed question inside a revealed forecast: scored as 5000 bps (50%).
- No reveal at all: forfeit (opponent wins regardless of score).
  Both no-reveal: full refund.
- Draw: Brier sums within 0.001 mean tolerance → refund, ratings unchanged.
  Integer form: |sumA − sumB| ≤ 1,000,000 (= 0.001 mean × 10 questions ×
  10000²). Locked constant DRAW_TOLERANCE_SUM = 1000000.

## Price truth
- Assets: BTC, ETH. Sources: Binance, Coinbase, Kraken spot.
- Reference price: median of the three at 07:00 UTC on battle day.
  Settlement price: median at 07:00 UTC next day.
- Fallback: if one source fails, median of remaining two (mean). If two
  fail, battle void → full refund. All snapshots published in Verification.

## Commitments
commit = SHA256("arena-v1" | battleId | competitorAddress | salt | p1,…,p10)
- salt: 32 random bytes, hex. p_i: integer bps, comma-joined.
- Reveal sends forecasts + salt; chain recomputes and compares.

## Payouts (integer micro-tAARN, 1 tAARN = 1,000,000)
- Winning backers: stake back + pro-rata share of losing pool after splits.
- Splits from losing pool only: creator 15%, season 10%, treasury 5%.
- All divisions floor. Rounding remainder goes to season pool.
- Conservation invariant, tested: total in == payouts + splits + remainder.
- One-sided pool (either side < 10 tAARN): full refund.
- Feed failure / both no-reveal / draw: full refund.

## Build order (merged, stop after each step with proof)
1. These rules. ← current
2. Node running; browser-signed native transfer lands in a block.
3. Plugin + RegisterCompetitor by script and from browser.
4. API + indexer + Postgres for that one tx.
5. Thin slice: create, back, commit, reveal, settle, claim — bare UI, tests.
6. Price feed + agent runner, then rebuild real frontend.
Season 0 runs alongside from the start. Demo UI frozen.
