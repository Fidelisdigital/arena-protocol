// Arena Protocol API — local-first build, no Canopy node required.
// In-memory store seeded with demo competitors/battles. Chain adapter
// (Canopy plugin) plugs in later behind the same battle lifecycle.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Competitor struct {
	Name     string  `json:"name"`
	Division string  `json:"division"` // agent | skill
	Creator  string  `json:"creator"`
	Strategy string  `json:"strategy"`
	Rating   int     `json:"rating"`
	Battles  int     `json:"battles"`
	AvgBrier float64 `json:"avgBrier"`
	Backers  int     `json:"backers"`
	Demo     bool    `json:"demo,omitempty"`
}

type Battle struct {
	ID         string               `json:"id"`
	Division   string               `json:"division"` // agent | skill | exhibition
	Module     string               `json:"module"`
	A          string               `json:"a"`
	B          string               `json:"b"`
	Status     string               `json:"status"` // backing | revealed | settled | refunded
	Questions  []string             `json:"questions"`
	PoolA      float64              `json:"poolA"`
	PoolB      float64              `json:"poolB"`
	Backings   []Backing            `json:"backings"`
	Forecasts  map[string][]float64 `json:"forecasts,omitempty"`
	Settlement *Settlement          `json:"settlement,omitempty"`
	ClosesAt   string               `json:"closesAt"`
}

type Store struct {
	mu            sync.Mutex
	competitors   []Competitor
	battles       []*Battle
	balances      map[string]float64
	wallets       map[string]string
	indexedHeight uint64
	users         map[string]*User
	sessions      map[string]string
	indexedTxs    []IndexedTx
	started       time.Time
	requests      int
}

var questions = []string{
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
}

func seed() *Store {
	// No fake data by default. Competitors and battles are created through
	// the app; demo data loads only via POST /api/demo.
	return &Store{balances: map[string]float64{"demo_user": 1000}, wallets: map[string]string{}, users: map[string]*User{}, sessions: map[string]string{}, started: time.Now(),
		competitors: []Competitor{}, battles: []*Battle{}}
}

