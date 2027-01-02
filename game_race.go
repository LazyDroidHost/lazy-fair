package main

import (
	"fmt"
	"slices"
)

// Race is for teams: one of each draws, all of them the same word, and the first team that finds it gets the point.
type Race struct {
	Phase   string // setup, draw, show, over
	Round   int    // Goes up with each word.
	Seconds int
	Artists map[string]string // By the names of the teams that play this word.
	Papers  map[string]*Drawing
	Had     []string // Who has drawn since everybody in their team had a turn.
	Word    string
	OpenAt  int64 // The artists see the word a little earlier, and start at the same moment.
	EndsAt  int64
	Tries   []RaceTry
	Winner  string // The team. Empty if nobody has found it.
	Finder  string // And who it was.
	Words   int
	Scores  map[string]int
	Won     []string
	Used    []string
}

type RaceTry struct {
	Team string `json:"team"`
	Try
}

const (
	raceReady = 5000 // Time for the artists to read the word and to think.
	raceTries = 30   // Of each team. The older ones go.
	raceShown = 6    // So many drawings a page shows in the end. With a hundred people, all of them would be too much for an old phone.
	raceLast  = 4    // And so many guesses below each.
)

// shown are the teams whose drawings somebody sees in the end: the one that won, their own, and then some of the others.
func (g *Race) shown(r *Room, team string) []string {
	names := []string{}
	for _, name := range []string{g.Winner, team} {
		if g.Papers[name] != nil && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for _, one := range r.teams() {
		if len(names) < raceShown && g.Papers[one.Name] != nil && !slices.Contains(names, one.Name) {
			names = append(names, one.Name)
		}
	}
	return names
}

// latest are the newest guesses of one team.
func (g *Race) latest(team string, most int) []RaceTry {
	tries := slices.DeleteFunc(slices.Clone(g.Tries), func(t RaceTry) bool { return t.Team != team })
	return tries[max(0, len(tries)-most):]
}

// side is the team of somebody in this round, or "".
func (g *Race) side(r *Room, id string) string {
	for _, team := range r.teams() {
		if _, plays := g.Artists[team.Name]; plays && slices.Contains(team.IDs, id) {
			return team.Name
		}
	}
	return ""
}

func (g *Race) remixed() {
	*g = Race{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds, Used: g.Used}
}

func (g *Race) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "ink", "undo", "wipe":
		team := g.side(r, m.ID)
		if g.Phase != "draw" || a.Round != g.Round || team == "" || m.ID != g.Artists[team] || now() < g.OpenAt {
			return nil
		}
		return g.Papers[team].paint(a, sketchFull)
	case "guess":
		team := g.side(r, m.ID)
		if g.Phase != "draw" || a.Round != g.Round || team == "" || m.ID == g.Artists[team] || !r.inDraws(m) || now() < g.OpenAt || a.at > g.EndsAt {
			return nil
		}
		text := tidy(a.Text, 40)
		guess, word := plain(text), plain(g.Word)
		if guess == "" {
			return nil
		}
		if alike(guess, word) {
			g.Winner, g.Finder, g.Phase = team, m.ID, "show"
			g.Scores[team]++
			return nil
		}
		if near(guess, word) || within(text, g.Word) {
			return oops(fmt.Sprintf("“%s” is very close!", text))
		}
		g.Tries = append(g.Tries, RaceTry{team, Try{m.ID, text}})
		if mine := g.latest(team, raceTries+1); len(mine) > raceTries {
			g.Tries = slices.Delete(g.Tries, slices.Index(g.Tries, mine[0]), slices.Index(g.Tries, mine[0])+1)
		}
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "next":
		if g.Phase != "setup" && g.Phase != "show" || a.Round != g.Round {
			return nil
		}
		if g.Phase == "setup" {
			if err := r.enough(r.joined(), 2); err != nil {
				return err
			}
			g.Scores, g.Words = map[string]int{}, 0
		}
		r.gather()
		artists, had := map[string]string{}, g.Had
		for _, team := range r.teams() {
			if here := r.here(team.Name); len(here) > 1 { // One to draw, and one to guess.
				artists[team.Name] = fresh(here, &had, g.Artists[team.Name])
			}
		}
		if len(artists) < 2 {
			return oops("This needs two teams with two players each who are here.")
		}
		if a.Seconds > 0 {
			g.Seconds = min(max(a.Seconds, 20), 300)
		}
		g.Artists, g.Had, g.Papers = artists, had, map[string]*Drawing{}
		for name := range artists {
			g.Papers[name] = &Drawing{}
		}
		g.Word, g.Tries, g.Winner, g.Finder = unused(doodleWords, &g.Used, 1)[0], nil, "", ""
		g.Phase = "draw"
		g.OpenAt = now() + raceReady
		g.EndsAt = g.OpenAt + int64(g.Seconds)*1000
		g.Round++
		g.Words++
	case "reveal":
		if g.Phase == "draw" && a.Round == g.Round {
			g.Phase = "show"
		}
	case "finish":
		if g.Phase == "show" {
			g.Phase, g.Won = "over", r.award(g.Scores)
			g.Papers = nil // They make the file of the room big.
		}
	case "resume":
		if g.Phase == "over" {
			r.takeBack(g.Won)
			g.Phase, g.Won = "show", nil
		}
	case "new":
		g.remixed()
	}
	return nil
}

