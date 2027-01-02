package fair

import "slices"

// Sides asks: this or that? Everybody runs to one side, and all can see it.
type Sides struct {
	Phase   string // setup, open, done
	Round   int
	This    string
	That    string
	Picks   map[string]int // 0 is this, 1 is that.
	Seconds int            // To choose, or 0 until the host stops it.
	OpenAt  int64
	EndsAt  int64
}

func (g *Sides) act(r *Room, m *Member, a Action) error {
	if a.Do == "pick" {
		if g.Phase == "open" && a.Round == g.Round && (a.N == 0 || a.N == 1) && (g.EndsAt == 0 || a.at <= g.EndsAt) {
			g.Picks[m.ID] = a.N
		}
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "start":
		if g.Phase == "open" || a.Round != g.Round {
			return nil
		}
		this, that := tidy(a.Text, 60), tidy(a.Value, 60)
		if this == "" || that == "" {
			return oops("Please type both sides.")
		}
		*g = Sides{Phase: "open", Round: g.Round + 1, This: this, That: that, Picks: map[string]int{}, Seconds: limit(a.Seconds), OpenAt: now()}
		g.EndsAt = until(g.Seconds)
	case "reveal":
		if g.Phase == "open" && a.Round == g.Round {
			g.Phase = "done"
		}
	case "new":
		*g = Sides{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds}
	}
	return nil
}

func (g *Sides) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "openAt": g.OpenAt, "endsAt": g.EndsAt}
	if g.Phase != "setup" {
		view["this"], view["that"], view["picks"] = g.This, g.That, g.Picks
	}
	return view
}

func (g *Sides) left(r *Room, id string) { delete(g.Picks, id) }

func (g *Sides) next() int64 {
	if g.Phase == "open" && g.EndsAt > 0 {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Sides) wake(*Room, int64) { g.Phase = "done" }

// Likely asks who is most likely to do something. Everybody votes for a person, and only the number of votes is ever shown.
type Likely struct {
	Phase    string // setup, open, done
	Round    int
	Question string
	Votes    map[string]string
	Seconds  int // To vote, or 0 until all have.
	OpenAt   int64
	EndsAt   int64
}

func (g *Likely) act(r *Room, m *Member, a Action) error {
	if a.Do == "vote" {
		if g.Phase != "open" || a.Round != g.Round || !slices.Contains(r.drawable(), a.ID) || g.EndsAt > 0 && a.at > g.EndsAt {
			return nil
		}
		g.Votes[m.ID] = a.ID
		if !r.waitsFor(r.expected(), func(id string) bool { return g.Votes[id] != "" }) {
			g.Phase = "done"
		}
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "start":
		if g.Phase == "open" || a.Round != g.Round {
			return nil
		}
		question := tidy(a.Text, 160)
		if question == "" {
			return oops("Please type how the question goes on.")
		}
		if len(r.drawable()) < 2 {
			return oops("There have to be at least two people to choose from.")
		}
		*g = Likely{Phase: "open", Round: g.Round + 1, Question: question, Votes: map[string]string{}, Seconds: limit(a.Seconds), OpenAt: now()}
		g.EndsAt = until(g.Seconds)
	case "reveal":
		if g.Phase != "open" || a.Round != g.Round {
			return nil
		}
		if len(g.Votes) == 0 {
			return oops("Nobody has voted yet.")
		}
		g.Phase = "done"
	case "new":
		*g = Likely{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds}
	}
	return nil
}

func (g *Likely) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "pool": r.drawable(), "seconds": g.Seconds, "openAt": g.OpenAt, "endsAt": g.EndsAt}
	if g.Phase == "setup" {
		return view
	}
	view["question"], view["mine"] = g.Question, g.Votes[m.ID]
	view["done"] = r.those(func(id string) bool { return g.Votes[id] != "" })
	if g.Phase == "done" {
		counts := map[string]int{}
		for _, id := range g.Votes {
			counts[id]++
		}
		view["counts"] = counts
	}
	return view
}

func (g *Likely) left(r *Room, id string) {
	delete(g.Votes, id)
	for from, to := range g.Votes {
		if to == id {
			delete(g.Votes, from)
		}
	}
}

func (g *Likely) next() int64 {
	if g.Phase == "open" && g.EndsAt > 0 {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Likely) wake(*Room, int64) { g.Phase = "done" }
