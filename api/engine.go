package main

import (
	"errors"
	"math"
	"sort"
)

const (
	CreatorShare  = 0.15
	SeasonShare   = 0.10
	TreasuryShare = 0.05
	MinPoolSide   = 10.0
	DrawTolerance = 0.001
)

func Brier(probs []float64, outcomes []int) (float64, error) {
	if len(probs) == 0 || len(probs) != len(outcomes) {
		return 0, errors.New("probabilities and outcomes must be non-empty and equal length")
	}
	sum := 0.0
	for i, p := range probs {
		if p < 0.01 || p > 0.99 {
			return 0, errors.New("probability out of range [0.01, 0.99]")
		}
		if outcomes[i] != 0 && outcomes[i] != 1 {
			return 0, errors.New("outcome must be 0 or 1")
		}
		d := p - float64(outcomes[i])
		sum += d * d
	}
	return sum / float64(len(probs)), nil
}

type Backing struct {
	Backer     string  `json:"backer"`
	Competitor string  `json:"competitor"`
	Amount     float64 `json:"amount"`
}

type Settlement struct {
	Status  string             `json:"status"`
	Reason  string             `json:"reason"`
	Winner  string             `json:"winner,omitempty"`
	Scores  map[string]float64 `json:"scores"`
	Payouts map[string]float64 `json:"payouts"`
	Splits  map[string]float64 `json:"splits"`
}

func Settle(nameA string, probsA []float64, revealedA bool,
	nameB string, probsB []float64, revealedB bool,
	outcomes []int, backings []Backing) (Settlement, error) {

	scores := map[string]float64{}
	if revealedA {
		s, err := Brier(probsA, outcomes)
		if err != nil {
			return Settlement{}, err
		}
		scores[nameA] = s
	}
	if revealedB {
		s, err := Brier(probsB, outcomes)
		if err != nil {
			return Settlement{}, err
		}
		scores[nameB] = s
	}
	refund := func(reason string) Settlement {
		payouts := map[string]float64{}
		for _, b := range backings {
			payouts[b.Backer] += b.Amount
		}
		return Settlement{Status: "refunded", Reason: reason, Scores: scores,
			Payouts: payouts, Splits: map[string]float64{}}
	}
	if !revealedA && !revealedB {
		return refund("double no-reveal"), nil
	}
	if revealedA && revealedB && math.Abs(scores[nameA]-scores[nameB]) <= DrawTolerance {
		return refund("draw within tolerance"), nil
	}
	var winner, loser string
	switch {
	case !revealedA:
		winner, loser = nameB, nameA
	case !revealedB:
		winner, loser = nameA, nameB
	case scores[nameA] < scores[nameB]:
		winner, loser = nameA, nameB
	default:
		winner, loser = nameB, nameA
	}
	var poolWin, poolLose float64
	for _, b := range backings {
		if b.Competitor == winner {
			poolWin += b.Amount
		} else if b.Competitor == loser {
			poolLose += b.Amount
		}
	}
	if poolWin < MinPoolSide || poolLose < MinPoolSide {
		return refund("one-sided pool below minimum"), nil
	}
	splits := map[string]float64{
		"creator":  poolLose * CreatorShare,
		"season":   poolLose * SeasonShare,
		"treasury": poolLose * TreasuryShare,
	}
	distributable := poolLose - splits["creator"] - splits["season"] - splits["treasury"]
	payouts := map[string]float64{}
	for _, b := range backings {
		if b.Competitor == winner {
			payouts[b.Backer] += b.Amount + distributable*(b.Amount/poolWin)
		}
	}
	return Settlement{Status: "settled", Reason: winner + " wins on Brier",
		Winner: winner, Scores: scores, Payouts: payouts, Splits: splits}, nil
}

type LeaderboardRow struct {
	Competitor string  `json:"competitor"`
	Division   string  `json:"division"`
	Battles    int     `json:"battles"`
	AvgBrier   float64 `json:"avgBrier"`
	Rating     int     `json:"rating"`
}

func SortLeaderboard(rows []LeaderboardRow) {
	sort.Slice(rows, func(i, j int) bool { return rows[i].AvgBrier < rows[j].AvgBrier })
}
