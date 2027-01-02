package fair

import (
	"fmt"
	"slices"
)

// Three is for the teams of the room. Everybody writes words, and the teams guess all of them three times:
// first somebody explains them, then with only one word, and then without any.
type Three struct {
	Phase   string // write, ready, play, show, over
	Round   int    // Goes up with each turn.
	Each    int    // How many words everybody writes.
	Seconds int    // For one turn.
	Sheets  map[string][]string
	Words   []string // All that are in the game.
	Stage   int      // Which of the three rounds it is.
	Pile    []string // What nobody has guessed yet in this one. The first is the one to explain.
	Turns
	Card   int    // Goes up with each word, so two taps never count for two words.
	Got    []Past // The words of this turn.
	OpenAt int64
	EndsAt int64
	Scores map[string]int // By the names of the teams.
	Won    []string       // Who got the points of the room for it.
}

const (
	threeLeast = 4 // Words.
	threeMost  = 5 // Words of one person.
)

func newThree(round, each, seconds int) *Three {
	return &Three{Phase: "write", Round: round, Each: each, Seconds: seconds, Sheets: map[string][]string{}, Scores: map[string]int{}}
}

// words are all that people wrote. What two of them had is in there once.
func (g *Three) words(r *Room) []string {
	all, had := []string{}, map[string]int{}
	for _, m := range r.Members {
		for _, word := range g.Sheets[m.ID] {
			if key := hintKey(word); !known(had, key) {
				had[key]++
				all = append(all, word)
			}
		}
	}
	return all
}

// turn is for the next team with at least two people who are here: one to explain, and one to guess.
func (g *Three) turn(r *Room) error {
	if !g.pass(r, 2, anyTeam) {
		return nobodyHere
	}
	g.ready()
	return nil
}

func (g *Three) ready() {
	g.Pile = shuffled(slices.Clone(g.Pile)) // Whoever had the last word of a turn knows it. It shouldn't be the next one.
	g.Phase, g.Got = "ready", nil
	g.Round++
}

func (g *Three) start(r *Room) error {
	teams := r.joined()
	if err := r.enough(teams, 2); err != nil {
		return err
	}
	words := g.words(r)
	if len(words) < threeLeast {
		return oops(fmt.Sprintf("This needs at least %d different words.", threeLeast))
	}
	g.Words, g.Pile, g.Stage = words, words, 1
	g.Turns, g.Scores, g.Won = order(teams), map[string]int{}, nil
	return g.turn(r)
}

func (g *Three) ended() bool { return g.Stage == 3 && len(g.Pile) == 0 }

func (g *Three) finish(r *Room) {
	g.Phase, g.Won = "over", r.award(g.Scores)
}

// remixed is when the teams are gone. In the middle of a game, the words are still good for another one.
func (g *Three) remixed() {
	if g.Phase == "write" {
		return
	}
	sheets := g.Sheets
	if g.Phase == "over" {
		sheets = map[string][]string{}
	}
	*g = *newThree(g.Round+1, g.Each, g.Seconds)
	g.Sheets = sheets
}

