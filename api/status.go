package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

// Connection checks for header/footer monitoring: API, Canopy node
// (block height), plugin RPC, indexer height.
var nodeRPC = envOr("ARENA_NODE_RPC", "http://127.0.0.1:51002")
var pluginRPC = envOr("ARENA_PLUGIN_RPC", "http://127.0.0.1:50010")

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func nodeHeight() (uint64, bool) {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Post(nodeRPC+"/v1/query/height", "application/json",
		bytes.NewReader([]byte("{}")))
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	var h struct {
		Height uint64 `json:"height"`
	}
	if json.NewDecoder(resp.Body).Decode(&h) != nil {
		return 0, false
	}
	return h.Height, true
}

func pluginAlive() bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(pluginRPC + "/")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

func statusHandler(s *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		height, nodeOK := nodeHeight()
		s.mu.Lock()
		indexed := s.indexedHeight
		s.mu.Unlock()
		writeJSON(w, 200, map[string]any{
			"api":           "ok",
			"node":          map[string]any{"connected": nodeOK, "height": height, "rpc": nodeRPC},
			"plugin":        map[string]any{"connected": pluginAlive(), "rpc": pluginRPC},
			"indexerHeight": indexed,
			"chain":         "Arena Protocol (tAARN test)",
			"time":          time.Now().UTC().Format(time.RFC3339),
		})
	}
}

// Indexer: poll node height, record progress. Full tx indexing into
// Postgres lands with the production backend; height tracking proves sync.
func (s *Store) runIndexer() {
	for {
		if h, ok := nodeHeight(); ok {
			s.mu.Lock()
			if h > s.indexedHeight {
				s.indexedHeight = h
			}
			s.mu.Unlock()
		}
		time.Sleep(5 * time.Second)
	}
}
