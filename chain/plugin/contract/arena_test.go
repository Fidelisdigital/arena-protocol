package contract

import "testing"

func TestPayoutConservation(t *testing.T) {
	// pool 80/20 (micro), winners split losing pool minus 30% splits
	win, lose := uint64(80000000), uint64(20000000)
	p1 := Payout(50000000, win, lose)
	p2 := Payout(30000000, win, lose)
	splits := lose * 30 / 100
	total := p1 + p2 + splits
	if total > win+lose {
		t.Fatalf("money out %d > money in %d", total, win+lose)
	}
	if win+lose-total > 2 {
		t.Fatalf("remainder too large: %d", win+lose-total)
	}
}

func TestBrierSum(t *testing.T) {
	f := []uint64{8000, 2000, 7000, 3000, 4000, 6000, 9000, 1000, 7500, 6500}
	o := []uint64{1, 0, 1, 0, 0, 1, 1, 0, 1, 1}
	if got := BrierSum(f, o); got == 0 {
		t.Fatal("brier sum zero")
	}
	perfect := []uint64{9900, 100, 9900, 100, 100, 9900, 9900, 100, 9900, 9900}
	if BrierSum(perfect, o) >= BrierSum(f, o) {
		t.Fatal("perfect forecast should score lower")
	}
}
