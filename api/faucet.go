package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// Operator faucet (test phase): funded operator account sends tAARN to a
// browser wallet. A zero-balance wallet cannot pay its own first tx fee,
// so the operator sponsors the first claim. Operator key is the public
// local test vector — replace with a real operator key before testnet.
var operatorSeed, _ = hex.DecodeString("0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20")

func varintBytes(n uint64) []byte {
	var out []byte
	for n > 0x7f {
		out = append(out, byte(n&0x7f)|0x80)
		n >>= 7
	}
	return append(out, byte(n))
}
func fieldBytes(f int, d []byte) []byte {
	out := varintBytes(uint64(f<<3 | 2))
	out = append(out, varintBytes(uint64(len(d)))...)
	return append(out, d...)
}
func fieldUint(f int, n uint64) []byte {
	if n == 0 {
		return nil
	}
	out := varintBytes(uint64(f << 3))
	return append(out, varintBytes(n)...)
}

func faucetHandler(s *Store, mux *http.ServeMux) {
	mux.HandleFunc("/api/faucet/claim", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Address string `json:"address"`
			Amount  uint64 `json:"amount"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if len(req.Address) != 40 {
			writeJSON(w, 400, map[string]string{"error": "wallet address required (create wallet first)"})
			return
		}
		if req.Amount == 0 || req.Amount > 100000000 {
			req.Amount = 50000000
		}
		priv := ed25519.NewKeyFromSeed(operatorSeed)
		pub := priv.Public().(ed25519.PublicKey)
		addrHash := sha256.Sum256(pub)
		from := addrHash[:20]
		to, _ := hex.DecodeString(req.Address)
		// current height + operator nonce
		node := envOr("ARENA_NODE_RPC", "http://127.0.0.1:51002")
		height := uint64(1)
		if resp, err := http.Post(node+"/v1/query/height", "application/json", bytes.NewReader([]byte("{}"))); err == nil {
			var h struct{ Height uint64 }
			json.NewDecoder(resp.Body).Decode(&h)
			resp.Body.Close()
			height = h.Height
		}
		nonce := uint64(1)
		acctReq, _ := json.Marshal(map[string]string{"address": hex.EncodeToString(from)})
		if resp, err := http.Post(node+"/v1/query/account", "application/json", bytes.NewReader(acctReq)); err == nil {
			var a struct{ Nonce uint64 }
			json.NewDecoder(resp.Body).Decode(&a)
			resp.Body.Close()
			nonce = a.Nonce + 1
		}
		msg := append(fieldBytes(1, from), fieldBytes(2, to)...)
		msg = append(msg, fieldUint(3, req.Amount)...)
		anyMsg := append(fieldBytes(1, []byte("type.googleapis.com/types.MessageSend")), fieldBytes(2, msg)...)
		now := uint64(time.Now().UnixMicro())
		sign := fieldBytes(1, []byte("send"))
		sign = append(sign, fieldBytes(2, anyMsg)...)
		sign = append(sign, fieldUint(4, height)...)
		sign = append(sign, fieldUint(5, now)...)
		sign = append(sign, fieldUint(6, 10000)...)
		sign = append(sign, fieldBytes(7, []byte("arena-faucet"))...)
		sign = append(sign, fieldUint(8, 1)...)
		sign = append(sign, fieldUint(9, 1)...)
		sign = append(sign, fieldUint(10, nonce)...)
		sig := ed25519.Sign(priv, sign)
		tx := map[string]any{
			"type": "send",
			"msg": map[string]any{"fromAddress": hex.EncodeToString(from),
				"toAddress": req.Address, "amount": req.Amount},
			"signature":     map[string]string{"publicKey": hex.EncodeToString(pub), "signature": hex.EncodeToString(sig)},
			"createdHeight": height, "time": now, "fee": 10000, "memo": "arena-faucet",
			"networkID": 1, "chainID": 1, "nonce": nonce,
		}
		body, _ := json.Marshal(tx)
		resp, err := http.Post(node+"/v1/tx", "application/json", bytes.NewReader(body))
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": "node unreachable: " + err.Error()})
			return
		}
		defer resp.Body.Close()
		out, _ := io.ReadAll(resp.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(out)
	})
}
