package contract

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"

	"google.golang.org/protobuf/proto"
)

// Arena state prefixes (outside core-reserved 1-15)
func KeyForCompetitor(addr []byte) []byte { return JoinLenPrefix([]byte{100}, addr) }
func KeyForBattle(id string) []byte       { return JoinLenPrefix([]byte{101}, []byte(id)) }
func KeyForBacking(battleId string, backer []byte) []byte {
	return JoinLenPrefix([]byte{102}, []byte(battleId), backer)
}

func (c *Contract) readOne(key []byte, msg proto.Message) (bool, *PluginError) {
	qid := rand.Uint64()
	resp, err := c.plugin.StateRead(c, &PluginStateReadRequest{
		Keys: []*PluginKeyRead{{QueryId: qid, Key: key}}})
	if err != nil {
		return false, err
	}
	if resp.Error != nil {
		return false, resp.Error
	}
	if len(resp.Results) == 0 || len(resp.Results[0].Entries) == 0 ||
		len(resp.Results[0].Entries[0].Value) == 0 {
		return false, nil
	}
	if e := Unmarshal(resp.Results[0].Entries[0].Value, msg); e != nil {
		return false, e
	}
	return true, nil
}

func (c *Contract) writeAll(sets []*PluginSetOp) *PluginError {
	resp, err := c.plugin.StateWrite(c, &PluginStateWriteRequest{Sets: sets})
	if err != nil {
		return err
	}
	return resp.Error
}

func setOp(key []byte, msg proto.Message) *PluginSetOp {
	b, _ := Marshal(msg)
	return &PluginSetOp{Key: key, Value: b}
}

func arenaErr(msg string) *PluginError {
	return &PluginError{Code: 1001, Module: "arena", Msg: msg}
}

// --- RegisterCompetitor ---
func (c *Contract) CheckRegisterCompetitor(m *MessageRegisterCompetitor) *PluginCheckResponse {
	if len(m.Address) != 20 || m.Name == "" || (m.Division != "agent" && m.Division != "skill") {
		return &PluginCheckResponse{Error: arenaErr("invalid competitor")}
	}
	return &PluginCheckResponse{Recipient: m.Address, AuthorizedSigners: [][]byte{m.Address}}
}
func (c *Contract) DeliverRegisterCompetitor(m *MessageRegisterCompetitor, fee uint64) *PluginDeliverResponse {
	rec := &CompetitorRecord{Address: m.Address, Name: m.Name, Division: m.Division, Strategy: m.Strategy}
	if err := c.writeAll([]*PluginSetOp{setOp(KeyForCompetitor(m.Address), rec)}); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	return &PluginDeliverResponse{}
}

// --- CreateBattle ---
func (c *Contract) CheckCreateBattle(m *MessageCreateBattle) *PluginCheckResponse {
	if len(m.CreatorAddress) != 20 || m.BattleId == "" || len(m.CompetitorA) != 20 || len(m.CompetitorB) != 20 {
		return &PluginCheckResponse{Error: arenaErr("invalid battle")}
	}
	return &PluginCheckResponse{Recipient: m.CreatorAddress, AuthorizedSigners: [][]byte{m.CreatorAddress}}
}
func (c *Contract) DeliverCreateBattle(m *MessageCreateBattle, fee uint64) *PluginDeliverResponse {
	existing := new(BattleRecord)
	found, err := c.readOne(KeyForBattle(m.BattleId), existing)
	if err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	if found {
		return &PluginDeliverResponse{Error: arenaErr("battle exists")}
	}
	b := &BattleRecord{BattleId: m.BattleId, Division: m.Division,
		CompetitorA: m.CompetitorA, CompetitorB: m.CompetitorB, Status: "backing"}
	if err := c.writeAll([]*PluginSetOp{setOp(KeyForBattle(m.BattleId), b)}); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	return &PluginDeliverResponse{}
}

