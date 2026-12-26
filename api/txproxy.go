package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// Signed-tx proxy: browser signs, API forwards to node. Private keys
// never reach the API; admin RPC is never exposed.
func txProxyHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/api/tx/submit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 65536))
		if err != nil || !json.Valid(body) {
			writeJSON(w, 400, map[string]string{"error": "invalid tx json"})
			return
		}
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Post(nodeRPC+"/v1/tx", "application/json", bytes.NewReader(body))
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": "node unreachable"})
			return
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(out)
	})
	mux.HandleFunc("/api/tx/status", func(w http.ResponseWriter, r *http.Request) {
		hash := r.URL.Query().Get("hash")
		if hash == "" {
			writeJSON(w, 400, map[string]string{"error": "hash required"})
			return
		}
		client := &http.Client{Timeout: 5 * time.Second}
		body, _ := json.Marshal(map[string]string{"hash": hash})
		resp, err := client.Post(nodeRPC+"/v1/query/tx-by-hash", "application/json",
			bytes.NewReader(body))
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": "node unreachable"})
			return
		}
		defer resp.Body.Close()
		var q struct {
			Height    uint64 `json:"height"`
			Committed bool   `json:"committed"`
			Error     string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&q)
		state := "pending"
		if q.Committed {
			state = "confirmed"
		} else if q.Error != "" {
			state = "pending" // not found yet = still in mempool / not included
		}
		writeJSON(w, 200, map[string]any{"hash": hash, "state": state, "height": q.Height})
	})
	mux.HandleFunc("/api/chain/account", func(w http.ResponseWriter, r *http.Request) {
		addr := r.URL.Query().Get("address")
		client := &http.Client{Timeout: 5 * time.Second}
		body, _ := json.Marshal(map[string]string{"address": addr})
		resp, err := client.Post(nodeRPC+"/v1/query/account", "application/json",
			bytes.NewReader(body))
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": "node unreachable"})
			return
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	})
}
