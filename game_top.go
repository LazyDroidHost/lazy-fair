package main

import (
	"slices"
)

// Top is for teams: a question with six hidden answers. One team after the other looks for them, and the best ones are worth the most.
type Top struct {
	Phase    string // setup, ask, show, over
	Round    int    // Goes up with each try, so only the first answer of a team counts.
	Seconds  int    // For each try. 0 is as long as they like.
	Asked    int    // How many questions there were.
	Question TopQuestion
	Found    []string       // By which team. Empty if nobody has.
	Misses   map[string]int // In this question.
	Tries    []TopTry       // The wrong ones.
	Last     TopTry         // What came last, right or wrong.
	First    string         // Which team began. The next one begins with the next question.
	Turns
	OpenAt int64
	EndsAt int64
	Scores map[string]int
	Won    []string
	Used   []string
}

type TopTry struct {
	Team  string `json:"team"`
	Text  string `json:"text"` // Empty if the time was over.
	Right bool   `json:"right"`
}

const topMisses = 2 // Then a team is out until the next question.

// topFind is which answer somebody means, or -1. What is exactly the same wins against what is only close.
func topFind(q TopQuestion, text string) int {
	guess := plain(text)
	for _, same := range []func(way string) bool{
		func(way string) bool { return alike(guess, plain(way)) },
		func(way string) bool { return within(text, way) },
		func(way string) bool { return len([]rune(guess)) > 4 && near(guess, plain(way)) },
	} {
		for i, ways := range q.Answers {
			if slices.ContainsFunc(ways, same) {
				return i
			}
		}
	}
	return -1
}

// turn is for the next team that isn't out. Without one, or without an answer that is left, the question is over.
func (g *Top) turn(r *Room) {
	g.Round++
	if !slices.Contains(g.Found, "") || !g.pass(r, 1, func(name string) bool { return g.Misses[name] < topMisses }) {
		g.Phase = "show"
		return
	}
	g.OpenAt, g.EndsAt = now(), until(g.Seconds)
}

func (g *Top) miss(r *Room, text string) {
	g.Misses[g.Team]++
	g.Last = TopTry{Team: g.Team, Text: text}
	g.Tries = append(g.Tries, g.Last)
	g.turn(r)
}

func (g *Top) ask(r *Room) {
	texts := []string{}
	for _, q := range topQuestions {
		texts = append(texts, q.Text)
	}
	text := unused(texts, &g.Used, 1)[0]
	g.Question = topQuestions[slices.Index(texts, text)]
	g.Found, g.Misses, g.Tries, g.Last = make([]string, len(g.Question.Answers)), map[string]int{}, nil, TopTry{}
	g.Phase, g.Team = "ask", g.First
	g.Asked++
	g.turn(r)
	g.First = g.Team
}

func (g *Top) remixed() {
	*g = Top{Phase: "setup", Round: g.Round + 1, Seconds: g.Seconds, Used: g.Used}
}

func (g *Top) act(r *Room, m *Member, a Action) error {
	if a.Do == "answer" {
		if g.Phase != "ask" || a.Round != g.Round || g.EndsAt > 0 && a.at > g.EndsAt || !r.inDraws(m) || !slices.Contains(r.here(g.Team), m.ID) {
			return nil
		}
		text := tidy(a.Text, 40)
		if plain(text) == "" {
			return nil
		}
		if slices.ContainsFunc(g.Tries, func(try TopTry) bool { return alike(plain(try.Text), plain(text)) }) {
			return oops("That was wrong before. Try something else!")
		}
		i := topFind(g.Question, text)
		if i < 0 {
			g.miss(r, text)
			return nil
		}
		if g.Found[i] != "" {
			return oops("That one is on the board already.")
		}
		g.Found[i] = g.Team
		g.Scores[g.Team] += len(g.Found) - i
		g.Last = TopTry{g.Team, g.Question.Answers[i][0], true}
		g.turn(r)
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
			teams := r.joined()
			if err := r.enough(teams, 1); err != nil {
				return err
			}
			g.Turns, g.Scores, g.First = order(teams), map[string]int{}, ""
		}
		if !slices.ContainsFunc(g.Teams, func(name string) bool { return len(r.here(name)) > 0 }) {
			return oops("Nobody from the teams is here.")
		}
		g.Seconds = limit(a.Seconds)
		g.ask(r)
	case "skip": // They don't know, or have fallen asleep.
		if g.Phase == "ask" && a.Round == g.Round {
			g.miss(r, "")
		}
	case "reveal":
		if g.Phase == "ask" && a.Round == g.Round {
			g.Phase = "show"
		}
	case "finish":
		if g.Phase == "show" {
			g.Phase, g.Won = "over", r.award(g.Scores)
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

func (g *Top) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "seconds": g.Seconds, "pool": r.drawable(), "done": []string{}}
	if g.Phase == "setup" {
		return view
	}
	view["teams"], view["scores"], view["asked"] = g.Teams, g.Scores, g.Asked
	if g.Phase == "over" {
		view["won"] = list(g.Won)
		return view
	}
	type answer struct {
		Text   string `json:"text"` // Empty as long as nobody has found it, for everybody: also the host can play.
		Team   string `json:"team"`
		Points int    `json:"points"`
	}
	answers := []answer{}
	for i, ways := range g.Question.Answers {
		one := answer{Team: g.Found[i], Points: len(g.Found) - i}
		if one.Team != "" || g.Phase == "show" {
			one.Text = ways[0]
		}
		answers = append(answers, one)
	}
	view["text"], view["answers"], view["misses"], view["last"], view["tries"] = g.Question.Text, answers, g.Misses, g.Last, list(g.Tries)
	if g.Phase == "ask" {
		view["team"], view["openAt"], view["endsAt"] = g.Team, g.OpenAt, g.EndsAt
	}
	return view
}

func (g *Top) left(r *Room, id string) {
	g.Had = without(g.Had, id)
	if g.Phase == "ask" && r.team(g.Team) == nil { // The whole team is gone.
		g.turn(r)
	}
}

func (g *Top) next() int64 {
	if g.Phase == "ask" && g.EndsAt > 0 {
		return g.EndsAt + votesLate
	}
	return 0
}

func (g *Top) wake(r *Room, at int64) { g.miss(r, "") }
