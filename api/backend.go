package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// --- Persistence: JSON file store (Postgres swap-in later, same shapes) ---
type persisted struct {
	Competitors   []Competitor       `json:"competitors"`
	Battles       []*Battle          `json:"battles"`
	Balances      map[string]float64 `json:"balances"`
	Wallets       map[string]string  `json:"wallets"`
	Users         map[string]*User   `json:"users"`
	IndexedTxs    []IndexedTx        `json:"indexedTxs"`
	IndexedHeight uint64             `json:"indexedHeight"`
}

type User struct {
	Username string `json:"username"`
	PassHash string `json:"passHash"` // sha256(salt+password), salt=username
	Created  string `json:"created"`
}

type IndexedTx struct {
	Height uint64 `json:"height"`
	Hash   string `json:"hash"`
	Type   string `json:"type"`
	Sender string `json:"sender"`
}

var dataFile = envOr("ARENA_DATA", "arena-data.json")

func (s *Store) save() {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.MarshalIndent(persisted{s.competitors, s.battles, s.balances,
		s.wallets, s.users, s.indexedTxs, s.indexedHeight}, "", "  ")
	tmp := dataFile + ".tmp"
	if os.WriteFile(tmp, b, 0644) == nil {
		os.Rename(tmp, dataFile)
	}
}

func (s *Store) load() {
	b, err := os.ReadFile(dataFile)
	if err != nil {
		return
	}
	var p persisted
	if json.Unmarshal(b, &p) != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.Competitors != nil {
		s.competitors = p.Competitors
	}
	if p.Battles != nil {
		s.battles = p.Battles
	}
	if p.Balances != nil {
		s.balances = p.Balances
	}
	if p.Wallets != nil {
		s.wallets = p.Wallets
	}
	if p.Users != nil {
		s.users = p.Users
	}
	// dedupe by hash (older builds re-indexed on restart)
	seen := map[string]bool{}
	for _, tx := range p.IndexedTxs {
		if !seen[tx.Hash] {
			seen[tx.Hash] = true
			s.indexedTxs = append(s.indexedTxs, tx)
			if tx.Height > s.indexedHeight {
				s.indexedHeight = tx.Height
			}
		}
	}
	if p.IndexedHeight > s.indexedHeight {
		s.indexedHeight = p.IndexedHeight
	}
}

// --- Auth: register/login with bearer session tokens ---
func passHash(username, password string) string {
	h := sha256.Sum256([]byte(username + ":" + password))
	return hex.EncodeToString(h[:])
}

func (s *Store) authHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Username, Password string }
		json.NewDecoder(r.Body).Decode(&req)
		if len(req.Username) < 3 || len(req.Password) < 6 {
			writeJSON(w, 400, map[string]string{"error": "username 3+ chars, password 6+ chars"})
			return
		}
		s.mu.Lock()
		if _, exists := s.users[req.Username]; exists {
			s.mu.Unlock()
			writeJSON(w, 409, map[string]string{"error": "username taken"})
			return
		}
		s.users[req.Username] = &User{req.Username, passHash(req.Username, req.Password),
			time.Now().UTC().Format(time.RFC3339)}
		if _, ok := s.balances[req.Username]; !ok {
			s.balances[req.Username] = 1000
		}
		s.mu.Unlock()
		go s.save()
		writeJSON(w, 201, map[string]any{"username": req.Username, "balanceTaarn": 1000})
	})
	mux.HandleFunc("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Username, Password string }
		json.NewDecoder(r.Body).Decode(&req)
		s.mu.Lock()
		u, ok := s.users[req.Username]
		s.mu.Unlock()
		if !ok || u.PassHash != passHash(req.Username, req.Password) {
			writeJSON(w, 401, map[string]string{"error": "invalid credentials"})
			return
		}
		tok := make([]byte, 24)
		rand.Read(tok)
		token := hex.EncodeToString(tok)
		s.mu.Lock()
		s.sessions[token] = req.Username
		s.mu.Unlock()
		writeJSON(w, 200, map[string]string{"token": token, "username": req.Username})
	})
}

// --- Indexer: read every block's txs from node into store ---
func (s *Store) indexBlocks() {
	for {
		height, ok := nodeHeight()
		if !ok {
			time.Sleep(5 * time.Second)
			continue
		}
		s.mu.Lock()
		from := s.indexedHeight
		s.mu.Unlock()
		for h := from + 1; h <= height; h++ {
			txs := fetchBlockTxs(h)
			s.mu.Lock()
			existing := map[string]bool{}
			for _, e := range s.indexedTxs {
				existing[e.Hash] = true
			}
			for _, tx := range txs {
				if !existing[tx.Hash] {
					s.indexedTxs = append(s.indexedTxs, tx)
				}
			}
			s.indexedHeight = h
			s.mu.Unlock()
		}
		if height > from {
			go s.save()
		}
		time.Sleep(4 * time.Second)
	}
}

