package fair

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Doodle is a guessing game: one person draws a word, and the others type what it could be.
type Doodle struct {
	Phase   string // setup, choose, draw, show, over
	Round   int
	Seconds int
	Artist  string
	Words   []string // To choose from.
	Word    string
	OpenAt  int64
	EndsAt  int64
	Drawing
	Found  map[string]int
	Tries  []Try
	Drew   []string // Who has drawn since everybody had a turn.
	Scores map[string]int
	Used   []string
}

type Try struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

const doodleLate = 400 // For guesses that were on their way when the time ended.

// plain is a word without everything that people type differently.
func plain(text string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			return unicode.ToLower(c)
		}
		return -1
	}, text)
}

// alike says if two plain words are the same, or only differ in an s at the end.
func alike(one, two string) bool { return one == two || one == two+"s" || one+"s" == two }

// near says if two words are only one letter apart.
func near(one, two string) bool {
	a, b := []rune(one), []rune(two)
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b) < 4 || len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) == len(b) {
		return i == len(a) || slices.Equal(a[i+1:], b[i+1:])
	}
	return slices.Equal(a[i:], b[i+1:])
}

// within says if a guess has the whole word in it, such as "a hot dog with mustard". But there is no ant in Atlantis.
func within(guess, word string) bool {
	parts := func(text string) string {
		words := []string{}
		for _, one := range strings.FieldsFunc(text, func(c rune) bool { return !unicode.IsLetter(c) && !unicode.IsDigit(c) }) {
			words = append(words, plain(one))
		}
		return " " + strings.Join(words, " ") + " "
	}
	return strings.Contains(parts(guess), parts(word))
}

// letters is how long each part of a word is.
func letters(word string) []int {
	all := []int{}
	for _, part := range strings.Fields(word) {
		all = append(all, len([]rune(part)))
	}
	return all
}

// guessers are all players but the artist.
func (g *Doodle) guessers(r *Room) []*Member {
	return slices.DeleteFunc(slices.Clone(r.Members), func(m *Member) bool { return m.ID == g.Artist || !r.inDraws(m) })
}

func (g *Doodle) reveal(r *Room) {
	for id, points := range g.Found {
		g.Scores[id] += points
	}
	here := 0
	for _, m := range g.guessers(r) {
		if _, found := g.Found[m.ID]; found || r.online(m) {
			here++
		}
	}
	if here > 0 && r.member(g.Artist) != nil {
		g.Scores[g.Artist] += 1000 * len(g.Found) / here
	}
	g.Phase = "show"
}

func (g *Doodle) act(r *Room, m *Member, a Action) error {
	drawing := g.Phase == "draw" && a.Round == g.Round && m.ID == g.Artist
	switch a.Do {
	case "choose":
		if g.Phase != "choose" || a.Round != g.Round || m.ID != g.Artist || a.N < 0 || a.N >= len(g.Words) {
			return nil
		}
		g.Word, g.Phase, g.OpenAt = g.Words[a.N], "draw", now()
		g.EndsAt = g.OpenAt + int64(g.Seconds)*1000
		return nil
	case "ink", "undo", "wipe":
		if !drawing {
			return nil
		}
		return g.paint(a, paperFull)
	case "guess":
		if g.Phase != "draw" || a.Round != g.Round || m.ID == g.Artist || !r.inDraws(m) || a.at > g.EndsAt {
			return nil
		}
		if _, found := g.Found[m.ID]; found {
			return nil
		}
		text := tidy(a.Text, 40)
		guess, word := plain(text), plain(g.Word)
		if guess == "" {
			return nil
		}
		if alike(guess, word) {
			g.Found[m.ID] = int(1000 - 500*max(a.at-g.OpenAt, 0)/(g.EndsAt-g.OpenAt))
			if !r.waitsFor(g.guessers(r), func(id string) bool { return g.Found[id] > 0 }) {
				g.reveal(r)
			}
			return nil
		}
		// What is wrong is for everybody to laugh about. But not if it gives the word away.
		if near(guess, word) || within(text, g.Word) {
			return oops(fmt.Sprintf("“%s” is very close!", text))
		}
		g.Tries = append(g.Tries, Try{m.ID, text})
		g.Tries = g.Tries[max(0, len(g.Tries)-30):]
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "next": // Also to skip somebody who doesn't choose a word.
		if g.Phase != "setup" && g.Phase != "show" && g.Phase != "choose" || a.Round != g.Round {
			return nil
		}
		if a.Seconds > 0 {
			g.Seconds = min(max(a.Seconds, 20), 300)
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
		rest := slices.DeleteFunc(slices.Clone(players), func(id string) bool { return slices.Contains(g.Drew, id) })
		if len(rest) == 0 { // Everybody had a turn. Nobody draws twice in a row.
			g.Drew = nil
			rest = without(players, g.Artist)
		}
		g.Artist = rest[dice.IntN(len(rest))]
		g.Drew = append(g.Drew, g.Artist)
		g.Words, g.Word = unused(doodleWords, &g.Used, 3), ""
		g.Found, g.Tries, g.Phase = map[string]int{}, nil, "choose"
		g.clean()
		g.Round++
	case "reveal":
		if g.Phase == "draw" && a.Round == g.Round {
			g.reveal(r)
		}
	case "finish":
		if g.Phase == "show" {
			g.Phase = "over"
		}
	case "resume":
		if g.Phase == "over" {
			g.Phase = "show"
		}
	case "new":
		*g = Doodle{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds, Drawing: Drawing{Paper: g.Paper + 1}, Scores: map[string]int{}, Used: g.Used}
	}
	return nil
}

func (g *Doodle) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "scores": g.Scores, "pool": r.drawable(), "done": []string{}}
	if g.Phase == "setup" || g.Phase == "over" {
		return view
	}
	view["artist"] = g.Artist
	if g.Phase == "choose" {
		if m.ID == g.Artist {
			view["words"] = g.Words
		}
		return view
	}
	tries := g.Tries
	if tries == nil {
		tries = []Try{}
	}
	view["openAt"], view["endsAt"], view["tries"] = g.OpenAt, g.EndsAt, tries
	view["found"] = g.Found // Who, and for how many points.
	view["done"] = r.those(func(id string) bool { return g.Found[id] > 0 })
	_, found := g.Found[m.ID]
	if g.Phase == "show" || found || m.ID == g.Artist {
		view["word"] = g.Word
	}
	view["letters"] = letters(g.Word)
	return view
}

// quick is what a page doesn't have yet of the drawing.
func (g *Doodle) quick(c *conn) any {
	if g.Phase != "draw" && g.Phase != "show" {
		return nil
	}
	from, ink, fresh := g.since(&c.doodle)
	if !fresh {
		return nil
	}
	return map[string]any{"round": g.Round, "from": from, "ink": ink}
}

func (g *Doodle) left(r *Room, id string) {
	delete(g.Found, id)
	delete(g.Scores, id)
	g.Drew = without(g.Drew, id)
	g.Tries = slices.DeleteFunc(g.Tries, func(t Try) bool { return t.ID == id })
	if id == g.Artist {
		if g.Phase == "draw" {
			g.reveal(r)
		} else if g.Phase == "choose" {
			g.Phase = "setup"
			g.Round++
		}
	}
}

func (g *Doodle) next() int64 {
	if g.Phase == "draw" {
		return g.EndsAt + doodleLate
	}
	return 0
}

func (g *Doodle) wake(r *Room, at int64) { g.reveal(r) }
