package main

import (
	"slices"
	"strings"
)

// Hints is for everybody together: one person looks for a secret word, and each of the others has one hint. The same hints are gone.
type Hints struct {
	Phase   string // setup, write, guess, show, over
	Round   int
	Seconds int    // For the hints, and then for the guess. 0 is as long as they like.
	Guesser string // Who looks for the word.
	Word    string
	Writers []string          // Who knows the word, and may write a hint.
	Hints   map[string]string // By who wrote them.
	Gone    []string          // Whose hint somebody else had, too.
	Guess   string            // Empty if they have passed.
	Right   bool
	OpenAt  int64
	EndsAt  int64
	Had     []string // Who has guessed since everybody had a turn.
	Words   int      // How many the room has played.
	Points  int      // How many of them were right.
	Past    []Past
	Used    []string
}

// Past is a word that was played.
type Past struct {
	Word  string `json:"word"`
	Right bool   `json:"right"`
}

const hintsPast = 60 // So many words are on the list in the end.

// hintWords are all words of the other two games.
var hintWords = func() []string {
	all := slices.Clone(doodleWords)
	for _, words := range oddWords {
		all = append(all, words...)
	}
	slices.Sort(all)
	return slices.Compact(all)
}()

// hintKey is the same for hints that are the same. Some only have emoji in them, and no letters.
func hintKey(text string) string {
	if key := plain(text); key != "" {
		return key
	}
	return text
}

// tells says if a hint has the secret word in it, or a part of one such as "hot dog". Short words are in many others: "ant" is in "giant".
func tells(hint, word string) bool {
	hint = plain(hint)
	if hint == "" {
		return false
	}
	for _, part := range append(strings.Fields(word), word) {
		if part = plain(part); alike(hint, part) || len([]rune(part)) > 3 && strings.Contains(hint, part) {
			return true
		}
	}
	return false
}

// known says if one of the words that were counted is alike. With a hundred people, comparing each word with all others takes too long.
func known(counts map[string]int, key string) bool {
	one, many := strings.CutSuffix(key, "s")
	return counts[key] > 0 || counts[key+"s"] > 0 || many && counts[one] > 0
}

// gone are those whose hint somebody else had, too.
func (g *Hints) gone() []string {
	ids, counts := []string{}, map[string]int{}
	for _, hint := range g.Hints {
		if hint != "" {
			counts[hintKey(hint)]++
		}
	}
	for _, id := range g.Writers {
		if g.Hints[id] == "" {
			continue
		}
		key := hintKey(g.Hints[id])
		counts[key]-- // Not with itself.
		if known(counts, key) {
			ids = append(ids, id)
		}
		counts[key]++
	}
	return ids
}

func (g *Hints) late(a Action) bool { return g.EndsAt > 0 && a.at > g.EndsAt }

// ask ends the writing. Now it's up to the one who guesses.
func (g *Hints) ask() {
	g.Phase, g.OpenAt, g.EndsAt = "guess", now(), until(g.Seconds)
	g.Gone = g.gone()
}

func (g *Hints) reveal(guess string) {
	g.Phase, g.Guess, g.Right = "show", guess, guess != "" && alike(plain(guess), plain(g.Word))
	g.Words++
	if g.Right {
		g.Points++
	}
	g.Past = append(g.Past, Past{g.Word, g.Right})
	g.Past = g.Past[max(0, len(g.Past)-hintsPast):]
}

