package main

import (
	"cmp"
	"slices"
)

// Buzzer says who buzzed first, and after them everybody else, with their times.
type Buzzer struct {
	Phase  string // wait, open, closed, over
	Round  int    // Only goes up, so a late tap never counts for another round.
	Before int    // The rounds before the host started over. The people don't count them.
	Wait   int    // Seconds from the tap of the host until the buzzers open. Rooms from before this existed have 0 here.
	OpenAt int64
	Early  map[string]bool // Who tapped during the countdown. They have to wait a little longer.
	Buzzes []Buzz
	Points int // For a right answer.
	Scores map[string]int
	Past   []BuzzRound
}

type Buzz struct {
	ID     string `json:"id"`
	Ms     int64  `json:"ms"`     // After the buzzers opened.
	Mark   int    `json:"mark"`   // 1 is right, -1 is wrong.
	Points int    `json:"points"` // What they got for it.
}

type BuzzRound struct {
	Round  int    `json:"round"`
	Buzzes []Buzz `json:"buzzes"`
}

const buzzEarly = 500 // So much later the buzzer opens for somebody who tapped too early.

func (g *Buzzer) act(r *Room, m *Member, a Action) error {
	if a.Do == "early" {
		if g.Phase == "open" && a.Round == g.Round && !m.Host {
			if g.Early == nil {
				g.Early = map[string]bool{}
			}
			g.Early[m.ID] = true
		}
		return nil
	}
	if a.Do == "buzz" {
		if g.Early[m.ID] && now() < g.OpenAt+buzzEarly {
			return nil
		}
		if g.Phase != "open" || now() < g.OpenAt || a.Round != g.Round || m.Host || slices.ContainsFunc(g.Buzzes, func(b Buzz) bool { return b.ID == m.ID }) {
			return nil
		}
		g.Buzzes = append(g.Buzzes, Buzz{ID: m.ID, Ms: max(a.at-g.OpenAt, 0)})
		slices.SortStableFunc(g.Buzzes, func(a, b Buzz) int { return int(a.Ms - b.Ms) })
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "open": // For the next round.
		if a.Round != g.Round || g.Phase == "open" || g.Phase == "over" {
			return nil
		}
		g.keep()
		g.Round++
		g.Phase, g.OpenAt = "open", now()+int64(cmp.Or(g.Wait, 3))*1000
	case "close":
		if g.Phase == "open" {
			g.Phase = "closed"
		}
	case "finish": // To the podium.
		if g.Phase == "closed" {
			g.Phase = "over"
		}
	case "resume":
		if g.Phase == "over" {
			g.Phase = "closed"
		}
	case "mark":
		if g.Phase == "over" {
			return nil
		}
		for i := range g.Buzzes {
			b := &g.Buzzes[i]
			if b.ID != a.ID || a.Round != g.Round {
				continue
			}
			g.Scores[b.ID] -= b.Points
			b.Mark, b.Points = min(max(a.N, -1), 1), 0
			if b.Mark == 1 {
				b.Points = g.Points
				g.Phase = "closed"
			}
			g.Scores[b.ID] += b.Points
		}
	case "points":
		g.Points = min(max(a.N, 1), 10_000)
	case "wait":
		g.Wait = min(max(a.N, 1), 5)
	case "clear":
		*g = Buzzer{Phase: "wait", Round: g.Round + 1, Before: g.Round + 1, Wait: g.Wait, Points: g.Points, Scores: map[string]int{}}
	}
	return nil
}

// keep puts the round that is over into the list of earlier ones.
func (g *Buzzer) keep() {
	if len(g.Buzzes) > 0 {
		g.Past = append([]BuzzRound{{g.Round - g.Before, g.Buzzes}}, g.Past...)
		g.Past = g.Past[:min(len(g.Past), 50)]
	}
	g.Buzzes, g.Early = nil, nil
}

func (g *Buzzer) view(r *Room, m *Member) any {
	past := g.Past
	if !m.Host {
		past = nil // Only the host looks back, and there can be a lot of them.
	}
	return map[string]any{"phase": g.Phase, "round": g.Round, "number": g.Round - g.Before, "wait": cmp.Or(g.Wait, 3), "openAt": g.OpenAt, "buzzes": g.Buzzes, "points": g.Points, "scores": g.Scores, "past": past, "early": g.Early[m.ID]}
}

func (g *Buzzer) left(r *Room, id string) {
	gone := func(b Buzz) bool { return b.ID == id }
	g.Buzzes = slices.DeleteFunc(g.Buzzes, gone)
	for i := range g.Past {
		g.Past[i].Buzzes = slices.DeleteFunc(g.Past[i].Buzzes, gone)
	}
	delete(g.Scores, id)
	delete(g.Early, id)
}

func (g *Buzzer) next() int64       { return 0 }
func (g *Buzzer) wake(*Room, int64) {}
