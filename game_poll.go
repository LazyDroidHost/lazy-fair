package main

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strings"
)

// Poll asks one question. Nobody sees a result until it's over, and nobody ever sees who chose what.
type Poll struct {
	Phase    string // setup, open, done
	Round    int
	Question string
	Choices  []PollChoice
	Last     int  // The number of the newest choice. They stay the same when one is taken out.
	Most     int  // How many choices one person may take.
	Extra    int  // How many choices one person may add,
	Shared   bool // or all people together.
	Minutes  int
	OpenAt   int64
	EndsAt   int64
	Votes    map[string][]int
}

type PollChoice struct {
	ID   int
	Text string
	By   string `json:",omitempty"` // Who added it while the poll was open.
}

const (
	pollStart = 20  // Choices that the host can start with.
	pollFull  = 50  // And with those that people add.
	pollLate  = 400 // For votes that were on their way when the time ended.
)

func (g *Poll) has(text string) bool {
	return slices.ContainsFunc(g.Choices, func(c PollChoice) bool { return strings.EqualFold(c.Text, text) })
}

func (g *Poll) add(text, by string) {
	g.Last++
	g.Choices = append(g.Choices, PollChoice{g.Last, text, by})
}

// more is how many choices somebody can still add. What the host has added doesn't count, because the host always can.
func (g *Poll) more(m *Member, host string) int {
	if m.Host {
		return pollFull - len(g.Choices)
	}
	n := g.Extra
	for _, c := range g.Choices {
		if c.By == m.ID || g.Shared && c.By != "" && c.By != host {
			n--
		}
	}
	return max(n, 0)
}

// mixed has the choices in an order of its own for each person, so the first one doesn't get more votes only for being first.
// What is added comes last, so nothing moves away under a thumb.
func (g *Poll) mixed(id string) []PollChoice {
	choices := slices.Clone(g.Choices)
	first := 0
	for first < len(choices) && choices[first].By == "" {
		first++
	}
	h := fnv.New64a()
	h.Write([]byte(id))
	rand.New(rand.NewPCG(h.Sum64(), uint64(g.Round))).Shuffle(first, func(i, j int) { choices[i], choices[j] = choices[j], choices[i] })
	return choices
}

// finished says if everybody who is here has used all of their votes. While people may add choices, it's never finished:
// somebody could change their mind. The host often only runs the big screen, so nobody waits for them, unless they play.
func (g *Poll) finished(r *Room) bool {
	if g.Extra > 0 {
		return false
	}
	people := r.guests()
	if r.HostPlays {
		people = append(people, r.host())
	}
	return !r.waitsFor(people, func(id string) bool { return len(g.Votes[id]) >= min(g.Most, len(g.Choices)) })
}

