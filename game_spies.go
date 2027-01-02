package main

import (
	"fmt"
	"slices"
	"strings"
)

// Spies is for two teams: in each, a chief knows which of the 24 words belong to whom, and helps with one word and a number.
type Spies struct {
	Phase   string // setup, clue, guess, over
	Round   int    // Goes up with everything that happens, so only the first of two taps counts.
	Seconds int    // For the clue, and then for the guesses. 0 is as long as they like.
	Names   [2]string
	Side    int // Whose turn it is.
	Chiefs  [2]string
	Knew    []string // Who was a chief in this game before. They have seen whose words they are, so they can't guess.
	Had     []string // Who was a chief since everybody in their team had a turn.
	Words   []string
	Kinds   []int // Of each word: 0 and 1 are those of the teams, and then spyNobody and spyTrap.
	Open    []bool
	Clues   []SpyClue
	Tries   int // How many words the team may still turn over.
	OpenAt  int64
	EndsAt  int64
	Idle    int // How many times in a row the time was over, and nobody had done anything.
	Winner  int
	Trap    bool // The other team has found the trap.
	Used    []string
}

type SpyClue struct {
	Side   int    `json:"side"`
	Text   string `json:"text"`
	Number int    `json:"number"`
}

const (
	spyNobody = 2
	spyTrap   = 3
	spyFirst  = 9 // Words of the team that begins. The other one has one less.
	spyAll    = 24
	spyIdle   = 2 // Then the clock stands still, or it would go on for days when everybody has left.
)

func (g *Spies) plays() bool { return g.Phase == "clue" || g.Phase == "guess" }

func (g *Spies) late(a Action) bool { return g.EndsAt > 0 && a.at > g.EndsAt }

// hidden is how many words a team still has to find.
func (g *Spies) hidden(side int) int {
	n := 0
	for i, kind := range g.Kinds {
		if kind == side && !g.Open[i] {
			n++
		}
	}
	return n
}

func (g *Spies) clock() {
	g.OpenAt, g.EndsAt = now(), 0
	if g.Idle < spyIdle {
		g.EndsAt = until(g.Seconds)
	}
	g.Round++
}

// guessers are those of a team who haven't seen whose words they are.
func (g *Spies) guessers(ids []string, side int) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return id == g.Chiefs[side] || slices.Contains(g.Knew, id) })
}

// swap is for the turn of the other team.
func (g *Spies) swap() {
	g.Side, g.Phase, g.Tries = 1-g.Side, "clue", 0
	g.clock()
}

func (g *Spies) win(r *Room, side int) {
	g.Phase, g.Winner = "over", side
	g.Round++
	r.gets(g.Names[side], teamsGame)
}

func (g *Spies) start(r *Room) error {
	names := r.pair(g.Names)
	teams := []Group{}
	for _, name := range names {
		for _, team := range r.joined() {
			if team.Name == name {
				teams = append(teams, team)
			}
		}
	}
	if err := r.enough(teams, 2); err != nil {
		return err
	}
	r.gather()
	chiefs := [2]string{}
	had := g.Had
	for side, name := range names {
		here := r.here(name)
		if len(here) < 2 {
			return oops(fmt.Sprintf("The %s need two players who are here.", name))
		}
		chiefs[side] = fresh(here, &had, g.Chiefs[side])
	}
	g.Names, g.Chiefs, g.Had = names, chiefs, had
	g.Side = dice.IntN(2)
	g.Words, g.Open = unused(spyWords, &g.Used, spyAll), make([]bool, spyAll)
	g.Kinds = make([]int, spyAll)
	for i, at := range dice.Perm(spyAll) {
		switch {
		case i < spyFirst:
			g.Kinds[at] = g.Side
		case i < 2*spyFirst-1:
			g.Kinds[at] = 1 - g.Side
		case i < spyAll-1:
			g.Kinds[at] = spyNobody
		default:
			g.Kinds[at] = spyTrap
		}
	}
	g.Phase, g.Clues, g.Tries, g.Trap, g.Idle = "clue", nil, 0, false, 0
	g.Knew = nil
	g.clock()
	return nil
}

func (g *Spies) remixed() {
	*g = Spies{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds, Used: g.Used}
}

