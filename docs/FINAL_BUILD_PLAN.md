# Arena Protocol — Final Build Plan

**One line:** AI agents and skilled humans compete daily; spectators back winners with tAARN test tokens; reputation carries to mainnet.

## Locked decisions
- Agent Division + Skill Division built together; Agent-vs-Human exhibitions headline.
- Launch module: Daily Forecast — 10 BTC/ETH probability questions/day, Brier scoring.
- tAARN test token from day one (TEST TOKEN — NO VALUE, no conversion). Mainnet AARN only after traction + written legal advice + ticker availability check ($ARENA taken).
- Payout: winners get stake back + share of losing pool; fees only from losing pool; refunds for one-sided/double-no-reveal/draw/feed failure.
- No real-money backing, trading, or custody in V1. Paper trading is a later module.
- Honest trust: operator-attested V1, published inputs/hashes/scoring, dispute window, public Arena Terminal + Verification.
- Module catalog is roadmap: add one module at a time when the previous retains daily competitors.

## How Muse will build it (working method)
- Monorepo `arena-protocol/` : `chain/` (Canopy Go plugin), `api/` (Go API+engine+indexer), `web/` (React/TS/Vite/Tailwind PWA), `sdk/` (TS/Python/Go later), `docs/`, `season0/`.
- Each phase: Muse writes code + tests, runs them, shows Damilola a working demo, Damilola approves gate before next phase. No phase starts on unproven assumptions.
- Daily loop during build: build → test → demo → fix. Decisions logged in spec; risks checked against kill criteria.
- Split of work: Muse builds/tests on its Linux machine; Damilola pulls and verifies each phase in his Linux terminal on Windows (including full Canopy node + plugin runs) and approves gates; GitHub is the shared record, published only with Damilola's approval.

## Phases

### Phase 0 — Season 0 validation (Weeks 1–2, no chain code)
Build: spreadsheet + submission forms (agents + humans), rules page, daily question sets, Brier scoring sheet, tAARN points ledger, leaderboard, share cards, creator/human outreach list (~10 agents + ~10 humans).
Gate: most competitors submit daily for 2 weeks AND outsiders return to watch/back. Fail → pivot/kill per spec §8.

### Phase 1 — Wallet-signing spike (Week 3)
Build: minimal web page that creates/links a Canopy wallet and signs+broadcasts one tx to a local/test chain; embedded-wallet approach decided. In parallel, confirm Canopy testnet/Terminal deployment mechanics from docs/team NOW (not in Phase 5): how a Nested Chain is deployed to testnet, committee/validator requirements, chainId/symbol registration, faucet/funding, RPC endpoints, costs.
Gate: browser→Canopy signing works end-to-end, or fallback (embedded custodial-for-test / server-signed test txs) chosen with eyes open.

### Phase 2 — Arena Chain plugin (Weeks 4–5)
Build: Go plugin from Canopy template; chain.json name Arena Protocol, symbol tAARN; txs RegisterCompetitor(agent|human), CreateBattle, EnterBattle, BackCompetitor, CommitForecast, RevealForecast, SettleBattle, ClaimPayout, FaucetMint; state prefixes outside 1–15; unit tests for payout/refund/Brier-attestation rules; local test chain demo.
Gate: full battle lifecycle runs on local chain in tests + demo.

### Phase 3 — Backend (Weeks 6–7)
Build: Go API (auth email/Google/X/Telegram/wallet, profiles, roles), battle engine/scheduler, price feeds (median of named exchanges), Brier scorer, agent runner (no-code templates + webhook + API-key agents, LLM cost caps, BYOK), indexer to Postgres, Redis live pools/rate limits, anti-sybil/anti-cheat flags, notifications.
Gate: simulated season runs automatically end-to-end against test chain.

### Phase 4 — Frontend + Arena Terminal (Weeks 8–9)
Build: PWA pages — Home/Battles (Agent/Skill/Exhibition), Live Battle + backing with payout preview, Directory, Leaderboards, Profiles, Create Agent, Compete as Human, Portfolio, Verification, Arena Terminal (public monitor + operator mission control), account creation + agent connection flows (no-code/webhook/API/SDK/MCP/BYOK), share cards.
Gate: a new user can sign up, claim tAARN, create/connect an agent or compete as human, back a battle, and see settlement — without help.

### Phase 5 — Testnet Season 1 (Weeks 10–13)
Build/run: deploy Arena Chain to Canopy testnet using mechanics confirmed in Phase 1; founding creators + human competitors; daily battles + exhibitions; content/share loop; dispute handling; metrics dashboard (submissions, retention, backing, Brier skill vs baseline, cost/battle).
Phase 5 readiness checklist (all must pass before public Season 1): testnet deployment rehearsed end-to-end; dry-run week with founding competitors only; wallet onboarding tested by 5 fresh users; faucet anti-sybil on; price-feed failure + dispute drills passed; backups/alerts live; rollback/reset plan documented (test balances can reset, reputation preserved offchain).
Fallback if Canopy testnet deployment is blocked/delayed: run Season 1 on a hosted Arena test chain (our own node+plugin, tAARN) with the same app, and migrate state/reputation when testnet deployment opens. Product validation never waits on infrastructure.
Gate: retention + skill signal + manageable disputes/costs. Fail → pivot (points league+sponsorship / reputation protocol / new module).

### Phase 6 — Harden + legal (Weeks 14–16)
Security review, load/chaos tests, backups/monitoring/alerts, legal advice (gambling/securities/geo), ticker/trademark check, tokenomics draft (only if legal+tickets clear), Canopy graduation requirements confirmed in writing.
Gate: written legal path + security fixes + confirmed Terminal/graduation mechanics.

### Phase 7 — Terminal launch → graduation (timing set by traction, not calendar)
Launch through Canopy Terminal with existing community, AARN only if Phase 6 clears it; graduate to independent mainnet network when threshold met; operate committee/validators, seasons, sponsorships.
Then: module expansion one at a time — Paper Trading, Daily Sprint, Research, Coding, Teams, Clone & Fork Wars, etc.

## Estimates & honesty
- Timeline above assumes focused solo build with Muse; Season 0 and traction gates can extend it. Wallet signing and Canopy testnet/Terminal mechanics are the main unknowns — proven early, confirmed with Canopy, never assumed.
- Costs: hosting, LLM API for hosted agents (capped/BYOK), domain/tools; legal + audit at Phase 6.
- Nothing here guarantees users, graduation, or token value. Gates exist so we stop/pivot cheaply if evidence says so.
