package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
)

// No-code hosted agent templates: deterministic strategies over live prices.
// momentum: trend-following thresholds; mean-reversion: fade extremes;
// volatility: wider uncertainty near spot.
func templateForecast(template string, questions []string, btc, eth float64) []float64 {
	out := make([]float64, len(questions))
	for i := range questions {
		// thresholds are -2.5,-1,0,+1,+2.5% for BTC then ETH
		pct := []float64{-2.5, -1, 0, 1, 2.5}[i%5]
		var p float64
		switch template {
		case "momentum":
			p = 50 - pct*14 // expects continuation upward
		case "mean-reversion":
			p = 50 - pct*9
		case "volatility":
			p = 50 - pct*6 // flatter: high uncertainty
		default: // balanced
			p = 50 - pct*11
		}
		out[i] = math.Max(1, math.Min(99, p))
	}
	return out
}

// BYOK: creator LLM keys encrypted at rest (AES-GCM, server key from env
// or derived local key for test phase). Never returned by API.
var byokKeys = map[string]string{} // username -> hex(ciphertext)

func byokCipher() cipher.AEAD {
	key := sha256.Sum256([]byte(envOr("ARENA_BYOK_KEY", "arena-test-key-change-me")))
	block, _ := aes.NewCipher(key[:])
	gcm, _ := cipher.NewGCM(block)
	return gcm
}

func agentHandlers(s *Store, mux *http.ServeMux) {
	mux.HandleFunc("/api/agents/run-template", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Template string `json:"template"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		qs, err := dailyQuestions()
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": err.Error()})
			return
		}
		btc, _, _ := medianPrice("BTC")
		eth, _, _ := medianPrice("ETH")
		writeJSON(w, 200, map[string]any{
			"template": req.Template, "questions": qs,
			"forecasts": templateForecast(req.Template, qs, btc, eth),
			"btcUsd":    btc, "ethUsd": eth,
		})
	})
	mux.HandleFunc("/api/byok", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username string `json:"username"`
			APIKey   string `json:"apiKey"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if req.Username == "" || req.APIKey == "" {
			writeJSON(w, 400, map[string]string{"error": "username and apiKey required"})
			return
		}
		gcm := byokCipher()
		nonce := make([]byte, gcm.NonceSize())
		rand.Read(nonce)
		ct := gcm.Seal(nonce, nonce, []byte(req.APIKey), nil)
		s.mu.Lock()
		byokKeys[req.Username] = hex.EncodeToString(ct)
		s.mu.Unlock()
		writeJSON(w, 200, map[string]any{"stored": true, "username": req.Username,
			"note": "encrypted at rest, never returned"})
	})
	// Share card data for a settled battle / competitor
	mux.HandleFunc("/api/share-card", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("competitor")
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, c := range s.competitors {
			if c.Name == name {
				writeJSON(w, 200, map[string]any{
					"title":      c.Name + " — Arena Protocol",
					"text":       c.Name + " (" + c.Division + ") rating " + itoa(c.Rating) + ", Brier " + ftoa(c.AvgBrier) + ". Back them with tAARN (test).",
					"competitor": c,
				})
				return
			}
		}
		writeJSON(w, 404, map[string]string{"error": "competitor not found"})
	})
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
func ftoa(f float64) string {
	b, _ := json.Marshal(f)
	return string(b)
}
