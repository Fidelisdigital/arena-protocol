package main

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"time"
)

// Coding module: Skill Coding Sprint + Coding Agents.
// Challenges are JS functions; submissions run in Node vm sandbox
// (no require/process/fs), 2s timeout, scored by tests passed + speed.
type CodingChallenge struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Prompt  string `json:"prompt"`
	Starter string `json:"starter"`
	Tests   []struct {
		Input    string `json:"input"`
		Expected string `json:"expected"`
	} `json:"-"`
}

var codingChallenges = []CodingChallenge{
	{ID: "sum-even", Title: "Sum of evens",
		Prompt:  "Write solve(arr) returning sum of even numbers.",
		Starter: "function solve(arr){ /* your code */ }",
		Tests: []struct {
			Input    string `json:"input"`
			Expected string `json:"expected"`
		}{{"[1,2,3,4]", "6"}, {"[5,7,9]", "0"}, {"[]", "0"}, {"[2,4,6,8,10]", "30"}}},
	{ID: "reverse-words", Title: "Reverse words",
		Prompt:  "Write solve(s) reversing each word, keeping order.",
		Starter: "function solve(s){ /* your code */ }",
		Tests: []struct {
			Input    string `json:"input"`
			Expected string `json:"expected"`
		}{{`"hello world"`, `"olleh dlrow"`}, {`"arena"`, `"anera"`}, {`"a b c"`, `"a b c"`}}},
	{ID: "fizz-count", Title: "Fizz count",
		Prompt:  "Write solve(n) counting numbers 1..n divisible by 3 or 5.",
		Starter: "function solve(n){ /* your code */ }",
		Tests: []struct {
			Input    string `json:"input"`
			Expected string `json:"expected"`
		}{{"15", "7"}, {"5", "3"}, {"3", "1"}, {"100", "47"}}},
	{ID: "max-profit", Title: "Max profit",
		Prompt:  "Write solve(prices) returning max single buy-sell profit, 0 if none.",
		Starter: "function solve(prices){ /* your code */ }",
		Tests: []struct {
			Input    string `json:"input"`
			Expected string `json:"expected"`
		}{{"[7,1,5,3,6,4]", "5"}, {"[7,6,4,3,1]", "0"}, {"[1,2]", "1"}}},
}

func runCodingSubmission(code string, ch CodingChallenge) (passed, total int, err error) {
	testsJSON, _ := json.Marshal(ch.Tests)
	codeJSON, _ := json.Marshal(code)
	script := "const vm=require('vm');" +
		"const tests=" + string(testsJSON) + ";" +
		"const sandbox={}; vm.createContext(sandbox);" +
		"try{ vm.runInContext(" + string(codeJSON) + ",sandbox,{timeout:1000}); }" +
		"catch(e){ console.log(JSON.stringify({error:String(e)})); process.exit(0); }" +
		"let passed=0;" +
		"for(const t of tests){ try{" +
		" const got=vm.runInContext('solve('+t.input+')',sandbox,{timeout:500});" +
		" if(JSON.stringify(got)===t.expected) passed++;" +
		"}catch(e){} }" +
		"console.log(JSON.stringify({passed,total:tests.length}));"
	cmd := exec.Command("node", "-e", script)
	done := make(chan error, 1)
	var out []byte
	go func() {
		var e error
		out, e = cmd.Output()
		done <- e
	}()
	select {
	case <-time.After(3 * time.Second):
		cmd.Process.Kill()
		return 0, len(ch.Tests), nil
	case e := <-done:
		if e != nil {
			return 0, len(ch.Tests), nil
		}
	}
	var res struct {
		Passed int    `json:"passed"`
		Total  int    `json:"total"`
		Error  string `json:"error"`
	}
	json.Unmarshal(out, &res)
	return res.Passed, len(ch.Tests), nil
}

func codingHandlers(s *Store, mux *http.ServeMux) {
	mux.HandleFunc("/api/coding/challenges", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, codingChallenges)
	})
	mux.HandleFunc("/api/coding/submit", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username    string `json:"username"`
			ChallengeID string `json:"challengeId"`
			Code        string `json:"code"`
			Seconds     int    `json:"seconds"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		for _, ch := range codingChallenges {
			if ch.ID == req.ChallengeID {
				start := time.Now()
				passed, total, _ := runCodingSubmission(req.Code, ch)
				score := passed * 100
				if passed == total && req.Seconds > 0 {
					bonus := 120 - req.Seconds
					if bonus > 0 {
						score += bonus
					}
				}
				writeJSON(w, 200, map[string]any{
					"challenge": ch.ID, "passed": passed, "total": total,
					"score": score, "allPassed": passed == total,
					"runMs":  time.Since(start).Milliseconds(),
					"module": "Coding Sprint (Skill) / Coding Agents",
				})
				return
			}
		}
		writeJSON(w, 404, map[string]string{"error": "challenge not found"})
	})
}