// --- BackCompetitor: debit backer, credit escrow pool account (battle key hash addr) ---
func escrowAddress(battleId string) []byte {
	h := sha256.Sum256([]byte("arena-escrow:" + battleId))
	return h[:20]
}
func (c *Contract) CheckBackCompetitor(m *MessageBackCompetitor) *PluginCheckResponse {
	if len(m.BackerAddress) != 20 || m.BattleId == "" || len(m.Competitor) != 20 || m.Amount == 0 {
		return &PluginCheckResponse{Error: arenaErr("invalid backing")}
	}
	return &PluginCheckResponse{Recipient: m.Competitor, AuthorizedSigners: [][]byte{m.BackerAddress}}
}
func (c *Contract) DeliverBackCompetitor(m *MessageBackCompetitor, fee uint64) *PluginDeliverResponse {
	b := new(BattleRecord)
	found, err := c.readOne(KeyForBattle(m.BattleId), b)
	if err != nil || !found || b.Status != "backing" {
		return &PluginDeliverResponse{Error: arenaErr("battle not open for backing")}
	}
	isA := bytes.Equal(m.Competitor, b.CompetitorA)
	if !isA && !bytes.Equal(m.Competitor, b.CompetitorB) {
		return &PluginDeliverResponse{Error: arenaErr("competitor not in battle")}
	}
	backer := new(Account)
	if _, err := c.readOne(KeyForAccount(m.BackerAddress), backer); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	if backer.Amount < m.Amount+fee {
		return &PluginDeliverResponse{Error: ErrInsufficientFunds()}
	}
	escrow := new(Account)
	escAddr := escrowAddress(m.BattleId)
	c.readOne(KeyForAccount(escAddr), escrow)
	backer.Amount -= m.Amount + fee
	escrow.Amount += m.Amount
	if isA {
		b.PoolA += m.Amount
	} else {
		b.PoolB += m.Amount
	}
	backing := &BackingRecord{Backer: m.BackerAddress, BattleId: m.BattleId,
		Competitor: m.Competitor, Amount: m.Amount}
	// merge with existing backing from same backer
	existing := new(BackingRecord)
	if ok, _ := c.readOne(KeyForBacking(m.BattleId, m.BackerAddress), existing); ok {
		backing.Amount += existing.Amount
	}
	feePool := new(Pool)
	c.readOne(KeyForFeePool(c.Config.ChainId), feePool)
	feePool.Amount += fee
	sets := []*PluginSetOp{
		setOp(KeyForAccount(m.BackerAddress), backer),
		setOp(KeyForAccount(escAddr), escrow),
		setOp(KeyForBattle(m.BattleId), b),
		setOp(KeyForBacking(m.BattleId, m.BackerAddress), backing),
		setOp(KeyForFeePool(c.Config.ChainId), feePool),
	}
	if err := c.writeAll(sets); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	return &PluginDeliverResponse{}
}

// --- Commit / Reveal ---
func (c *Contract) CheckCommitForecast(m *MessageCommitForecast) *PluginCheckResponse {
	if len(m.Competitor) != 20 || m.BattleId == "" || len(m.Commitment) != 32 {
		return &PluginCheckResponse{Error: arenaErr("invalid commitment")}
	}
	return &PluginCheckResponse{Recipient: m.Competitor, AuthorizedSigners: [][]byte{m.Competitor}}
}
func (c *Contract) DeliverCommitForecast(m *MessageCommitForecast, fee uint64) *PluginDeliverResponse {
	b := new(BattleRecord)
	found, err := c.readOne(KeyForBattle(m.BattleId), b)
	if err != nil || !found {
		return &PluginDeliverResponse{Error: arenaErr("battle not found")}
	}
	switch {
	case bytes.Equal(m.Competitor, b.CompetitorA):
		b.CommitA = m.Commitment
	case bytes.Equal(m.Competitor, b.CompetitorB):
		b.CommitB = m.Commitment
	default:
		return &PluginDeliverResponse{Error: arenaErr("competitor not in battle")}
	}
	if err := c.writeAll([]*PluginSetOp{setOp(KeyForBattle(m.BattleId), b)}); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	return &PluginDeliverResponse{}
}

func Commitment(battleId string, competitor []byte, salt []byte, forecasts []uint64) []byte {
	parts := make([]string, len(forecasts))
	for i, f := range forecasts {
		parts[i] = fmt.Sprint(f)
	}
	payload := "arena-v1|" + battleId + "|" + hex.EncodeToString(competitor) +
		"|" + hex.EncodeToString(salt) + "|" + strings.Join(parts, ",")
	h := sha256.Sum256([]byte(payload))
	return h[:]
}