func fetchBlockTxs(height uint64) []IndexedTx {
	client := &http.Client{Timeout: 5 * time.Second}
	body, _ := json.Marshal(map[string]uint64{"height": height})
	resp, err := client.Post(nodeRPC+"/v1/query/txs-by-height", "application/json",
		bytes.NewReader(body))
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	var page struct {
		Results []struct {
			Sender      string `json:"sender"`
			MessageType string `json:"messageType"`
			Height      uint64 `json:"height"`
			TxHash      string `json:"txHash"`
		} `json:"results"`
	}
	if json.NewDecoder(resp.Body).Decode(&page) != nil {
		return nil
	}
	out := []IndexedTx{}
	for _, r := range page.Results {
		out = append(out, IndexedTx{r.Height, r.TxHash, r.MessageType, r.Sender})
	}
	return out
}

// --- Price feed: median of Binance, Coinbase, Kraken ---
func fetchPrice(url string, parse func([]byte) (float64, error)) (float64, error) {
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	return parse(buf.Bytes())
}

func medianPrice(asset string) (float64, map[string]float64, error) {
	prices := map[string]float64{}
	sources := []struct {
		name, url string
		parse     func([]byte) (float64, error)
	}{
		{"binance", "https://api.binance.com/api/v3/ticker/price?symbol=" + asset + "USDT",
			func(b []byte) (float64, error) {
				var v struct{ Price string }
				err := json.Unmarshal(b, &v)
				f, _ := strconv.ParseFloat(v.Price, 64)
				return f, err
			}},
		{"coinbase", "https://api.coinbase.com/v2/prices/" + asset + "-USD/spot",
			func(b []byte) (float64, error) {
				var v struct {
					Data struct{ Amount string }
				}
				err := json.Unmarshal(b, &v)
				f, _ := strconv.ParseFloat(v.Data.Amount, 64)
				return f, err
			}},
		{"kraken", "https://api.kraken.com/0/public/Ticker?pair=" + asset + "USD",
			func(b []byte) (float64, error) {
				var v struct {
					Result map[string]struct {
						C []string `json:"c"`
					}
				}
				if err := json.Unmarshal(b, &v); err != nil {
					return 0, err
				}
				for _, r := range v.Result {
					if len(r.C) > 0 {
						return strconv.ParseFloat(r.C[0], 64)
					}
				}
				return 0, fmt.Errorf("no kraken result")
			}},
	}
	vals := []float64{}
	for _, src := range sources {
		if p, err := fetchPrice(src.url, src.parse); err == nil && p > 0 {
			prices[src.name] = p
			vals = append(vals, p)
		}
	}
	if len(vals) < 2 {
		return 0, prices, fmt.Errorf("price feed failure: only %d sources", len(vals))
	}
	sort.Float64s(vals)
	if len(vals) == 2 {
		return (vals[0] + vals[1]) / 2, prices, nil
	}
	return vals[1], prices, nil
}

func priceHandler(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"time": time.Now().UTC().Format(time.RFC3339)}
	for _, asset := range []string{"BTC", "ETH"} {
		median, sources, err := medianPrice(asset)
		if err != nil {
			out[asset] = map[string]any{"error": err.Error(), "sources": sources}
		} else {
			out[asset] = map[string]any{"medianUsd": median, "sources": sources}
		}
	}
	writeJSON(w, 200, out)
}

// Daily questions generated from live median prices (±1%, ±2.5% thresholds)
func dailyQuestions() ([]string, error) {
	btc, _, err := medianPrice("BTC")
	if err != nil {
		return nil, err
	}
	eth, _, err := medianPrice("ETH")
	if err != nil {
		return nil, err
	}
	q := []string{}
	for _, pct := range []float64{-2.5, -1, 0, 1, 2.5} {
		q = append(q, fmt.Sprintf("BTC above $%.0f at tomorrow 07:00 UTC?", btc*(1+pct/100)))
	}
	for _, pct := range []float64{-2.5, -1, 0, 1, 2.5} {
		q = append(q, fmt.Sprintf("ETH above $%.0f at tomorrow 07:00 UTC?", eth*(1+pct/100)))
	}
	return q, nil
}

// --- Agent runner: webhook agents ---
func runWebhookAgent(url string, questions []string) ([]float64, error) {
	body, _ := json.Marshal(map[string]any{"questions": questions,
		"deadlineSeconds": 120, "format": "probabilities 1-99"})
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out struct {
		Forecasts []float64 `json:"forecasts"`
	}
	if json.NewDecoder(resp.Body).Decode(&out) != nil || len(out.Forecasts) != len(questions) {
		return nil, fmt.Errorf("agent must return %d forecasts", len(questions))
	}
	for i, f := range out.Forecasts {
		if f < 1 {
			out.Forecasts[i] = 1
		}
		if f > 99 {
			out.Forecasts[i] = 99
		}
	}
	return out.Forecasts, nil
}

var _ = strings.TrimSpace
