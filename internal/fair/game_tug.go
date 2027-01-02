package fair

import "slices"

// Tug is a tug of war: two teams tap as fast as they can. What counts is the average of a team, so they don't have to be equal.
// It takes two teams of the room, or draws its own if there are none.
type Tug struct {
	Phase   string // setup, pull, done
	Round   int
	Seconds int
	Own     bool      // It draws its own teams, even if the room has some.
	Names   [2]string // Which teams of the room pull. Empty if it draws its own.
	Teams   [2][]string
	Pulls   map[string]int
	Wins    [2]int // Only of its own teams. Those of the room have their points.
	Winner  int    // -1 if nobody wins.
	OpenAt  int64
	EndsAt  int64
}

const (
	tugReady = 3000 // Time to get ready.
	tugLate  = 400  // For taps that were on their way when the time ended.
	tugLead  = 25   // A team that is so many taps ahead for each of its people has won at once.
	tugWorth = 1    // Points of the room for a win.
	tugFast  = 12   // Taps in a second. Nobody is faster for long, but programs are.
)

// names are the two teams of the room that pull next. They are empty if it draws its own.
func (g *Tug) names(r *Room) [2]string {
	if g.Own {
		return [2]string{}
	}
	return r.pair(g.Names)
}

// teams are those of the room, or those that were drawn, without who sits out, and with whoever has come since.
func (g *Tug) teams(r *Room) [2][]string {
	teams := [2][]string{{}, {}}
	if names := g.names(r); names[0] != "" {
		for _, team := range r.joined() {
			if side := slices.Index(names[:], team.Name); side >= 0 {
				teams[side] = r.playing(team)
			}
		}
		return teams
	}
	pool := r.drawable()
	for side, ids := range g.Teams {
		for _, id := range ids {
			if slices.Contains(pool, id) {
				teams[side] = append(teams[side], id)
			}
		}
	}
	for _, id := range pool {
		if slices.Contains(g.Teams[0], id) || slices.Contains(g.Teams[1], id) {
			continue
		}
		side := 0
		if len(teams[1]) < len(teams[0]) {
			side = 1
		}
		teams[side] = append(teams[side], id)
	}
	return teams
}

// rope is where the middle of the rope is: -1 if the first team has won, 1 if the second one has.
func (g *Tug) rope() float64 {
	var average [2]float64
	for side, ids := range g.Teams {
		for _, id := range ids {
			average[side] += float64(g.Pulls[id]) / float64(len(ids))
		}
	}
	return min(max((average[1]-average[0])/tugLead, -1), 1)
}

func (g *Tug) end(r *Room) {
	g.Phase, g.Winner = "done", -1
	if rope := g.rope(); rope < 0 {
		g.Winner = 0
	} else if rope > 0 {
		g.Winner = 1
	}
	if g.Winner >= 0 {
		if g.Names[0] != "" {
			r.gets(g.Names[g.Winner], tugWorth)
		} else {
			g.Wins[g.Winner]++
		}
	}
}

// remixed is when the teams of the room are gone, or there are new ones.
func (g *Tug) remixed() {
	if !g.Own {
		*g = Tug{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds}
	}
}

func (g *Tug) act(r *Room, m *Member, a Action) error {
	if a.Do == "pull" {
		if g.Phase != "pull" || a.Round != g.Round || a.at < g.OpenAt || a.at > g.EndsAt || a.N < 1 || !slices.Contains(g.Teams[0], m.ID) && !slices.Contains(g.Teams[1], m.ID) {
			return nil
		}
		most := int((a.at-g.OpenAt)*tugFast/1000) + 4
		g.Pulls[m.ID] = max(g.Pulls[m.ID], min(g.Pulls[m.ID]+min(a.N, 50), most))
		if rope := g.rope(); rope == -1 || rope == 1 {
			g.end(r)
			return nil
		}
		return quickly
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "mix":
		if g.Phase == "pull" || g.names(r)[0] != "" {
			return nil
		}
		g.Teams, g.Wins, g.Phase = [2][]string{}, [2]int{}, "setup"
		for i, id := range shuffled(r.drawable()) {
			g.Teams[i%2] = append(g.Teams[i%2], id)
		}
		g.Round++
	case "own":
		if g.Phase != "pull" && g.Own != a.On {
			*g = Tug{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds, Own: a.On}
		}
	case "team": // This one pulls next. It takes the place of the one that was chosen first.
		names, changed := r.challenge(g.Names, a.Value)
		if g.Phase == "pull" || g.Own || !changed {
			return nil
		}
		g.Names, g.Phase = names, "setup"
		g.Round++
	case "start":
		if g.Phase == "pull" || a.Round != g.Round {
			return nil
		}
		teams := g.teams(r)
		if len(teams[0]) == 0 || len(teams[1]) == 0 {
			return oops("Both teams need somebody. Mix the teams again.")
		}
		if g.Names = g.names(r); g.Names[0] != "" {
			r.gather()
		}
		if a.Seconds > 0 {
			g.Seconds = min(max(a.Seconds, 5), 60)
		}
		g.Teams, g.Pulls, g.Phase = teams, map[string]int{}, "pull"
		g.Round++
		g.OpenAt = now() + tugReady
		g.EndsAt = g.OpenAt + int64(g.Seconds)*1000
	case "new": // The teams stay.
		*g = Tug{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds, Own: g.Own, Names: g.Names, Teams: g.Teams}
	}
	return nil
}

func (g *Tug) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "wins": g.Wins, "teams": g.Teams, "own": g.Own, "names": g.Names}
	switch g.Phase {
	case "setup":
		view["teams"], view["names"] = g.teams(r), g.names(r)
	case "pull":
		view["openAt"], view["endsAt"], view["rope"] = g.OpenAt, g.EndsAt, g.rope()
	case "done":
		view["rope"], view["winner"], view["pulls"] = g.rope(), g.Winner, g.Pulls
	}
	return view
}

// quick is only the rope.
func (g *Tug) quick(c *conn) any {
	if g.Phase != "pull" {
		return nil
	}
	return map[string]any{"round": g.Round, "from": 0, "rope": g.rope()}
}

func (g *Tug) left(r *Room, id string) {
	g.Teams[0], g.Teams[1] = without(g.Teams[0], id), without(g.Teams[1], id)
	delete(g.Pulls, id)
}

func (g *Tug) next() int64 {
	if g.Phase == "pull" {
		return g.EndsAt + tugLate
	}
	return 0
}

func (g *Tug) wake(r *Room, at int64) { g.end(r) }
