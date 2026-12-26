package main

import (
	"math"
	"testing"
)

func TestBrier(t *testing.T) {
	s, _ := Brier([]float64{0.5, 0.5}, []int{1, 0})
	if math.Abs(s-0.25) > 1e-9 {
		t.Fatalf("coinflip brier = %v", s)
	}
	if _, err := Brier([]float64{1.0}, []int{1}); err == nil {
		t.Fatal("expected range error")
	}
}

func TestSettle8020(t *testing.T) {
	s, err := Settle("A", []float64{0.9}, true, "B", []float64{0.5}, true,
		[]int{1}, []Backing{{"alice", "A", 80}, {"bob", "B", 20}})
	if err != nil || s.Winner != "A" || math.Abs(s.Payouts["alice"]-94) > 1e-9 {
		t.Fatalf("settlement = %+v err=%v", s, err)
	}
}

func TestRefundsAndForfeit(t *testing.T) {
	bk := []Backing{{"alice", "A", 100}, {"bob", "B", 5}}
	s, _ := Settle("A", []float64{0.9}, true, "B", []float64{0.5}, true, []int{1}, bk)
	if s.Status != "refunded" {
		t.Fatalf("one-sided should refund: %+v", s)
	}
	s, _ = Settle("A", nil, false, "B", []float64{0.5}, true, []int{1},
		[]Backing{{"alice", "A", 50}, {"bob", "B", 50}})
	if s.Winner != "B" {
		t.Fatalf("no-reveal should forfeit: %+v", s)
	}
}