func (g *Race) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "pool": r.drawable(), "done": []string{}}
	if g.Phase == "setup" {
		return view
	}
	names := []string{}
	for _, team := range r.teams() {
		names = append(names, team.Name)
	}
	view["teams"], view["scores"], view["words"] = names, g.Scores, g.Words
	if g.Phase == "over" {
		view["won"] = list(g.Won)
		return view
	}
	team, show := g.side(r, m.ID), g.Phase == "show"
	view["artists"], view["team"], view["openAt"], view["endsAt"], view["letters"] = g.Artists, team, g.OpenAt, g.EndsAt, letters(g.Word)
	// All teams look for the same word, so nobody sees what the others draw or guess until it's over. Also not on the big screen.
	if show {
		tries, shown := []RaceTry{}, g.shown(r, team)
		for _, name := range shown {
			tries = append(tries, g.latest(name, raceLast)...)
		}
		view["tries"], view["shown"] = tries, shown
	} else {
		view["tries"] = list(g.latest(team, raceTries))
	}
	if show || team != "" && m.ID == g.Artists[team] {
		view["word"] = g.Word
	}
	if show {
		view["winner"], view["finder"] = g.Winner, g.Finder
	}
	return view
}

// quick is what a page doesn't have yet of the drawings that its member may see.
func (g *Race) quick(c *conn) any {
	if g.Phase != "draw" && g.Phase != "show" {
		return nil
	}
	type sheet struct {
		From int   `json:"from"`
		Ink  []Ink `json:"ink"`
	}
	from, sheets := 1, map[string]sheet{}
	if c.sheets == nil || c.race != g.Round { // 0 tells the page to forget the last round.
		from, c.race, c.sheets = 0, g.Round, map[string]*seen{}
	}
	team := g.side(c.room, c.member.ID)
	mine := []string{team}
	if g.Phase == "show" {
		mine = g.shown(c.room, team)
	}
	for _, name := range mine {
		paper := g.Papers[name]
		if paper == nil {
			continue
		}
		if c.sheets[name] == nil {
			c.sheets[name] = &seen{paper: -1}
		}
		if from, ink, fresh := paper.since(c.sheets[name]); fresh {
			sheets[name] = sheet{from, ink}
			c.hurry() // One at a time, for slow connections. The next one comes right after it.
			break
		}
	}
	if from > 0 && len(sheets) == 0 {
		return nil
	}
	return map[string]any{"round": g.Round, "from": from, "papers": sheets}
}

func (g *Race) left(r *Room, id string) {
	g.Had = without(g.Had, id)
	g.Tries = slices.DeleteFunc(g.Tries, func(t RaceTry) bool { return t.ID == id })
}

func (g *Race) next() int64 {
	if g.Phase == "draw" {
		return g.EndsAt + doodleLate
	}
	return 0
}

func (g *Race) wake(*Room, int64) { g.Phase = "show" }
