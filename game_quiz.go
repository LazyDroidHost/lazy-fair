package main

import (
	"cmp"
	"fmt"
	"slices"
)

// Quiz asks questions with two to four choices. Right answers get more points the faster they are.
type Quiz struct {
	Phase     string // setup, ask, show, over
	Round     int    // Goes up with each question, also over several games.
	Questions []Question
	At        int // The question that is on.
	OpenAt    int64
	EndsAt    int64
	Answers   map[string]Answer
	Scores    map[string]int
	Teams     bool           // The teams of the room play against each other.
	Points    map[string]int // By the names of the teams.
	Plus      map[string]int // What the last question brought them.
	Won       []string
}

type Question struct {
	Text    string   `json:"text"`
	Choices []string `json:"choices"`
	Right   int      `json:"right"`
	Seconds int      `json:"seconds"`
}

type Answer struct {
	Choice int
	Points int
}

const (
	quizReading = 3000 // Time to read the question before the choices come.
	quizLate    = 400  // For answers that were on their way when the time ended.
)

// cleanQuestions cuts what is too long. A draft may have holes, a quiz that starts may not.
func cleanQuestions(questions []Question, finished bool) ([]Question, error) {
	if len(questions) > 100 {
		return nil, oops("A quiz can have up to 100 questions.")
	}
	clean := make([]Question, 0, len(questions))
	for i, q := range questions {
		text := tidy(q.Text, 300)
		if finished && text == "" {
			return nil, oops(fmt.Sprintf("Question %d has no text.", i+1))
		}
		if len(q.Choices) > 4 {
			q.Choices = q.Choices[:4]
		}
		right := -1
		choices := []string{}
		for j, choice := range q.Choices {
			choice = tidy(choice, 120)
			if finished && choice == "" {
				continue
			}
			if j == q.Right {
				right = len(choices)
			}
			choices = append(choices, choice)
		}
		if finished && len(choices) < 2 {
			return nil, oops(fmt.Sprintf("Question %d needs at least two choices.", i+1))
		}
		if right < 0 {
			if finished {
				return nil, oops(fmt.Sprintf("Question %d has no right answer.", i+1))
			}
			right = 0
		}
		if q.Seconds == 0 {
			q.Seconds = 20
		}
		clean = append(clean, Question{text, choices, right, min(max(q.Seconds, 5), 300)})
	}
	return clean, nil
}

func (g *Quiz) ask(r *Room, i int) {
	if g.Teams {
		r.gather()
	}
	g.At, g.Phase, g.Answers = i, "ask", map[string]Answer{}
	g.Round++
	g.OpenAt = now() + quizReading
	g.EndsAt = g.OpenAt + int64(g.Questions[i].Seconds)*1000
}

func (g *Quiz) reveal(r *Room) {
	for id, answer := range g.Answers {
		g.Scores[id] += answer.Points
	}
	if g.Teams {
		g.share(r)
	}
	g.Phase = "show"
}

// share gives each team the average of its people, so the teams don't have to be equal. Who isn't here doesn't count, and neither does the host.
func (g *Quiz) share(r *Room) {
	g.Plus = map[string]int{}
	for _, team := range r.teams() {
		sum, n := 0, 0
		for _, id := range team.IDs {
			m := r.member(id)
			if answer, answered := g.Answers[id]; answered || m != nil && !m.Host && r.online(m) {
				sum += answer.Points
				n++
			}
		}
		g.Plus[team.Name] = (sum + n/2) / max(n, 1)
		g.Points[team.Name] += g.Plus[team.Name]
	}
}

// remixed is when the teams are gone. Then everybody plays on for themselves.
func (g *Quiz) remixed() {
	if g.Phase != "setup" {
		g.Teams = false
	}
}