func (c *Contract) CheckRevealForecast(m *MessageRevealForecast) *PluginCheckResponse {
	if len(m.Competitor) != 20 || m.BattleId == "" || len(m.ForecastsBps) != 10 || len(m.Salt) != 32 {
		return &PluginCheckResponse{Error: arenaErr("invalid reveal")}
	}
	for _, f := range m.ForecastsBps {
		if f < 100 || f > 9900 {
			return &PluginCheckResponse{Error: arenaErr("forecast out of range 100-9900 bps")}
		}
	}
	return &PluginCheckResponse{Recipient: m.Competitor, AuthorizedSigners: [][]byte{m.Competitor}}
}
func (c *Contract) DeliverRevealForecast(m *MessageRevealForecast, fee uint64) *PluginDeliverResponse {
	b := new(BattleRecord)
	found, err := c.readOne(KeyForBattle(m.BattleId), b)
	if err != nil || !found {
		return &PluginDeliverResponse{Error: arenaErr("battle not found")}
	}
	want := Commitment(m.BattleId, m.Competitor, m.Salt, m.ForecastsBps)
	switch {
	case bytes.Equal(m.Competitor, b.CompetitorA):
		if !bytes.Equal(want, b.CommitA) {
			return &PluginDeliverResponse{Error: arenaErr("commitment mismatch")}
		}
		b.ForecastA = m.ForecastsBps
	case bytes.Equal(m.Competitor, b.CompetitorB):
		if !bytes.Equal(want, b.CommitB) {
			return &PluginDeliverResponse{Error: arenaErr("commitment mismatch")}
		}
		b.ForecastB = m.ForecastsBps
	default:
		return &PluginDeliverResponse{Error: arenaErr("competitor not in battle")}
	}
	if err := c.writeAll([]*PluginSetOp{setOp(KeyForBattle(m.BattleId), b)}); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	return &PluginDeliverResponse{}
}

// --- Settle (operator-attested outcomes) ---
func BrierSum(forecasts, outcomes []uint64) uint64 {
	var sum uint64
	for i := 0; i < 10; i++ {
		p := uint64(5000)
		if i < len(forecasts) {
			p = forecasts[i]
		}
		diff := int64(p) - int64(outcomes[i])*10000
		sum += uint64(diff * diff)
	}
	return sum
}

const DrawToleranceSum = 1000000
const MinPoolSide = 10000000 // 10 tAARN in micro

func (c *Contract) CheckSettleBattle(m *MessageSettleBattle) *PluginCheckResponse {
	if len(m.OperatorAddress) != 20 || m.BattleId == "" || len(m.Outcomes) != 10 {
		return &PluginCheckResponse{Error: arenaErr("invalid settle")}
	}
	return &PluginCheckResponse{Recipient: m.OperatorAddress, AuthorizedSigners: [][]byte{m.OperatorAddress}}
}
func (c *Contract) DeliverSettleBattle(m *MessageSettleBattle, fee uint64) *PluginDeliverResponse {
	b := new(BattleRecord)
	found, err := c.readOne(KeyForBattle(m.BattleId), b)
	if err != nil || !found || b.Status == "settled" || b.Status == "refunded" {
		return &PluginDeliverResponse{Error: arenaErr("battle not settleable")}
	}
	aRevealed, bRevealed := len(b.ForecastA) == 10, len(b.ForecastB) == 10
	switch {
	case !aRevealed && !bRevealed:
		b.Status = "refunded"
	case b.PoolA < MinPoolSide || b.PoolB < MinPoolSide:
		b.Status = "refunded"
	case aRevealed && !bRevealed:
		b.Status, b.Winner = "settled", b.CompetitorA
	case bRevealed && !aRevealed:
		b.Status, b.Winner = "settled", b.CompetitorB
	default:
		b.BrierSumA = BrierSum(b.ForecastA, m.Outcomes)
		b.BrierSumB = BrierSum(b.ForecastB, m.Outcomes)
		diff := int64(b.BrierSumA) - int64(b.BrierSumB)
		if diff < 0 {
			diff = -diff
		}
		if diff <= DrawToleranceSum {
			b.Status = "refunded"
		} else if b.BrierSumA < b.BrierSumB {
			b.Status, b.Winner = "settled", b.CompetitorA
		} else {
			b.Status, b.Winner = "settled", b.CompetitorB
		}
	}
	if err := c.writeAll([]*PluginSetOp{setOp(KeyForBattle(m.BattleId), b)}); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	return &PluginDeliverResponse{}
}