func (g *Three) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "write":
		if g.Phase != "write" || !r.inDraws(m) {
			return nil
		}
		words := []string{}
		for _, word := range a.Choices {
			if len(words) == threeMost {
				break
			}
			if word = tidy(word, 40); word != "" {
				words = append(words, word)
			}
		}
		if len(words) == 0 {
			return oops("Please write something.")
		}
		g.Sheets[m.ID] = words
		return nil
	case "go", "got", "pass":
		if m.ID != g.Speaker || a.Round != g.Round {
			return nil
		}
		if a.Do == "go" {
			if g.Phase == "ready" {
				g.Phase, g.OpenAt, g.EndsAt = "play", now(), until(g.Seconds)
				g.Card++
			}
			return nil
		}
		if g.Phase != "play" || a.N != g.Card || a.at > g.EndsAt {
			return nil
		}
		if a.Do == "pass" {
			if len(g.Pile) == 1 {
				return oops("That's the last word. You can do it!")
			}
			g.Pile = append(slices.Clone(g.Pile[1:]), g.Pile[0])
			g.Card++
			return nil
		}
		g.Got = append(g.Got, Past{g.Pile[0], true})
		g.Scores[g.Team]++
		g.Pile = g.Pile[1:]
		g.Card++
		if len(g.Pile) == 0 {
			g.Phase = "show"
		}
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "each":
		if g.Phase == "write" {
			g.Each = min(max(a.N, 1), threeMost)
		}
	case "start", "next":
		if a.Round != g.Round || a.Do == "start" && g.Phase != "write" || a.Do == "next" && g.Phase != "show" {
			return nil
		}
		if a.Seconds > 0 {
			g.Seconds = min(max(a.Seconds, 10), 300)
		}
		if a.Do == "next" && g.ended() {
			g.finish(r)
			return nil
		}
		before := *g
		var err error
		if a.Do == "start" {
			err = g.start(r)
		} else {
			if len(g.Pile) == 0 {
				g.Stage++
				g.Pile = g.Words
			}
			err = g.turn(r)
		}
		if err != nil {
			*g = before
		}
		return err
	case "other": // Who should explain can't, or doesn't want to.
		if g.Phase != "ready" || a.Round != g.Round {
			return nil
		}
		if err := g.other(r); err != nil {
			return err
		}
		g.ready()
	case "stop": // Before they have started, the team has to wait for its next turn.
		if (g.Phase == "play" || g.Phase == "ready") && a.Round == g.Round {
			g.Phase = "show"
		}
	case "mark": // A tap too many, or a word that wasn't explained as it should be.
		if g.Phase != "show" || a.Round != g.Round || a.N < 0 || a.N >= len(g.Got) || g.Got[a.N].Right == a.On {
			return nil
		}
		word := g.Got[a.N].Word
		g.Got[a.N].Right = a.On
		if a.On {
			g.Scores[g.Team]++
			g.Pile = without(g.Pile, word)
		} else {
			g.Scores[g.Team]--
			g.Pile = append(slices.Clone(g.Pile), word)
		}
	case "finish":
		if g.Phase == "show" {
			g.finish(r)
		}
	case "resume":
		if g.Phase == "over" && !g.ended() {
			r.takeBack(g.Won)
			g.Phase, g.Won = "show", nil
		}
	case "new":
		*g = *newThree(g.Round+1, g.Each, g.Seconds)
	}
	return nil
}

func (g *Three) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "each": g.Each, "seconds": g.Seconds, "pool": r.drawable(), "done": []string{}}
	if g.Phase == "write" {
		view["mine"] = g.Sheets[m.ID]
		view["done"] = r.those(func(id string) bool { return len(g.Sheets[id]) > 0 })
		return view
	}
	view["stage"], view["left"], view["all"], view["scores"], view["teams"] = g.Stage, len(g.Pile), len(g.Words), g.Scores, g.Teams
	view["team"], view["speaker"], view["count"] = g.Team, g.Speaker, len(g.Got)
	switch g.Phase {
	case "play":
		view["openAt"], view["endsAt"] = g.OpenAt, g.EndsAt
		if m.ID == g.Speaker { // Nobody else, also not the host: everybody can see the big screen.
			view["word"], view["card"] = g.Pile[0], g.Card
		}
	case "show":
		view["got"] = list(g.Got)
	case "over":
		view["won"], view["ended"] = list(g.Won), g.ended()
	}
	return view
}

func (g *Three) left(r *Room, id string) {
	delete(g.Sheets, id)
	g.Had = without(g.Had, id)
	if id == g.Speaker && (g.Phase == "ready" || g.Phase == "play") {
		g.Phase = "show"
	}
}

func (g *Three) next() int64 {
	if g.Phase == "play" {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Three) wake(*Room, int64) { g.Phase = "show" }
