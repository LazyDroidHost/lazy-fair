package main

import (
	"slices"
)

// Dontsay is for teams: somebody explains a word without the five that everybody would say first. The other teams listen, and see them, too.
type Dontsay struct {
	Phase   string // setup, ready, play, show, over
	Round   int    // Goes up with each turn.
	Each    int    // Turns of each team.
	Seconds int    // For one of them.
	Turns
	Taken  map[string]int // How many turns each team had.
	Card   TalkCard
	Number int    // Goes up with each card, so two taps never count for two of them.
	CardAt int64  // When it came.
	Got    []Past // In this turn. Those that aren't right had a forbidden word.
	OpenAt int64
	EndsAt int64
	Scores map[string]int
	Won    []string
	Used   []string
}

const (
	cardsMost = 100  // In one turn. Nobody can explain that many.
	cardHeard = 1000 // Nobody hears a forbidden word sooner after the card has come.
)

func (g *Dontsay) draw() {
	words := []string{}
	for _, card := range talkCards {
		words = append(words, card.Word)
	}
	g.Card = talkCards[slices.Index(words, unused(words, &g.Used, 1)[0])]
	g.Number++
	g.CardAt = now()
}

// ended says if all teams that are still there had their turns.
func (g *Dontsay) ended(r *Room) bool {
	return !slices.ContainsFunc(g.Teams, func(name string) bool { return r.team(name) != nil && g.Taken[name] < g.Each })
}

// watches says if somebody sees the card to check the others: everybody from another team. Not a host who only runs the big screen.
func (g *Dontsay) watches(r *Room, m *Member) bool {
	return r.inDraws(m) && slices.ContainsFunc(r.teams(), func(team Group) bool { return team.Name != g.Team && slices.Contains(team.IDs, m.ID) })
}

func (g *Dontsay) turn(r *Room) error {
	if !g.pass(r, 2, func(name string) bool { return g.Taken[name] < g.Each }) {
		return oops("The teams that are left don't have two players who are here. Wait for them, or finish the game.")
	}
	g.ready()
	return nil
}

func (g *Dontsay) ready() {
	g.Phase, g.Got = "ready", nil
	g.Round++
}

func (g *Dontsay) remixed() {
	*g = Dontsay{Phase: "setup", Round: g.Round + 1, Each: g.Each, Seconds: g.Seconds, Number: g.Number, Used: g.Used}
}

func (g *Dontsay) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "go":
		if g.Phase == "ready" && m.ID == g.Speaker && a.Round == g.Round {
			g.Phase, g.OpenAt, g.EndsAt = "play", now(), until(g.Seconds)
			g.Taken[g.Team]++
			g.draw()
		}
		return nil
	case "got", "pass", "said":
		if g.Phase != "play" || a.Round != g.Round || a.N != g.Number || a.at > g.EndsAt {
			return nil
		}
		if a.Do == "said" && (!g.watches(r, m) || now() < g.CardAt+cardHeard) || a.Do != "said" && m.ID != g.Speaker {
			return nil
		}
		if a.Do != "pass" {
			g.Got = append(g.Got, Past{g.Card.Word, a.Do == "got"})
		}
		if a.Do == "got" {
			g.Scores[g.Team]++
		}
		if len(g.Got) >= cardsMost {
			g.Phase = "show"
			return nil
		}
		g.draw()
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "start":
		if g.Phase != "setup" || a.Round != g.Round {
			return nil
		}
		teams := r.joined()
		if err := r.enough(teams, 2); err != nil {
			return err
		}
		before := *g
		if a.N > 0 {
			g.Each = min(a.N, 10)
		}
		if a.Seconds > 0 {
			g.Seconds = min(max(a.Seconds, 10), 300)
		}
		g.Turns, g.Taken, g.Scores = order(teams), map[string]int{}, map[string]int{}
		if err := g.turn(r); err != nil {
			*g = before
			return err
		}
	case "next":
		if g.Phase != "show" || a.Round != g.Round {
			return nil
		}
		if g.ended(r) {
			g.Phase, g.Won = "over", r.award(g.Scores)
			return nil
		}
		return g.turn(r)
	case "other":
		if g.Phase != "ready" || a.Round != g.Round {
			return nil
		}
		if err := g.other(r); err != nil {
			return err
		}
		g.ready()
	case "stop": // Before they have started, the team still has this turn later.
		if (g.Phase == "play" || g.Phase == "ready") && a.Round == g.Round {
			g.Phase = "show"
		}
	case "mark":
		if g.Phase != "show" || a.Round != g.Round || a.N < 0 || a.N >= len(g.Got) || g.Got[a.N].Right == a.On {
			return nil
		}
		g.Got[a.N].Right = a.On
		if a.On {
			g.Scores[g.Team]++
		} else {
			g.Scores[g.Team]--
		}
	case "finish":
		if g.Phase == "show" {
			g.Phase, g.Won = "over", r.award(g.Scores)
		}
	case "resume":
		if g.Phase == "over" && !g.ended(r) {
			r.takeBack(g.Won)
			g.Phase, g.Won = "show", nil
		}
	case "new":
		g.remixed()
	}
	return nil
}

func (g *Dontsay) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "each": g.Each, "seconds": g.Seconds, "pool": r.drawable(), "done": []string{}}
	if g.Phase == "setup" {
		return view
	}
	view["teams"], view["scores"], view["team"], view["speaker"] = g.Teams, g.Scores, g.Team, g.Speaker
	view["taken"], view["ended"] = g.Taken[g.Team], g.ended(r)
	switch g.Phase {
	case "play":
		view["openAt"], view["endsAt"] = g.OpenAt, g.EndsAt
		wrong := 0
		for _, past := range g.Got {
			if !past.Right {
				wrong++
			}
		}
		view["wrong"] = wrong // For the sound of the bell.
		if m.ID == g.Speaker || g.watches(r, m) {
			view["card"], view["number"] = g.Card, g.Number
		}
	case "show":
		view["got"] = list(g.Got)
	case "over":
		view["won"] = list(g.Won)
	}
	return view
}

func (g *Dontsay) left(r *Room, id string) {
	g.Had = without(g.Had, id)
	if id == g.Speaker && (g.Phase == "ready" || g.Phase == "play") {
		g.Phase = "show"
	}
}

func (g *Dontsay) next() int64 {
	if g.Phase == "play" {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Dontsay) wake(*Room, int64) { g.Phase = "show" }