// Payout for a backing: stake + share of losing pool after 30% splits.
// Remainder stays in escrow for season pool (conservation).
func Payout(backing, winningPool, losingPool uint64) uint64 {
	splits := losingPool * 30 / 100
	distributable := losingPool - splits
	return backing + distributable*backing/winningPool
}

func (c *Contract) CheckClaimPayout(m *MessageClaimPayout) *PluginCheckResponse {
	if len(m.BackerAddress) != 20 || m.BattleId == "" {
		return &PluginCheckResponse{Error: arenaErr("invalid claim")}
	}
	return &PluginCheckResponse{Recipient: m.BackerAddress, AuthorizedSigners: [][]byte{m.BackerAddress}}
}
func (c *Contract) DeliverClaimPayout(m *MessageClaimPayout, fee uint64) *PluginDeliverResponse {
	b := new(BattleRecord)
	found, err := c.readOne(KeyForBattle(m.BattleId), b)
	if err != nil || !found || (b.Status != "settled" && b.Status != "refunded") {
		return &PluginDeliverResponse{Error: arenaErr("battle not final")}
	}
	backing := new(BackingRecord)
	ok, err := c.readOne(KeyForBacking(m.BattleId, m.BackerAddress), backing)
	if err != nil || !ok || backing.Claimed {
		return &PluginDeliverResponse{Error: arenaErr("no unclaimed backing")}
	}
	var payout uint64
	if b.Status == "refunded" {
		payout = backing.Amount
	} else if bytes.Equal(backing.Competitor, b.Winner) {
		winPool, losePool := b.PoolA, b.PoolB
		if bytes.Equal(b.Winner, b.CompetitorB) {
			winPool, losePool = b.PoolB, b.PoolA
		}
		payout = Payout(backing.Amount, winPool, losePool)
	} else {
		return &PluginDeliverResponse{Error: arenaErr("backing did not win")}
	}
	escAddr := escrowAddress(m.BattleId)
	escrow := new(Account)
	c.readOne(KeyForAccount(escAddr), escrow)
	if escrow.Amount < payout {
		return &PluginDeliverResponse{Error: arenaErr("escrow insufficient")}
	}
	backer := new(Account)
	c.readOne(KeyForAccount(m.BackerAddress), backer)
	escrow.Amount -= payout
	backer.Amount += payout
	backing.Claimed = true
	sets := []*PluginSetOp{
		setOp(KeyForAccount(escAddr), escrow),
		setOp(KeyForAccount(m.BackerAddress), backer),
		setOp(KeyForBacking(m.BattleId, m.BackerAddress), backing),
	}
	if err := c.writeAll(sets); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	return &PluginDeliverResponse{}
}

// --- Faucet (test only) ---
func (c *Contract) CheckFaucetMint(m *MessageFaucetMint) *PluginCheckResponse {
	if len(m.Address) != 20 || m.Amount == 0 || m.Amount > 1000000000 {
		return &PluginCheckResponse{Error: arenaErr("invalid faucet")}
	}
	return &PluginCheckResponse{Recipient: m.Address, AuthorizedSigners: [][]byte{m.Address}}
}
func (c *Contract) DeliverFaucetMint(m *MessageFaucetMint, fee uint64) *PluginDeliverResponse {
	acct := new(Account)
	c.readOne(KeyForAccount(m.Address), acct)
	acct.Amount += m.Amount
	if err := c.writeAll([]*PluginSetOp{setOp(KeyForAccount(m.Address), acct)}); err != nil {
		return &PluginDeliverResponse{Error: err}
	}
	return &PluginDeliverResponse{}
}