func (g *Quiz) act(r *Room, m *Member, a Action) error {
	if a.Do == "answer" {
		if g.Phase != "ask" || a.Round != g.Round || m.Host || now() < g.OpenAt || a.at > g.EndsAt {
			return nil
		}
		q := g.Questions[g.At]
		if _, already := g.Answers[m.ID]; already || a.N < 0 || a.N >= len(q.Choices) {
			return nil
		}
		answer := Answer{Choice: a.N}
		if a.N == q.Right {
			limit := g.EndsAt - g.OpenAt
			answer.Points = int(1000 - 500*max(a.at-g.OpenAt, 0)/limit)
		}
		g.Answers[m.ID] = answer
		for _, other := range r.guests() {
			if _, answered := g.Answers[other.ID]; !answered && r.online(other) {
				return nil
			}
		}
		g.reveal(r)
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "teams":
		if g.Phase == "setup" {
			g.Teams = a.On
		}
	case "save":
		if g.Phase != "setup" {
			return nil
		}
		questions, err := cleanQuestions(a.Questions, false)
		if err != nil {
			return err
		}
		g.Questions = questions
	case "start":
		if g.Phase != "setup" {
			return nil
		}
		questions, err := cleanQuestions(a.Questions, true)
		if err != nil {
			return err
		}
		if len(questions) == 0 {
			return oops("Please add a question first.")
		}
		if len(r.guests()) == 0 {
			return oops("Nobody has joined yet.")
		}
		g.Questions, g.Scores = questions, map[string]int{}
		g.Teams = g.Teams && len(r.teams()) > 1
		g.Points, g.Plus, g.Won = map[string]int{}, nil, nil
		g.ask(r, 0)
	case "skip":
		if g.Phase == "ask" && a.Round == g.Round {
			g.reveal(r)
		}
	case "next":
		if g.Phase != "show" || a.Round != g.Round {
			return nil
		}
		if g.At+1 < len(g.Questions) {
			g.ask(r, g.At+1)
		} else {
			g.Phase = "over"
			if g.Teams {
				g.Won = r.award(g.Points)
			}
		}
	case "stop":
		*g = Quiz{Phase: "setup", Round: g.Round + 1, Questions: g.Questions, Teams: g.Teams}
	}
	return nil
}

func (g *Quiz) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "total": len(g.Questions), "teams": g.Teams}
	if g.Phase == "setup" {
		if m.Host {
			view["questions"] = g.Questions
		}
		return view
	}
	type score struct {
		ID    string `json:"id"`
		Score int    `json:"score"`
		Plus  int    `json:"plus"`
	}
	ranking := []score{}
	for _, p := range r.guests() {
		s := score{ID: p.ID, Score: g.Scores[p.ID]}
		if g.Phase == "show" {
			s.Plus = g.Answers[p.ID].Points
		}
		ranking = append(ranking, s)
	}
	slices.SortStableFunc(ranking, func(a, b score) int { return cmp.Compare(b.Score, a.Score) })
	view["ranking"] = ranking
	if g.Teams {
		view["scores"], view["won"] = g.Points, list(g.Won)
		if g.Phase == "show" {
			view["plus"] = g.Plus
		}
	}
	if g.Phase == "over" {
		return view
	}
	q := g.Questions[g.At]
	view["at"], view["text"], view["choices"] = g.At, q.Text, q.Choices
	view["openAt"], view["endsAt"], view["answered"] = g.OpenAt, g.EndsAt, len(g.Answers)
	if mine, answered := g.Answers[m.ID]; answered {
		view["mine"] = mine.Choice
		if g.Phase == "show" {
			view["points"] = mine.Points
		}
	}
	if g.Phase == "show" {
		counts := make([]int, len(q.Choices))
		for _, answer := range g.Answers {
			counts[answer.Choice]++
		}
		view["right"], view["counts"] = q.Right, counts
	}
	return view
}

func (g *Quiz) left(r *Room, id string) {
	delete(g.Answers, id)
	delete(g.Scores, id)
}

func (g *Quiz) next() int64 {
	if g.Phase == "ask" {
		return g.EndsAt + quizLate
	}
	return 0
}

func (g *Quiz) wake(r *Room, at int64) { g.reveal(r) }
