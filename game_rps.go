package main

import (
	"cmp"
	"slices"
)

// Rps is rock, paper, scissors. Two fight, and everybody else in the room watches.
type Rps struct {
	Phase    string // setup, pick, show, over
	Fighters [2]string
	Target   int // Who wins this many rounds first, wins.
	Seconds  int // To choose, in each round. Rooms from before this existed have 0 here.
	Round    int
	OpenAt   int64
	EndsAt   int64
	Picks    [2]string
	Wins     [2]int
	Past     []RpsRound
}

type RpsRound struct {
	Picks  [2]string `json:"picks"`  // Empty for somebody who was too slow.
	Winner int       `json:"winner"` // 0 or 1, or -1 if nobody won.
}

var rpsBeats = map[string]string{"rock": "scissors", "scissors": "paper", "paper": "rock"}

const (
	rpsReady = 1500 // Between the tap of one and the moment when both can choose.
	rpsLate  = 400  // For choices that were on their way when the time ended.
)

func (g *Rps) begin(a, b string) {
	*g = Rps{Fighters: [2]string{a, b}, Target: g.Target, Seconds: g.Seconds, Round: g.Round}
	g.ask()
}

func (g *Rps) ask() {
	g.Phase, g.Picks = "pick", [2]string{}
	g.Round++
	g.OpenAt = now() + rpsReady
	g.EndsAt = g.OpenAt + int64(cmp.Or(g.Seconds, 3))*1000
}

// stop goes back to the choice of the fighters. Whoever fought last is still chosen there.
func (g *Rps) stop() {
	*g = Rps{Phase: "setup", Fighters: g.Fighters, Target: g.Target, Seconds: g.Seconds, Round: g.Round + 1}
}

// compare ends the round. Whoever hasn't chosen loses against whoever has.
func (g *Rps) compare() {
	one, two := g.Picks[0], g.Picks[1]
	winner := -1
	if one != "" && (two == "" || rpsBeats[one] == two) {
		winner = 0
	} else if two != "" && (one == "" || rpsBeats[two] == one) {
		winner = 1
	}
	g.Past = append(g.Past, RpsRound{g.Picks, winner})
	g.Past = g.Past[max(0, len(g.Past)-30):] // Two people could be equally lucky forever.
	g.Phase = "show"
	if winner >= 0 {
		g.Wins[winner]++
		if g.Wins[winner] >= g.Target {
			g.Phase = "over"
		}
	}
}

func (g *Rps) act(r *Room, m *Member, a Action) error {
	side := slices.Index(g.Fighters[:], m.ID)
	switch a.Do {
	case "start":
		if !m.Host {
			return oops("Only the host can start a fight.")
		}
		if len(a.IDs) != 2 || a.IDs[0] == a.IDs[1] || r.member(a.IDs[0]) == nil || r.member(a.IDs[1]) == nil {
			return oops("Please choose two different fighters.")
		}
		g.Target, g.Seconds = min(max(a.N, 1), 10), min(max(cmp.Or(a.Seconds, 3), 1), 5)
		g.begin(a.IDs[0], a.IDs[1])
	case "any": // Chance chooses two of those who are here.
		if !m.Host || g.Phase != "setup" {
			return nil
		}
		here := r.those(func(id string) bool { return r.online(r.member(id)) })
		if len(here) < 2 {
			return oops("You need two people who are here.")
		}
		g.Fighters = [2]string(shuffled(here)[:2])
		g.Round++ // So the page also hears of it if it's the same two again.
	case "pick":
		if g.Phase != "pick" || side < 0 || a.Round != g.Round || g.Picks[side] != "" || rpsBeats[a.Text] == "" {
			return nil
		}
		if now() < g.OpenAt || g.EndsAt > 0 && a.at > g.EndsAt {
			return nil
		}
		g.Picks[side] = a.Text
		if g.Picks[0] != "" && g.Picks[1] != "" {
			g.compare()
		}
	case "next":
		if g.Phase == "show" && a.Round == g.Round && m.Host { // Only the host sets the pace.
			g.ask()
		}
	case "rematch":
		if g.Phase == "over" && a.Round == g.Round && m.Host {
			g.begin(g.Fighters[0], g.Fighters[1])
		}
	case "stop":
		if m.Host {
			g.stop()
		}
	}
	return nil
}

func (g *Rps) view(r *Room, m *Member) any {
	picks := g.Picks
	if g.Phase == "pick" {
		for i := range picks {
			if g.Fighters[i] != m.ID {
				picks[i] = "" // No peeking.
			}
		}
	}
	return map[string]any{
		"phase": g.Phase, "fighters": g.Fighters, "target": g.Target, "round": g.Round, "wins": g.Wins, "past": g.Past,
		"seconds": cmp.Or(g.Seconds, 3), "openAt": g.OpenAt, "endsAt": g.EndsAt,
		"picks": picks, "ready": [2]bool{g.Picks[0] != "", g.Picks[1] != ""},
	}
}

func (g *Rps) left(r *Room, id string) {
	if slices.Contains(g.Fighters[:], id) {
		g.stop()
	}
}

func (g *Rps) next() int64 {
	if g.Phase == "pick" && g.EndsAt > 0 {
		return g.EndsAt + rpsLate
	}
	return 0
}

func (g *Rps) wake(r *Room, at int64) { g.compare() }