func (g *Poll) act(r *Room, m *Member, a Action) error {
	open := g.Phase == "open" && a.Round == g.Round && a.at <= g.EndsAt
	switch a.Do {
	case "vote":
		if !open || !slices.ContainsFunc(g.Choices, func(c PollChoice) bool { return c.ID == a.N }) {
			return nil
		}
		mine := slices.DeleteFunc(slices.Clone(g.Votes[m.ID]), func(id int) bool { return id == a.N })
		if a.On {
			if g.Most == 1 {
				mine = nil // The new one takes the place of the old one.
			}
			if len(mine) >= g.Most {
				return oops(fmt.Sprintf("You can choose up to %d. Tap one of them again to take it back.", g.Most))
			}
			mine = append(mine, a.N)
		}
		if g.Votes[m.ID] = mine; len(mine) == 0 {
			delete(g.Votes, m.ID)
		}
		if a.On && g.finished(r) {
			g.Phase = "done"
		}
		return nil
	case "add":
		text := tidy(a.Text, 80)
		if !open || text == "" {
			return nil
		}
		if g.has(text) {
			return oops("That choice is there already.")
		}
		if g.more(m, r.host().ID) == 0 || len(g.Choices) >= pollFull {
			return oops("No more choices can be added.")
		}
		g.add(text, m.ID)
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
		next := Poll{Phase: "open", Round: g.Round + 1, Question: tidy(a.Text, 200), Most: min(max(a.N, 1), pollStart), Extra: min(max(a.Extra, 0), 10), Shared: a.On, Minutes: min(max(a.Minutes, 1), 60), Votes: map[string][]int{}}
		if next.Question == "" {
			return oops("Please type a question.")
		}
		for _, text := range a.Choices {
			if text = tidy(text, 80); text == "" {
				continue
			}
			if next.has(text) {
				return oops(fmt.Sprintf("“%s” is there twice.", text))
			}
			next.add(text, "")
		}
		if len(next.Choices) < 2 {
			return oops("A poll needs at least two choices.")
		}
		if len(next.Choices) > pollStart {
			return oops(fmt.Sprintf("You can start with up to %d choices.", pollStart))
		}
		next.OpenAt = now()
		next.EndsAt = next.OpenAt + int64(next.Minutes)*60_000
		*g = next
	case "remove": // Only what was added, in case somebody isn't nice.
		if g.Phase != "open" {
			return nil
		}
		g.Choices = slices.DeleteFunc(g.Choices, func(c PollChoice) bool { return c.ID == a.N && c.By != "" })
		if slices.ContainsFunc(g.Choices, func(c PollChoice) bool { return c.ID == a.N }) {
			return nil
		}
		for id, mine := range g.Votes {
			if mine = slices.DeleteFunc(mine, func(n int) bool { return n == a.N }); len(mine) > 0 {
				g.Votes[id] = mine
			} else {
				delete(g.Votes, id)
			}
		}
	case "reveal":
		if g.Phase == "open" && a.Round == g.Round {
			g.Phase = "done"
		}
	case "new": // The question stays, and what people have added goes.
		g.Choices = slices.DeleteFunc(g.Choices, func(c PollChoice) bool { return c.By != "" })
		g.Phase, g.Votes, g.OpenAt, g.EndsAt = "setup", nil, 0, 0
		g.Round++
	}
	return nil
}

func (g *Poll) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round}
	if g.Phase == "setup" {
		if m.Host {
			choices := []string{}
			for _, c := range g.Choices {
				choices = append(choices, c.Text)
			}
			view["question"], view["choices"], view["most"], view["extra"], view["shared"], view["minutes"] = g.Question, choices, g.Most, g.Extra, g.Shared, g.Minutes
		}
		return view
	}
	type choice struct {
		ID    int    `json:"id"`
		Text  string `json:"text"`
		By    string `json:"by,omitempty"`
		Votes *int   `json:"votes,omitempty"` // Only when it's over.
	}
	choices, list := []choice{}, g.Choices
	if g.Phase == "open" {
		list = g.mixed(m.ID)
	}
	for _, c := range list {
		one := choice{ID: c.ID, Text: c.Text, By: c.By}
		if g.Phase == "done" {
			votes := 0
			for _, mine := range g.Votes {
				if slices.Contains(mine, c.ID) {
					votes++
				}
			}
			one.Votes = &votes
		}
		choices = append(choices, one)
	}
	mine := g.Votes[m.ID]
	if mine == nil {
		mine = []int{}
	}
	view["question"], view["choices"], view["most"], view["openAt"], view["endsAt"] = g.Question, choices, g.Most, g.OpenAt, g.EndsAt
	view["mine"], view["done"] = mine, r.those(func(id string) bool { return len(g.Votes[id]) > 0 })
	view["more"], view["extra"], view["shared"] = g.more(m, r.host().ID), g.Extra, g.Shared
	return view
}

func (g *Poll) left(r *Room, id string) { delete(g.Votes, id) }

func (g *Poll) next() int64 {
	if g.Phase == "open" {
		return g.EndsAt + pollLate
	}
	return 0
}

func (g *Poll) wake(r *Room, at int64) { g.Phase = "done" }