func (g *Hints) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "hint":
		if g.Phase != "write" || a.Round != g.Round || g.late(a) || !slices.Contains(g.Writers, m.ID) {
			return nil
		}
		text := tidy(a.Text, 24)
		if text == "" {
			return nil
		}
		if strings.Contains(text, " ") {
			return oops("Only one word, please.")
		}
		if tells(text, g.Word) {
			return oops("That gives the secret word away!")
		}
		g.Hints[m.ID] = text
		writers := []*Member{}
		for _, id := range g.Writers {
			writers = append(writers, r.member(id))
		}
		if !r.waitsFor(writers, func(id string) bool { return g.Hints[id] != "" }) {
			g.ask()
		}
		return nil
	case "guess", "pass":
		if g.Phase != "guess" || a.Round != g.Round || g.late(a) || m.ID != g.Guesser {
			return nil
		}
		guess := ""
		if a.Do == "guess" {
			if guess = tidy(a.Text, 40); guess == "" {
				return nil
			}
		}
		g.reveal(guess)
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
		players := []string{}
		for _, id := range r.drawable() {
			if r.online(r.member(id)) {
				players = append(players, id)
			}
		}
		if len(players) < 3 {
			return oops("This needs at least three players who are here.")
		}
		rest := slices.DeleteFunc(slices.Clone(players), func(id string) bool { return slices.Contains(g.Had, id) })
		if len(rest) == 0 { // Everybody had a turn. Nobody guesses twice in a row.
			g.Had = nil
			rest = without(players, g.Guesser)
		}
		g.Guesser = rest[dice.IntN(len(rest))]
		g.Had = append(g.Had, g.Guesser)
		g.Writers, g.Hints = without(players, g.Guesser), map[string]string{}
		g.Word, g.Guess, g.Right = unused(hintWords, &g.Used, 1)[0], "", false
		g.Phase, g.Seconds = "write", limit(a.Seconds)
		g.OpenAt, g.EndsAt = now(), until(g.Seconds)
		g.Round++
	case "skip": // Somebody takes forever.
		if a.Round != g.Round || a.Value != g.Phase {
			return nil
		}
		switch g.Phase {
		case "write":
			if len(g.Hints) == 0 { // This word doesn't count.
				g.Phase = "setup"
				g.Round++
				return nil
			}
			g.ask()
		case "guess":
			g.reveal("")
		}
	case "mark": // A typo, or another word for the same thing. The host decides.
		if g.Phase != "show" || a.Round != g.Round || g.Guess == "" || a.On == g.Right {
			return nil
		}
		g.Right = a.On
		if g.Right {
			g.Points++
		} else {
			g.Points--
		}
		g.Past[len(g.Past)-1].Right = g.Right
	case "finish":
		if g.Phase == "show" || g.Phase == "setup" && g.Words > 0 {
			g.Phase = "over"
		}
	case "resume":
		if g.Phase == "over" {
			g.Phase = "setup"
			g.Round++
		}
	case "new":
		*g = Hints{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds, Used: g.Used}
	}
	return nil
}

func (g *Hints) view(r *Room, m *Member) any {
	past := g.Past
	if past == nil {
		past = []Past{}
	}
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "pool": r.drawable(), "done": []string{}, "words": g.Words, "points": g.Points}
	if g.Phase == "over" {
		view["past"] = past
	}
	if g.Phase == "setup" || g.Phase == "over" {
		return view
	}
	// Only who writes may know the word. Not a host who just runs the big screen: whoever guesses can see that one, too.
	knows := slices.Contains(g.Writers, m.ID) || g.Phase == "show"
	view["guesser"], view["writers"], view["openAt"], view["endsAt"], view["knows"] = g.Guesser, g.Writers, g.OpenAt, g.EndsAt, knows
	if knows {
		view["word"] = g.Word
	}
	if g.Phase == "write" {
		view["mine"] = g.Hints[m.ID]
		view["done"] = r.those(func(id string) bool { return g.Hints[id] != "" })
		return view
	}
	gone, hints := list(g.Gone), []Said{}
	for _, id := range g.Writers {
		if lost := slices.Contains(gone, id); g.Hints[id] != "" && (knows || !lost) {
			hints = append(hints, Said{id, g.Hints[id]})
		}
	}
	view["hints"], view["gone"] = hints, gone
	if g.Phase == "show" {
		view["guess"], view["right"] = g.Guess, g.Right
	}
	return view
}

func (g *Hints) left(r *Room, id string) {
	g.Writers, g.Had, g.Gone = without(g.Writers, id), without(g.Had, id), without(g.Gone, id)
	delete(g.Hints, id)
	if (g.Phase == "write" || g.Phase == "guess") && (id == g.Guesser || len(g.Writers) == 0) { // This word doesn't count.
		g.Phase = "setup"
		g.Round++
	}
}

func (g *Hints) next() int64 {
	if (g.Phase == "write" || g.Phase == "guess") && g.EndsAt > 0 {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Hints) wake(*Room, int64) {
	if g.Phase == "write" {
		g.ask()
	} else {
		g.reveal("")
	}
}
