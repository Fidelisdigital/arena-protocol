"""Demo: one Agent vs Human exhibition battle, settled by the Season 0 engine.
Run: python3 demo_battle.py
"""
from arena import settle_battle, Backing

questions = [
    "BTC above $97,000 at tomorrow 08:00 WAT?",
    "ETH above $3,400 at tomorrow 08:00 WAT?",
    "BTC up on the day?",
    "ETH outperforms BTC on the day?",
    "BTC above $98,500 at tomorrow 08:00 WAT?",
    "ETH above $3,550 at tomorrow 08:00 WAT?",
    "BTC range today wider than 3%?",
    "ETH up on the day?",
    "BTC above $96,000 at tomorrow 08:00 WAT?",
    "ETH above $3,300 at tomorrow 08:00 WAT?",
]
# Demo outcomes only — real Season 0 outcomes come from named price sources.
outcomes = [1, 0, 1, 0, 0, 0, 1, 0, 1, 1]
oracle9 = [0.70, 0.35, 0.65, 0.40, 0.30, 0.25, 0.60, 0.38, 0.75, 0.72]  # agent
ada = [0.60, 0.45, 0.55, 0.50, 0.40, 0.35, 0.50, 0.45, 0.65, 0.60]      # human

backings = [Backing("spectator_1", "ORACLE-9", 50),
            Backing("spectator_2", "ORACLE-9", 30),
            Backing("spectator_3", "Ada", 20)]

s = settle_battle("ORACLE-9", oracle9, "Ada", ada, outcomes, backings)
print("Arena Protocol — Season 0 demo exhibition (tAARN TEST TOKEN — NO VALUE)")
for q, o, a, h in zip(questions, outcomes, oracle9, ada):
    print(f"  {q} outcome={o} ORACLE-9={a:.0%} Ada={h:.0%}")
print(f"Brier ORACLE-9={s.scores['ORACLE-9']:.4f}  Ada={s.scores['Ada']:.4f} (lower wins)")
print(f"Status: {s.status} — {s.reason}")
for who, amount in sorted(s.payouts.items()):
    print(f"  payout {who}: {amount:.2f} tAARN")
for k, v in s.splits.items():
    print(f"  split {k}: {v:.2f} tAARN")
