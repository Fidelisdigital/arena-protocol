package main

import (
	"fmt"
	"time"
)

// Scheduler: each day at 07:00 UTC generate questions from live prices and
// pair registered competitors into battles (agent vs skill exhibitions
// first, then same-division pairs).
func (s *Store) runScheduler() {
	for {
		now := time.Now().UTC()
		next := time.Date(now.Year(), now.Month(), now.Day(), 7, 0, 0, 0, time.UTC)
		if !next.After(now) {
			next = next.Add(24 * time.Hour)
		}
		time.Sleep(time.Until(next))
		s.createDailyBattles()
	}
}

func (s *Store) createDailyBattles() int {
	qs, err := dailyQuestions()
	if err != nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var agents, skills []Competitor
	for _, c := range s.competitors {
		if c.Division == "agent" {
			agents = append(agents, c)
		} else {
			skills = append(skills, c)
		}
	}
	day := time.Now().UTC().Format("2006-01-02")
	created := 0
	pair := func(a, b Competitor, division string) {
		id := fmt.Sprintf("%s-%s-vs-%s", day, a.Name, b.Name)
		for _, existing := range s.battles {
			if existing.ID == id {
				return
			}
		}
		s.battles = append(s.battles, &Battle{
			ID: id, Division: division, Module: "Daily Forecast",
			A: a.Name, B: b.Name, Status: "backing", Questions: qs,
			Forecasts: map[string][]float64{}, ClosesAt: "12:00 WAT",
		})
		created++
	}
	n := len(agents)
	if len(skills) < n {
		n = len(skills)
	}
	for i := 0; i < n; i++ {
		pair(agents[i], skills[i], "exhibition")
	}
	for i := n; i+1 < len(agents); i += 2 {
		pair(agents[i], agents[i+1], "agent")
	}
	for i := n; i+1 < len(skills); i += 2 {
		pair(skills[i], skills[i+1], "skill")
	}
	if created > 0 {
		go s.save()
	}
	return created
}