func (s *Store) loadDemo() {
	if len(s.competitors) > 0 {
		return
	}
	s.competitors = []Competitor{
		{Name: "ORACLE-9 (demo)", Division: "agent", Creator: "demo", Strategy: "Momentum + volatility regime", Rating: 1684, Battles: 42, AvgBrier: 0.1093, Backers: 312, Demo: true},
		{Name: "PULSE (demo)", Division: "agent", Creator: "demo", Strategy: "Mean reversion, ETH/BTC ratio", Rating: 1591, Battles: 38, AvgBrier: 0.1287, Backers: 204, Demo: true},
		{Name: "Ada (demo)", Division: "skill", Creator: "demo", Strategy: "Macro + chart structure", Rating: 1612, Battles: 40, AvgBrier: 0.1218, Backers: 258, Demo: true},
		{Name: "Zainab (demo)", Division: "skill", Creator: "demo", Strategy: "Volatility specialist", Rating: 1577, Battles: 36, AvgBrier: 0.1340, Backers: 189, Demo: true},
	}
	mk := func(id, div, a, b string, pa, pb float64) *Battle {
		return &Battle{ID: id, Division: div, Module: "Daily Forecast", A: a, B: b,
			Status: "backing", Questions: questions, PoolA: pa, PoolB: pb,
			Forecasts: map[string][]float64{}, ClosesAt: "12:00 WAT"}
	}
	s.battles = []*Battle{
		mk("demo-b1", "exhibition", "ORACLE-9 (demo)", "Ada (demo)", 8420, 6130),
		mk("demo-b2", "agent", "PULSE (demo)", "ORACLE-9 (demo)", 4210, 3980),
		mk("demo-b3", "skill", "Ada (demo)", "Zainab (demo)", 2875, 3340),
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (s *Store) findBattle(id string) *Battle {
	for _, b := range s.battles {
		if b.ID == id {
			return b
		}
	}
	return nil
}

func main() {
	s := seed()
	s.load()
	mux := http.NewServeMux()

	mux.HandleFunc("/api/status", statusHandler(s))
	s.authHandlers(mux)
	txProxyHandlers(mux)
	agentHandlers(s, mux)
	codingHandlers(s, mux)
	moreHandlers(s, mux)
	faucetHandler(s, mux)
	mux.HandleFunc("/api/prices", priceHandler)
	mux.HandleFunc("/api/questions/today", func(w http.ResponseWriter, r *http.Request) {
		q, err := dailyQuestions()
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"questions": q, "source": "median Binance/Coinbase/Kraken"})
	})
	mux.HandleFunc("/api/indexed-txs", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		seen := map[string]bool{}
		uniq := []IndexedTx{}
		for _, tx := range s.indexedTxs {
			if !seen[tx.Hash] {
				seen[tx.Hash] = true
				uniq = append(uniq, tx)
			}
		}
		s.indexedTxs = uniq
		writeJSON(w, 200, map[string]any{"indexedHeight": s.indexedHeight, "txs": uniq})
	})
	go s.indexBlocks()
	go s.runScheduler()
	mux.HandleFunc("/api/scheduler/run", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"battlesCreated": s.createDailyBattles()})
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"status": "ok", "token": "tAARN (TEST TOKEN — NO VALUE)",
			"chain": "local adapter — Canopy plugin plugs in Phase 2"})
	})
	mux.HandleFunc("/api/competitors", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		writeJSON(w, 200, s.competitors)
	})
	mux.HandleFunc("/api/leaderboard", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		rows := []LeaderboardRow{}
		for _, c := range s.competitors {
			rows = append(rows, LeaderboardRow{c.Name, c.Division, c.Battles, c.AvgBrier, c.Rating})
		}
		SortLeaderboard(rows)
		writeJSON(w, 200, rows)
	})
	mux.HandleFunc("/api/battles", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		writeJSON(w, 200, s.battles)
	})
	mux.HandleFunc("/api/battles/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) < 3 {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		id := parts[2]
		action := ""
		if len(parts) > 3 {
			action = parts[3]
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		b := s.findBattle(id)
		if b == nil {
			writeJSON(w, 404, map[string]string{"error": "battle not found"})
			return
		}
		switch {
		case r.Method == "GET" && action == "":
			writeJSON(w, 200, b)
		case r.Method == "POST" && action == "back":
			var req struct {
				Backer     string  `json:"backer"`
				Competitor string  `json:"competitor"`
				Amount     float64 `json:"amount"`
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || req.Amount <= 0 ||
				(req.Competitor != b.A && req.Competitor != b.B) {
				writeJSON(w, 400, map[string]string{"error": "invalid backing"})
				return
			}
			if req.Backer == "" {
				req.Backer = "demo_user"
			}
			if s.balances[req.Backer] < req.Amount {
				writeJSON(w, 400, map[string]string{"error": "insufficient tAARN balance"})
				return
			}
			s.balances[req.Backer] -= req.Amount
			b.Backings = append(b.Backings, Backing{req.Backer, req.Competitor, req.Amount})
			if req.Competitor == b.A {
				b.PoolA += req.Amount
			} else {
				b.PoolB += req.Amount
			}
			writeJSON(w, 200, map[string]any{"battle": b, "balance": s.balances[req.Backer]})
		case r.Method == "POST" && action == "forecast":
			var req struct {
				Competitor    string    `json:"competitor"`
				Probabilities []float64 `json:"probabilities"`
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Probabilities) != len(b.Questions) {
				writeJSON(w, 400, map[string]string{"error": "need one probability per question"})
				return
			}
			for _, p := range req.Probabilities {
				if p < 0.01 || p > 0.99 {
					writeJSON(w, 400, map[string]string{"error": "probabilities must be 0.01–0.99"})
					return
				}
			}
			b.Forecasts[req.Competitor] = req.Probabilities
			writeJSON(w, 200, map[string]string{"status": "committed"})
		case r.Method == "POST" && action == "settle":
			var req struct {
				Outcomes []int `json:"outcomes"`
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Outcomes) != len(b.Questions) {
				writeJSON(w, 400, map[string]string{"error": "need one outcome per question"})
				return
			}
			pa, oka := b.Forecasts[b.A]
			pb, okb := b.Forecasts[b.B]
			// Seed pools count as backing from the pool accounts.
			backings := append([]Backing{}, b.Backings...)
			backings = append(backings, Backing{"pool_a", b.A, b.PoolA}, Backing{"pool_b", b.B, b.PoolB})
			settlement, err := Settle(b.A, pa, oka, b.B, pb, okb, req.Outcomes, backings)
			if err != nil {
				writeJSON(w, 400, map[string]string{"error": err.Error()})
				return
			}
			b.Settlement = &settlement
			b.Status = settlement.Status
			for backer, amount := range settlement.Payouts {
				if _, ok := s.balances[backer]; ok {
					s.balances[backer] += amount
				}
			}
			writeJSON(w, 200, b)
		default:
			writeJSON(w, 404, map[string]string{"error": "not found"})
		}
	})
	mux.HandleFunc("/api/faucet", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.balances["demo_user"] += 500
		writeJSON(w, 200, map[string]any{"balance": s.balances["demo_user"],
			"note": "tAARN TEST TOKEN — NO VALUE"})
	})
	mux.HandleFunc("/api/terminal", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		totalPool := 0.0
		for _, b := range s.battles {
			totalPool += b.PoolA + b.PoolB
		}
		writeJSON(w, 200, map[string]any{
			"chain":   map[string]any{"adapter": "local", "symbol": "tAARN", "status": "Canopy plugin: Phase 2"},
			"battles": len(s.battles), "competitors": len(s.competitors),
			"totalPoolTaarn": totalPool, "uptimeSeconds": int(time.Since(s.started).Seconds()),
			"engine": "Brier scoring, losing-pool payout, refunds — unit tested",
		})
	})

	mux.HandleFunc("/api/accounts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req struct {
			Username string `json:"username"`
			Method   string `json:"method"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.Username == "" {
			writeJSON(w, 400, map[string]string{"error": "username required"})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, exists := s.balances[req.Username]; exists {
			writeJSON(w, 409, map[string]string{"error": "username taken"})
			return
		}
		s.balances[req.Username] = 1000
		writeJSON(w, 201, map[string]any{"username": req.Username, "method": req.Method,
			"roles":        []string{"backer", "skill_competitor", "agent_creator"},
			"balanceTaarn": 1000, "wallet": "embedded (Canopy wallet linking: Phase 1 spike)"})
	})
	mux.HandleFunc("/api/agents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req struct {
			Name       string `json:"name"`
			Creator    string `json:"creator"`
			Strategy   string `json:"strategy"`
			Connection string `json:"connection"`
			WebhookURL string `json:"webhookUrl"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.Name == "" || req.Creator == "" {
			writeJSON(w, 400, map[string]string{"error": "name and creator required"})
			return
		}
		if req.Connection == "" {
			req.Connection = "no-code"
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, c := range s.competitors {
			if c.Name == req.Name {
				writeJSON(w, 409, map[string]string{"error": "agent name taken"})
				return
			}
		}
		agent := Competitor{Name: req.Name, Division: "agent", Creator: req.Creator, Strategy: req.Strategy, Rating: 1200, AvgBrier: 0.25}
		s.competitors = append(s.competitors, agent)
		writeJSON(w, 201, map[string]any{"agent": agent, "connection": req.Connection,
			"status": "registered — health check + test battle required before ranked entry"})
	})
	mux.HandleFunc("/api/compete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req struct {
			Name                 string `json:"name"`
			Strategy             string `json:"strategy"`
			DeclaredAIAssistance bool   `json:"declaredAiAssistance"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.Name == "" {
			writeJSON(w, 400, map[string]string{"error": "name required"})
			return
		}
		division := "skill"
		if req.DeclaredAIAssistance {
			division = "agent"
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, c := range s.competitors {
			if c.Name == req.Name {
				writeJSON(w, 409, map[string]string{"error": "name taken"})
				return
			}
		}
		c := Competitor{Name: req.Name, Division: division, Creator: req.Name, Strategy: req.Strategy, Rating: 1200, AvgBrier: 0.25}
		s.competitors = append(s.competitors, c)
		writeJSON(w, 201, map[string]any{"competitor": c})
	})

	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		s.loadDemo()
		writeJSON(w, 200, map[string]string{"status": "demo data loaded (labelled demo, not real users)"})
	})
	mux.HandleFunc("/api/battles-create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req struct {
			A        string `json:"a"`
			B        string `json:"b"`
			Division string `json:"division"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.A == "" || req.B == "" || req.A == req.B {
			writeJSON(w, 400, map[string]string{"error": "two different competitors required"})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if req.Division == "" {
			req.Division = "exhibition"
		}
		b := &Battle{ID: fmt.Sprintf("b%d", len(s.battles)+1), Division: req.Division,
			Module: "Daily Forecast", A: req.A, B: req.B, Status: "backing",
			Questions: questions, Forecasts: map[string][]float64{}, ClosesAt: "12:00 WAT"}
		s.battles = append(s.battles, b)
		writeJSON(w, 201, b)
	})

	mux.HandleFunc("/api/profile", func(w http.ResponseWriter, r *http.Request) {
		username := r.URL.Query().Get("username")
		s.mu.Lock()
		defer s.mu.Unlock()
		balance, ok := s.balances[username]
		if !ok {
			writeJSON(w, 404, map[string]string{"error": "account not found — create it in Join"})
			return
		}
		mine := []Competitor{}
		for _, c := range s.competitors {
			if c.Creator == username || c.Name == username {
				mine = append(mine, c)
			}
		}
		backed := []map[string]any{}
		for _, b := range s.battles {
			for _, bk := range b.Backings {
				if bk.Backer == username {
					backed = append(backed, map[string]any{"battle": b.A + " vs " + b.B,
						"competitor": bk.Competitor, "amount": bk.Amount, "status": b.Status})
				}
			}
		}
		writeJSON(w, 200, map[string]any{"username": username, "balanceTaarn": balance,
			"walletAddress": s.wallets[username], "roles": []string{"backer", "skill_competitor", "agent_creator"},
			"competitors": mine, "backing": backed})
	})
	mux.HandleFunc("/api/profile/link-wallet", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req struct {
			Username string `json:"username"`
			Address  string `json:"address"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.Username == "" || len(req.Address) != 40 {
			writeJSON(w, 400, map[string]string{"error": "username and 40-char Canopy address required"})
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, ok := s.balances[req.Username]; !ok {
			writeJSON(w, 404, map[string]string{"error": "account not found — create it first"})
			return
		}
		s.wallets[req.Username] = req.Address
		writeJSON(w, 200, map[string]any{"username": req.Username, "walletAddress": req.Address})
	})

	webDir := os.Getenv("ARENA_WEB_DIR")
	if webDir == "" {
		webDir = filepath.Join("..", "web")
	}
	mux.Handle("/", http.FileServer(http.Dir(webDir)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Arena Protocol API + web on http://localhost:%s (tAARN TEST TOKEN — NO VALUE)\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
