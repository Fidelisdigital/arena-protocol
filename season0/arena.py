"""Arena Protocol Season 0 engine.

Brier scoring, battle settlement, losing-pool payout, refunds, leaderboard.
tAARN is a test token with no value. Pure stdlib; deterministic.
"""
from dataclasses import dataclass, field

# Fee/split shares taken ONLY from the losing pool.
CREATOR_SHARE = 0.15   # to winning competitor/creator
SEASON_SHARE = 0.10    # to season prize pool
TREASURY_SHARE = 0.05  # to treasury
MIN_POOL_SIDE = 10.0   # minimum tAARN on each side or full refund
DRAW_TOLERANCE = 0.001 # Brier difference within this = draw, refund


def brier(probabilities, outcomes):
    """Mean (p - outcome)^2. Lower is better. p in [0.01, 0.99]."""
    if len(probabilities) != len(outcomes) or not probabilities:
        raise ValueError("probabilities and outcomes must be non-empty and equal length")
    for p in probabilities:
        if not 0.01 <= p <= 0.99:
            raise ValueError(f"probability out of range [0.01, 0.99]: {p}")
    for o in outcomes:
        if o not in (0, 1):
            raise ValueError(f"outcome must be 0 or 1: {o}")
    return sum((p - o) ** 2 for p, o in zip(probabilities, outcomes)) / len(outcomes)


@dataclass
class Backing:
    backer: str
    competitor: str
    amount: float


@dataclass
class Settlement:
    status: str  # settled | refunded
    reason: str
    winner: str | None
    scores: dict
    payouts: dict = field(default_factory=dict)  # backer -> tAARN returned
    splits: dict = field(default_factory=dict)   # creator/season/treasury


def settle_battle(name_a, probs_a, name_b, probs_b, outcomes, backings,
                  revealed_a=True, revealed_b=True):
    """Settle one head-to-head battle.

    Rules (spec): no-reveal forfeits; double no-reveal refunds; draw refunds;
    one-sided pool (< MIN_POOL_SIDE on a side) refunds; otherwise winning
    backers get stake back + pro-rata share of losing pool after splits
    taken only from the losing pool.
    """
    scores = {}
    if revealed_a:
        scores[name_a] = brier(probs_a, outcomes)
    if revealed_b:
        scores[name_b] = brier(probs_b, outcomes)

    def refund(reason):
        payouts = {}
        for b in backings:
            payouts[b.backer] = payouts.get(b.backer, 0.0) + b.amount
        return Settlement("refunded", reason, None, scores, payouts, {})

    if not revealed_a and not revealed_b:
        return refund("double no-reveal")
    if revealed_a and revealed_b and abs(scores[name_a] - scores[name_b]) <= DRAW_TOLERANCE:
        return refund("draw within tolerance")

    if not revealed_a:
        winner, loser = name_b, name_a
    elif not revealed_b:
        winner, loser = name_a, name_b
    else:
        winner = name_a if scores[name_a] < scores[name_b] else name_b
        loser = name_b if winner == name_a else name_a

    pool_win = sum(b.amount for b in backings if b.competitor == winner)
    pool_lose = sum(b.amount for b in backings if b.competitor == loser)
    if pool_win < MIN_POOL_SIDE or pool_lose < MIN_POOL_SIDE:
        return refund("one-sided pool below minimum")

    splits = {
        "creator": pool_lose * CREATOR_SHARE,
        "season": pool_lose * SEASON_SHARE,
        "treasury": pool_lose * TREASURY_SHARE,
    }
    distributable = pool_lose - sum(splits.values())
    payouts = {}
    for b in backings:
        if b.competitor == winner:
            payouts[b.backer] = payouts.get(b.backer, 0.0) + b.amount + distributable * (b.amount / pool_win)
    return Settlement("settled", f"{winner} wins on Brier", winner, scores, payouts, splits)


def leaderboard(results):
    """results: list of (competitor, division, brier_score). Returns rows
    sorted by average Brier ascending, with battles and wins placeholder."""
    agg = {}
    for name, division, score in results:
        row = agg.setdefault(name, {"competitor": name, "division": division,
                                    "battles": 0, "total_brier": 0.0})
        row["battles"] += 1
        row["total_brier"] += score
    rows = []
    for row in agg.values():
        rows.append({**row, "avg_brier": row["total_brier"] / row["battles"]})
    return sorted(rows, key=lambda r: r["avg_brier"])
