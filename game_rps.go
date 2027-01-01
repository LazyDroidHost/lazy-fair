package main

import "slices"

// Rps is rock, paper, scissors. Two fight, and everybody else in the room watches.
type Rps struct {
	Phase    string // setup, pick, show, over
	Fighters [2]string
	Target   int // Who wins this many rounds first, wins.
	Round    int
	Picks    [2]string
	Wins     [2]int
	Past     []RpsRound
}

type RpsRound struct {
	Picks  [2]string `json:"picks"`
	Winner int       `json:"winner"` // 0 or 1, or -1 if nobody won.
}

var rpsBeats = map[string]string{"rock": "scissors", "scissors": "paper", "paper": "rock"}

func (g *Rps) begin(a, b string) {
	*g = Rps{Phase: "pick", Fighters: [2]string{a, b}, Target: g.Target, Round: g.Round + 1}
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
		g.Target = min(max(a.N, 1), 10)
		g.begin(a.IDs[0], a.IDs[1])
	case "pick":
		if g.Phase != "pick" || side < 0 || a.Round != g.Round || g.Picks[side] != "" || rpsBeats[a.Text] == "" {
			return nil
		}
		g.Picks[side] = a.Text
		one, two := g.Picks[0], g.Picks[1]
		if one == "" || two == "" {
			return nil
		}
		winner := -1
		if rpsBeats[one] == two {
			winner = 0
		} else if rpsBeats[two] == one {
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
	case "next":
		if g.Phase == "show" && a.Round == g.Round && (m.Host || side >= 0) {
			g.Phase, g.Picks = "pick", [2]string{}
			g.Round++
		}
	case "rematch":
		if g.Phase == "over" && a.Round == g.Round && (m.Host || side >= 0) {
			g.begin(g.Fighters[0], g.Fighters[1])
		}
	case "stop":
		if m.Host {
			*g = Rps{Phase: "setup", Target: g.Target, Round: g.Round + 1}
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
		"picks": picks, "ready": [2]bool{g.Picks[0] != "", g.Picks[1] != ""},
	}
}

func (g *Rps) left(r *Room, id string) {
	if slices.Contains(g.Fighters[:], id) {
		*g = Rps{Phase: "setup", Target: g.Target, Round: g.Round + 1}
	}
}

func (g *Rps) next() int64       { return 0 }
func (g *Rps) wake(*Room, int64) {}
