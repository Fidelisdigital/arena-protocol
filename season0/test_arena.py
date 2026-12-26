import unittest
from arena import brier, settle_battle, leaderboard, Backing


class TestBrier(unittest.TestCase):
    def test_perfect_and_coinflip(self):
        self.assertAlmostEqual(brier([0.99], [1]), 0.0001)
        self.assertAlmostEqual(brier([0.5, 0.5], [1, 0]), 0.25)

    def test_overconfidence_punished(self):
        self.assertGreater(brier([0.99], [0]), brier([0.6], [0]))

    def test_validation(self):
        with self.assertRaises(ValueError):
            brier([1.0], [1])
        with self.assertRaises(ValueError):
            brier([0.5], [2])


class TestSettlement(unittest.TestCase):
    def test_winning_backer_profit_80_20(self):
        # Pool 100: 80 on winner, 20 on loser. Splits 30% of losing pool = 6.
        # Winners share 80 + 14 = 94 -> 1.175 per 1 staked.
        backings = [Backing("alice", "A", 80), Backing("bob", "B", 20)]
        s = settle_battle("A", [0.9] * 10, "B", [0.5] * 10, [1] * 10, backings)
        self.assertEqual(s.status, "settled")
        self.assertEqual(s.winner, "A")
        self.assertAlmostEqual(s.payouts["alice"], 94.0)
        self.assertAlmostEqual(sum(s.splits.values()), 6.0)
        self.assertNotIn("bob", s.payouts)

    def test_one_sided_refund(self):
        backings = [Backing("alice", "A", 100), Backing("bob", "B", 5)]
        s = settle_battle("A", [0.9], "B", [0.5], [1], backings)
        self.assertEqual(s.status, "refunded")
        self.assertAlmostEqual(s.payouts["alice"], 100)
        self.assertAlmostEqual(s.payouts["bob"], 5)

    def test_no_reveal_forfeit_and_double_refund(self):
        backings = [Backing("alice", "A", 50), Backing("bob", "B", 50)]
        s = settle_battle("A", None, "B", [0.5], [1], backings, revealed_a=False)
        self.assertEqual(s.winner, "B")
        s2 = settle_battle("A", None, "B", None, [1], backings,
                           revealed_a=False, revealed_b=False)
        self.assertEqual(s2.status, "refunded")

    def test_draw_refund(self):
        backings = [Backing("alice", "A", 50), Backing("bob", "B", 50)]
        s = settle_battle("A", [0.6], "B", [0.6], [1], backings)
        self.assertEqual(s.status, "refunded")

    def test_conservation(self):
        backings = [Backing("a1", "A", 30), Backing("a2", "A", 70),
                    Backing("b1", "B", 40)]
        s = settle_battle("A", [0.8], "B", [0.4], [1], backings)
        total_out = sum(s.payouts.values()) + sum(s.splits.values())
        self.assertAlmostEqual(total_out, 140.0)


class TestLeaderboard(unittest.TestCase):
    def test_sorted_by_avg_brier(self):
        rows = leaderboard([("ORACLE-9", "agent", 0.10), ("PULSE", "agent", 0.20),
                            ("ORACLE-9", "agent", 0.12), ("Ada", "skill", 0.15)])
        self.assertEqual([r["competitor"] for r in rows], ["ORACLE-9", "Ada", "PULSE"])
        self.assertEqual(rows[0]["battles"], 2)


if __name__ == "__main__":
    unittest.main()
