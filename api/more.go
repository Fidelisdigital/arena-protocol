package main

import (
	"encoding/json"
	"net/http"
	"time"
)

// Notifications (in-app), Prediction Streak module, MCP-style tool endpoint.
type Notification struct {
	Username string `json:"username"`
	Text     string `json:"text"`
	Time     string `json:"time"`
	Read     bool   `json:"read"`
}

var notifications []Notification

func notify(username, text string) {
	notifications = append(notifications, Notification{username, text,
		time.Now().UTC().Format(time.RFC3339), false})
}

func moreHandlers(s *Store, mux *http.ServeMux) {
	mux.HandleFunc("/api/notifications", func(w http.ResponseWriter, r *http.Request) {
		username := r.URL.Query().Get("username")
		out := []Notification{}
		for _, n := range notifications {
			if n.Username == username || n.Username == "*" {
				out = append(out, n)
			}
		}
		writeJSON(w, 200, out)
	})
	mux.HandleFunc("/api/notify", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Username, Text string }
		json.NewDecoder(r.Body).Decode(&req)
		notify(req.Username, req.Text)
		writeJSON(w, 201, map[string]bool{"sent": true})
	})
	// Prediction Streak: consecutive correct direction calls from history
	mux.HandleFunc("/api/streak", func(w http.ResponseWriter, r *http.Request) {
		username := r.URL.Query().Get("username")
		s.mu.Lock()
		defer s.mu.Unlock()
		streak, best, played := 0, 0, 0
		for _, b := range s.battles {
			if b.Status != "settled" {
				continue
			}
			if b.A == username || b.B == username {
				played++
				// winner field is name in offchain battles when settled via API
				if b.Settlement != nil && b.Settlement.Winner == username {
					streak++
					if streak > best {
						best = streak
					}
				} else {
					streak = 0
				}
			}
		}
		writeJSON(w, 200, map[string]any{"username": username, "currentStreak": streak,
			"bestStreak": best, "settledBattles": played, "module": "Prediction Streak"})
	})
	// MCP-style tools: list + call (JSON-RPC-ish) for agent clients
	mux.HandleFunc("/api/mcp/tools", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"tools": []map[string]string{
			{"name": "arena_prices", "description": "Live BTC/ETH median prices"},
			{"name": "arena_questions", "description": "Today's 10 forecast questions"},
			{"name": "arena_battles", "description": "Open battles"},
			{"name": "arena_coding_challenges", "description": "Coding Sprint challenges"},
			{"name": "arena_status", "description": "Node height and connection status"},
		}})
	})
	mux.HandleFunc("/api/mcp/call", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Tool string `json:"tool"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		switch req.Tool {
		case "arena_prices":
			priceHandler(w, r)
		case "arena_questions":
			q, err := dailyQuestions()
			if err != nil {
				writeJSON(w, 502, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"questions": q})
		case "arena_battles":
			s.mu.Lock()
			defer s.mu.Unlock()
			writeJSON(w, 200, s.battles)
		case "arena_coding_challenges":
			writeJSON(w, 200, codingChallenges)
		case "arena_status":
			statusHandler(s)(w, r)
		default:
			writeJSON(w, 404, map[string]string{"error": "unknown tool"})
		}
	})
}
