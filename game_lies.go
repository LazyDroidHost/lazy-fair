package main

import (
	"math/rand/v2"
	"strings"
)

// Lies is two truths and a lie. Everybody writes three sentences about themselves, and the others look for the lie.
type Lies struct {
	Phase   string // write, guess, show, over
	Round   int
	Seconds int
	Sheets  map[string]*Sheet
	Who     string    // Whose turn it is.
	Lines   [3]string // Their sentences, in the order that everybody sees.
	Lie     int       // Which of them is the lie.
	OpenAt  int64
	EndsAt  int64
	Votes   map[string]int
	Scores  map[string]int
}

type Sheet struct {
	Truths [2]string `json:"truths"`
	Lie    string    `json:"lie"`
	Told   bool      `json:"told"`
}

const liesLate = 400 // For votes that were on their way when the time ended.

// ready are those who have written something that nobody has heard yet.
func (g *Lies) ready(r *Room) []string {
	return r.those(func(id string) bool { return g.Sheets[id] != nil && !g.Sheets[id].Told })
}

func (g *Lies) reveal() {
	for id, line := range g.Votes {
		if line == g.Lie {
			g.Scores[id]++
		} else {
			g.Scores[g.Who]++
		}
	}
	g.Phase = "show"
}

func (g *Lies) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "write":
		if !r.inDraws(m) || g.Phase == "over" || len(a.Choices) != 3 || g.Sheets[m.ID] != nil && g.Sheets[m.ID].Told {
			return nil
		}
		for i := range a.Choices {
			a.Choices[i] = tidy(a.Choices[i], 120)
		}
		one, two, lie := a.Choices[0], a.Choices[1], a.Choices[2]
		if one == "" || two == "" || lie == "" {
			return oops("Please write all three.")
		}
		if strings.EqualFold(one, two) || strings.EqualFold(one, lie) || strings.EqualFold(two, lie) {
			return oops("All three have to be different.")
		}
		g.Sheets[m.ID] = &Sheet{Truths: [2]string{one, two}, Lie: lie}
		return nil
	case "vote":
		if g.Phase != "guess" || a.Round != g.Round || m.ID == g.Who || !r.inDraws(m) || a.N < 0 || a.N > 2 || a.at > g.EndsAt {
			return nil
		}
		g.Votes[m.ID] = a.N
		players := []*Member{}
		for _, other := range r.Members {
			if r.inDraws(other) && other.ID != g.Who {
				players = append(players, other)
			}
		}
		if !r.waitsFor(players, func(id string) bool { _, voted := g.Votes[id]; return voted }) {
			g.reveal()
		}
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "next":
		if g.Phase != "write" && g.Phase != "show" || a.Round != g.Round {
			return nil
		}
		ready := g.ready(r)
		if len(ready) == 0 {
			return oops("Nobody has anything ready right now.")
		}
		if len(r.drawable()) < 2 {
			return oops("Somebody has to guess, too.")
		}
		if a.Seconds > 0 {
			g.Seconds = min(max(a.Seconds, 5), 300)
		}
		g.Who = ready[rand.IntN(len(ready))]
		sheet := g.Sheets[g.Who]
		sheet.Told = true
		lines := [3]string{sheet.Truths[0], sheet.Truths[1], sheet.Lie}
		for to, from := range rand.Perm(3) {
			if g.Lines[to] = lines[from]; from == 2 {
				g.Lie = to
			}
		}
		g.Phase, g.Votes = "guess", map[string]int{}
		g.Round++
		g.OpenAt = now()
		g.EndsAt = g.OpenAt + int64(g.Seconds)*1000
	case "reveal":
		if g.Phase == "guess" && a.Round == g.Round {
			g.reveal()
		}
	case "finish":
		if g.Phase == "show" || g.Phase == "write" && len(g.Scores) > 0 {
			g.Phase = "over"
		}
	case "resume":
		if g.Phase == "over" {
			g.Phase = "show"
			if g.Who == "" {
				g.Phase = "write"
			}
		}
	case "new":
		*g = Lies{Phase: "write", Round: g.Round + 1, Seconds: g.Seconds, Sheets: map[string]*Sheet{}, Scores: map[string]int{}}
	}
	return nil
}

func (g *Lies) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "ready": g.ready(r), "scores": g.Scores, "pool": r.drawable(), "done": []string{}}
	if sheet := g.Sheets[m.ID]; sheet != nil {
		view["sheet"] = sheet
	}
	if g.Phase == "write" {
		view["done"] = view["ready"]
	}
	if g.Phase != "guess" && g.Phase != "show" {
		return view
	}
	view["who"], view["lines"], view["openAt"], view["endsAt"] = g.Who, g.Lines, g.OpenAt, g.EndsAt
	if mine, voted := g.Votes[m.ID]; voted {
		view["mine"] = mine
	}
	if g.Phase == "guess" {
		view["done"] = r.those(func(id string) bool { _, voted := g.Votes[id]; return voted })
	}
	if g.Phase == "show" {
		view["votes"] = g.Votes
	}
	if g.Phase == "show" || m.ID == g.Who {
		view["lie"] = g.Lie
	}
	return view
}

func (g *Lies) left(r *Room, id string) {
	delete(g.Sheets, id)
	delete(g.Votes, id)
	delete(g.Scores, id)
	if g.Who == id {
		g.Who = ""
		if g.Phase == "guess" || g.Phase == "show" {
			g.Phase = "write"
			g.Round++
		}
	}
}

func (g *Lies) next() int64 {
	if g.Phase == "guess" {
		return g.EndsAt + liesLate
	}
	return 0
}

func (g *Lies) wake(r *Room, at int64) { g.reveal() }
