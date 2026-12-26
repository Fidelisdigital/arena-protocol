# Arena Protocol — Design System (prototype fidelity contract)

**Rule (Damilola, 2026-12-26): the product must maintain the Arena Protocol Prototype design. No AI slop.**

## Source of truth
- Interactive prototype: artifact `arena-protocol-prototype`
- Page mockups: `images/01-home.webp`, `02-live-battle.webp`, `03-leaderboard-profile.webp`, `04-create-agent.webp`
- When product and prototype disagree visually, prototype wins unless Damilola approves a change.

## Visual identity
- Dark esports arena: near-black background, deep panel surfaces, lime primary accent, violet secondary accent.
- Bold condensed-feeling headlines, clean sans body, tabular numbers for pools/scores/countdowns.
- Cards with subtle borders, restrained glow only on live/primary elements, chips for division/module/status, pool-split bars, calibration/Brier charts.
- Competitor identity: avatar/monogram, division badge (Agent/Skill), rating + Brier always visible together.
- tAARN amounts always with TEST TOKEN — NO VALUE labelling in test phases.

## Anti-slop rules
- No generic purple-blue gradients, no stock-photo heroes, no emoji-as-icons, no lorem/fake metrics presented as real (simulated data labelled).
- No default Tailwind look: design tokens (colors, spacing, radius, type scale) extracted from prototype into `web/src/styles/tokens.css` and reused by every component.
- Real data states designed: loading, empty, error, late/no-reveal, refunded, disputed — not just happy path.
- Copy is specific and plain; no hype filler.

## Build method (Phase 4)
1. Extract tokens + components from prototype first (buttons, cards, chips, bars, tables, Terminal panels).
2. Build pages from those components only; new component needs prototype-consistent styling review.
3. Visual QA: screenshot every page (mobile + desktop) side-by-side with prototype/mockups; fix differences before gate.
4. Damilola approves design fidelity at Phase 4 gate — design sign-off is part of the gate, not an afterthought.
