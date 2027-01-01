package main

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// Odd is the odd one out: everybody knows the secret word, except one. Each gives a hint, and then they vote.
type Odd struct {
	Phase   string // setup, hints, vote, done
	Round   int
	Hints   int // How many each person gives.
	Topic   string
	Word    string
	Players []string
	Odd     string   // Who doesn't know the word.
	Gone    bool     // That one has left the room.
	Queue   []string // Who still has to give a hint, in this order.
	Said    []Said
	Votes   map[string]string
	Used    []string
	Seconds int // For each hint, and then for the vote. 0 is as long as they like.
	OpenAt  int64
	EndsAt  int64
}

type Said struct {
	ID   string `json:"id"`
	Text string `json:"text"` // Empty if the host has skipped them.
}

// caught says if the odd one got more votes than anybody else.
func (g *Odd) caught() bool {
	counts := map[string]int{}
	for _, id := range g.Votes {
		counts[id]++
	}
	for id, n := range counts {
		if id != g.Odd && n >= counts[g.Odd] {
			return false
		}
	}
	return counts[g.Odd] > 0
}

// turn starts the time of whoever is next, or the vote after the last hint.
func (g *Odd) turn() {
	if len(g.Queue) == 0 {
		g.Phase = "vote"
	}
	g.OpenAt, g.EndsAt = now(), until(g.Seconds)
}

// said ends the turn of whoever is next.
func (g *Odd) said(text string) {
	g.Said = append(g.Said, Said{g.Queue[0], text})
	g.Queue = g.Queue[1:]
	g.turn()
}

func (g *Odd) late(a Action) bool { return g.EndsAt > 0 && a.at > g.EndsAt }

func (g *Odd) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "hint":
		if g.Phase != "hints" || a.Round != g.Round || g.Queue[0] != m.ID || g.late(a) {
			return nil
		}
		text := tidy(a.Text, 24)
		if text == "" {
			return nil
		}
		if strings.Contains(text, " ") {
			return oops("Only one word, please.")
		}
		if slices.ContainsFunc(g.Said, func(s Said) bool { return strings.EqualFold(s.Text, text) }) {
			return oops("Somebody has said that already.")
		}
		// Whoever is odd may say it by chance. A warning would tell them the word.
		if m.ID != g.Odd && plain(text) == plain(g.Word) {
			return oops("That's the secret word itself!")
		}
		g.said(text)
		return nil
	case "vote":
		if g.Phase != "vote" || a.Round != g.Round || g.late(a) || a.ID == m.ID || !slices.Contains(g.Players, m.ID) || !slices.Contains(g.Players, a.ID) {
			return nil
		}
		g.Votes[m.ID] = a.ID
		players := []*Member{}
		for _, id := range g.Players {
			players = append(players, r.member(id))
		}
		if !r.waitsFor(players, func(id string) bool { return g.Votes[id] != "" }) {
			g.Phase = "done"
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
		if len(players) < 3 {
			return oops("This needs at least three players who are here.")
		}
		if a.N > 0 {
			g.Hints = min(a.N, 3)
		}
		all := []string{}
		for _, words := range oddWords {
			all = append(all, words...)
		}
		g.Word = unused(all, &g.Used, 1)[0]
		for topic, words := range oddWords {
			if slices.Contains(words, g.Word) {
				g.Topic = topic
			}
		}
		g.Players, g.Odd, g.Gone = players, players[rand.IntN(len(players))], false
		line := shuffled(players)
		g.Queue, g.Said, g.Votes = nil, nil, map[string]string{}
		for range g.Hints {
			g.Queue = append(g.Queue, line...)
		}
		g.Phase, g.Seconds = "hints", limit(a.Seconds)
		g.Round++
		g.turn()
	case "skip":
		if g.Phase == "hints" && a.Round == g.Round && a.ID == g.Queue[0] {
			g.said("")
		}
	case "reveal":
		if g.Phase == "vote" && a.Round == g.Round {
			g.Phase = "done"
		}
	case "new":
		*g = Odd{Phase: "setup", Round: g.Round + 1, Hints: g.Hints, Used: g.Used, Seconds: g.Seconds}
	}
	return nil
}

func (g *Odd) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "hints": g.Hints, "pool": r.drawable(), "done": []string{}, "seconds": g.Seconds, "openAt": g.OpenAt, "endsAt": g.EndsAt}
	if g.Phase == "setup" {
		return view
	}
	view["topic"], view["players"], view["queue"], view["said"] = g.Topic, g.Players, g.Queue, g.Said
	if slices.Contains(g.Players, m.ID) {
		if view["odd"] = m.ID == g.Odd; m.ID != g.Odd {
			view["word"] = g.Word
		}
	}
	if g.Phase == "vote" {
		view["mine"] = g.Votes[m.ID]
		view["done"] = r.those(func(id string) bool { return g.Votes[id] != "" })
	}
	if g.Phase == "done" {
		view["word"], view["who"], view["votes"], view["caught"], view["gone"] = g.Word, g.Odd, g.Votes, g.caught(), g.Gone
	}
	return view
}

func (g *Odd) left(r *Room, id string) {
	theirs := len(g.Queue) > 0 && g.Queue[0] == id
	g.Players, g.Queue = without(g.Players, id), without(g.Queue, id)
	g.Said = slices.DeleteFunc(g.Said, func(s Said) bool { return s.ID == id })
	delete(g.Votes, id)
	for from, to := range g.Votes {
		if to == id {
			delete(g.Votes, from)
		}
	}
	if g.Phase != "hints" && g.Phase != "vote" {
		return
	}
	if id == g.Odd || len(g.Players) < 2 {
		g.Phase, g.Gone = "done", id == g.Odd
	} else if theirs {
		g.turn()
	}
}

func (g *Odd) next() int64 {
	if (g.Phase == "hints" || g.Phase == "vote") && g.EndsAt > 0 {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Odd) wake(*Room, int64) {
	if g.Phase == "hints" {
		g.said("")
	} else {
		g.Phase = "done"
	}
}
