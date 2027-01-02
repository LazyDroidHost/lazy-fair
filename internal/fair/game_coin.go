package fair

import (
	"cmp"
	"slices"
)

// Coin is heads or tails: everybody picks a side before each flip, and whoever is wrong is out. The last one standing wins.
type Coin struct {
	Phase   string // setup, pick, show, done
	Round   int
	Seconds int            // To pick a side.
	Players []string       // Who has started.
	In      []string       // Who is still standing.
	Picks   map[string]int // For this flip: 0 is heads, 1 is tails.
	Side    int            // How the coin has landed.
	Flips   int            // How many there were in this game.
	OpenAt  int64
	EndsAt  int64
}

// open lets those who are still standing pick a side for the next flip.
func (g *Coin) open() {
	g.Phase, g.Picks, g.OpenAt = "pick", map[string]int{}, now()
	g.EndsAt = until(g.Seconds)
	g.Round++
}

func (g *Coin) flip() {
	g.Side = dice.IntN(2)
	g.Flips++
	right, awake := []string{}, []string{}
	for _, id := range g.In {
		if side, picked := g.Picks[id]; picked {
			awake = append(awake, id)
			if side == g.Side {
				right = append(right, id)
			}
		}
	}
	// Somebody has to win. So if nobody is right, all who have picked a side stay.
	if len(right) > 0 {
		g.In = right
	} else if len(awake) > 0 {
		g.In = awake
	}
	g.Phase = "show"
	g.settle()
}

// settle ends the game when only one is left.
func (g *Coin) settle() {
	if len(g.In) == 1 {
		g.Phase = "done"
	}
}

func (g *Coin) act(r *Room, m *Member, a Action) error {
	if a.Do == "pick" {
		if g.Phase != "pick" || a.Round != g.Round || a.N != 0 && a.N != 1 || a.at > g.EndsAt || !slices.Contains(g.In, m.ID) {
			return nil
		}
		g.Picks[m.ID] = a.N
		players := []*Member{}
		for _, id := range g.In {
			players = append(players, r.member(id))
		}
		if !r.waitsFor(players, func(id string) bool { _, picked := g.Picks[id]; return picked }) {
			g.flip()
		}
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "start":
		if g.Phase != "setup" && g.Phase != "done" || a.Round != g.Round {
			return nil
		}
		players := []string{}
		for _, id := range r.drawable() {
			if r.online(r.member(id)) {
				players = append(players, id)
			}
		}
		if len(players) < 2 {
			return oops("This needs at least two players who are here.")
		}
		g.Seconds = min(max(cmp.Or(a.Seconds, g.Seconds), 5), 60)
		g.Players, g.In, g.Flips = players, slices.Clone(players), 0
		g.open()
	case "next":
		if g.Phase == "show" && a.Round == g.Round {
			g.open()
		}
	case "new":
		*g = Coin{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds}
	}
	return nil
}

func (g *Coin) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "pool": r.drawable(), "done": []string{}}
	if g.Phase == "setup" {
		return view
	}
	view["players"], view["in"], view["flips"], view["openAt"], view["endsAt"] = g.Players, g.In, g.Flips, g.OpenAt, g.EndsAt
	if mine, picked := g.Picks[m.ID]; picked {
		view["mine"] = mine
	}
	if g.Phase == "pick" {
		view["done"] = r.those(func(id string) bool { _, picked := g.Picks[id]; return picked })
	} else {
		view["side"], view["picks"] = g.Side, g.Picks
	}
	return view
}

func (g *Coin) left(r *Room, id string) {
	g.Players, g.In = without(g.Players, id), without(g.In, id)
	delete(g.Picks, id)
	if g.Phase == "pick" || g.Phase == "show" {
		if g.settle(); g.Phase == "done" {
			g.Picks = map[string]int{} // They may be for a flip that never comes.
		}
	} else if g.Phase == "done" && len(g.In) == 0 { // The winner has left.
		g.Phase = "setup"
		g.Round++
	}
}

func (g *Coin) next() int64 {
	if g.Phase == "pick" {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Coin) wake(*Room, int64) { g.flip() }