func (g *Spies) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "clue":
		if g.Phase != "clue" || a.Round != g.Round || g.late(a) || m.ID != g.Chiefs[g.Side] || a.N < 1 || a.N > spyFirst {
			return nil
		}
		text := tidy(a.Text, 24)
		if plain(text) == "" {
			return nil
		}
		if strings.Contains(text, " ") {
			return oops("Only one word, please.")
		}
		for i, word := range g.Words {
			if !g.Open[i] && tells(text, word) {
				return oops(fmt.Sprintf("“%s” is on the table. Think of another word!", word))
			}
		}
		g.Clues = append(g.Clues, SpyClue{g.Side, text, a.N})
		g.Phase, g.Tries, g.Idle = "guess", a.N+1, 0 // One more, for what they missed before.
		g.clock()
		return nil
	case "turn", "enough":
		if g.Phase != "guess" || a.Round != g.Round || g.late(a) || m.ID == g.Chiefs[g.Side] || slices.Contains(g.Knew, m.ID) || !slices.Contains(r.here(g.Names[g.Side]), m.ID) {
			return nil
		}
		if a.Do == "enough" {
			g.Idle = 0
			g.swap()
			return nil
		}
		if a.N < 0 || a.N >= len(g.Words) || g.Open[a.N] {
			return nil
		}
		g.Open[a.N], g.Idle = true, 0
		g.Tries--
		g.Round++ // The time goes on.
		switch kind := g.Kinds[a.N]; {
		case kind == spyTrap:
			g.Trap = true
			g.win(r, 1-g.Side)
		case kind != spyNobody && g.hidden(kind) == 0:
			g.win(r, kind)
		case kind != g.Side || g.Tries == 0:
			g.swap()
		}
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "team":
		names, changed := r.challenge(g.Names, a.Value)
		if g.plays() || !changed {
			return nil
		}
		g.Names, g.Phase = names, "setup"
		g.Round++
	case "start":
		if g.plays() || a.Round != g.Round {
			return nil
		}
		if g.Phase == "setup" {
			g.Seconds = limit(a.Seconds)
		}
		return g.start(r)
	case "skip":
		if g.plays() && a.Round == g.Round {
			g.Idle = 0
			g.swap()
		}
	case "other":
		if g.Phase != "clue" || a.Round != g.Round {
			return nil
		}
		here := g.guessers(r.here(g.Names[g.Side]), g.Side)
		if len(here) < 2 {
			return oops("This team needs two more players for that: a new chief, and somebody to guess.")
		}
		g.Knew = append(g.Knew, g.Chiefs[g.Side])
		g.Chiefs[g.Side], g.Idle = fresh(here, &g.Had, g.Chiefs[g.Side]), 0
		g.clock()
	case "new":
		*g = Spies{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds, Names: g.Names, Chiefs: g.Chiefs, Had: g.Had, Used: g.Used}
	}
	return nil
}

func (g *Spies) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "pool": r.drawable(), "done": []string{}, "names": g.Names}
	if g.Phase == "setup" {
		view["names"] = r.pair(g.Names)
		return view
	}
	// Only the chiefs may know. Not a host who just runs the big screen.
	knows := g.Phase == "over" || slices.Contains(g.Chiefs[:], m.ID)
	type card struct {
		Word string `json:"word"`
		Kind int    `json:"kind"` // -1 if this member may not know it.
		Open bool   `json:"open"`
	}
	cards := []card{}
	for i, word := range g.Words {
		one := card{word, -1, g.Open[i]}
		if knows || one.Open {
			one.Kind = g.Kinds[i]
		}
		cards = append(cards, one)
	}
	view["cards"], view["side"], view["chiefs"], view["clues"] = cards, g.Side, g.Chiefs, list(g.Clues)
	view["left"], view["knows"], view["tries"] = [2]int{g.hidden(0), g.hidden(1)}, knows, g.Tries
	view["knew"] = slices.Contains(g.Knew, m.ID)
	if g.Phase == "over" {
		view["winner"], view["trap"] = g.Winner, g.Trap
	} else {
		view["openAt"], view["endsAt"] = g.OpenAt, g.EndsAt
	}
	return view
}

func (g *Spies) left(r *Room, id string) {
	g.Had, g.Knew = without(g.Had, id), without(g.Knew, id)
	if !g.plays() {
		return
	}
	for side, name := range g.Names {
		team := r.team(name)
		if team != nil && g.Chiefs[side] == id {
			next := slices.DeleteFunc(r.playing(*team), func(one string) bool { return !slices.Contains(g.Knew, one) })
			if len(next) == 0 { // Nobody else has seen the colors.
				next = r.playing(*team)
			}
			if g.Chiefs[side] = ""; len(next) > 0 {
				g.Chiefs[side] = fresh(next, &g.Had, "")
			}
			g.Round++
		}
		if team == nil || g.Chiefs[side] == "" || len(g.guessers(r.playing(*team), side)) == 0 { // Nobody to help, or to guess.
			g.Phase = "setup"
			g.Round++
			return
		}
	}
}

func (g *Spies) next() int64 {
	if g.plays() && g.EndsAt > 0 {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Spies) wake(*Room, int64) {
	g.Idle++
	g.swap()
}
