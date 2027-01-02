package fair

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Guests and hosts do all kinds of things in a random order: nothing may end in a mistake, and no state may be one that the pages can't show.
func TestChaos(t *testing.T) {
	first, runs := uint64(1), 30
	if n, err := strconv.Atoi(os.Getenv("CHAOS")); err == nil { // CHAOS=5000 go test -run TestChaos ./internal/fair
		runs, first = n, uint64(time.Now().UnixNano())
	}
	for seed := first; seed < first+uint64(runs); seed++ {
		chaos(t, seed)
		if t.Failed() {
			t.Fatalf("seed %d", seed)
		}
	}
}

func chaos(t *testing.T, seed uint64) {
	defer func() {
		if trouble := recover(); trouble != nil {
			panic(fmt.Sprintf("seed %d: %v", seed, trouble))
		}
	}()
	luck := rand.New(rand.NewPCG(seed, 7))
	games := []string{"groups", "three", "top", "dontsay", "spies", "race", "tug", "quiz", "hints", "coin"}
	p := newPlay(t, "groups", 4+luck.IntN(6))
	defer func() { // Or its timer would look at the clock of the next one.
		p.room.mu.Lock()
		defer p.room.mu.Unlock()
		p.room.close()
	}()
	steady := seed%3 == 0 // Some stay with one game, or they would never see the end of a long one.
	log := []string{}
	pick := func(all ...string) string { return all[luck.IntN(len(all))] }
	page := func(m *Member) {
		p.room.conns[&conn{room: p.room, member: m, dirty: make(chan struct{}, 1), quick: make(chan struct{}, 1), out: make(chan []byte, 32)}] = true
	}
	for step := range 500 {
		r := p.room
		who := 0
		if luck.IntN(3) > 0 {
			who = luck.IntN(len(r.Members))
		}
		a := Action{Round: -1, N: luck.IntN(12) - 1, Seconds: luck.IntN(100) - 5, On: luck.IntN(2) > 0, Text: pick("x", "", "hot dog", "two words", "é", "🎉", strings.Repeat("y", 90))}
		a.Choices = []string{pick("a", "b", "c", ""), fmt.Sprint(luck.IntN(50)), fmt.Sprint(luck.IntN(50)), strings.Repeat("z", 1+luck.IntN(50))}
		a.Ink = &Ink{First: a.On, At: []int{1, 2, luck.IntN(3000) - 1000, 4}[:2+2*luck.IntN(2)]}
		a.Questions = []Question{{Text: "?", Choices: []string{"a", "b"}, Seconds: 5}}
		if teams := r.teams(); len(teams) > 0 {
			a.Value = teams[luck.IntN(len(teams))].Name
		}
		// Most taps are good ones, or nothing would ever go on.
		switch {
		case r.Three != nil && r.Game == "three":
			a.Round = r.Three.Round
			if luck.IntN(2) > 0 {
				a.N = r.Three.Card
			}
			if i := p.index(r.Three.Speaker); i >= 0 && luck.IntN(2) > 0 {
				who = i
			}
			a.Do = pick("write", "start", "start", "next", "go", "go", "got", "got", "pass", "stop", "mark", "other", "finish", "resume", "each", "new")
		case r.Top != nil && r.Game == "top":
			a.Round = r.Top.Round
			if q := r.Top.Question; len(q.Answers) > 0 && luck.IntN(3) > 0 {
				a.Text = q.Answers[luck.IntN(6)][0]
			}
			a.Do = pick("next", "next", "answer", "answer", "answer", "skip", "reveal", "finish", "resume", "new")
		case r.Dontsay != nil && r.Game == "dontsay":
			a.Round = r.Dontsay.Round
			if luck.IntN(2) > 0 {
				a.N = r.Dontsay.Number
			}
			if i := p.index(r.Dontsay.Speaker); i >= 0 && luck.IntN(2) > 0 {
				who = i
			}
			a.Do = pick("start", "next", "go", "go", "got", "said", "pass", "stop", "mark", "other", "finish", "resume", "new")
		case r.Spies != nil && r.Game == "spies":
			a.Round = r.Spies.Round
			if i := p.index(r.Spies.Chiefs[r.Spies.Side]); i >= 0 && r.Spies.Phase == "clue" && luck.IntN(2) == 0 {
				who = i
			}
			a.Do, a.N = pick("start", "start", "clue", "clue", "turn", "turn", "turn", "enough", "skip", "other", "team", "new"), luck.IntN(26)-1
		case r.Race != nil && r.Game == "race":
			a.Round = r.Race.Round
			if luck.IntN(4) == 0 {
				a.Text = r.Race.Word
			}
			a.Do = pick("next", "next", "ink", "ink", "ink", "undo", "wipe", "guess", "reveal", "finish", "resume", "new")
		case r.Tug != nil && r.Game == "tug":
			a.Round, a.Do = r.Tug.Round, pick("start", "pull", "pull", "mix", "own", "team", "new")
		case r.Quiz != nil && r.Game == "quiz":
			a.Round, a.Do = r.Quiz.Round, pick("teams", "start", "answer", "answer", "skip", "next", "next", "stop", "save")
		case r.Hints != nil && r.Game == "hints":
			a.Round, a.Do = r.Hints.Round, pick("next", "hint", "hint", "guess", "pass", "skip", "mark", "finish", "resume", "new")
			if a.Do == "skip" {
				a.Value = r.Hints.Phase
			}
		case r.Coin != nil && r.Game == "coin":
			a.Round, a.Do, a.N = r.Coin.Round, pick("start", "pick", "pick", "pick", "next", "new"), luck.IntN(3)
		default:
			a.Round, a.Do = -1, pick("shuffle", "shuffle", "shuffle", "points", "clear")
			if r.Groups != nil {
				a.Round = r.Groups.Round
			}
			a.N = 1 + luck.IntN(4)
		}
		if a.Do == "new" && luck.IntN(4) > 0 {
			a.Do = "start"
		}
		if slices.Contains([]string{"start", "next", "mark", "finish", "resume", "other", "stop", "skip", "reveal", "each", "team", "teams", "new", "shuffle"}, a.Do) && luck.IntN(4) > 0 {
			who, a.N = 0, luck.IntN(3)+1 // Groups of two or three can play the most.
			if a.Do == "mark" {
				a.N--
			}
		}
		if g := r.Spies; r.Game == "spies" && g.Phase == "guess" && luck.IntN(2) == 0 {
			if here := without(r.here(g.Names[g.Side]), g.Chiefs[g.Side]); len(here) > 0 {
				who = p.index(here[0])
			}
		}
		if g := r.Race; r.Game == "race" && g.Phase == "draw" && luck.IntN(2) == 0 {
			for _, id := range g.Artists {
				who = p.index(id)
			}
			a.Do = pick("ink", "ink", "undo", "wipe")
		}
		if luck.IntN(12) == 0 {
			a.Round -= luck.IntN(3)
		}
		if luck.IntN(4) == 0 {
			r.mu.Lock() // A real timer may look at the clock right now.
			p.at += int64(luck.IntN(9000))
			r.mu.Unlock()
			r.wake()
		}
		if r.Game == "three" && r.Three.Phase == "play" && luck.IntN(2) == 0 {
			who, a = p.index(r.Three.Speaker), Action{Do: "got", N: r.Three.Card, Round: r.Three.Round}
		}
		if r.Game == "groups" && len(r.teams()) > 1 && luck.IntN(3) == 0 {
			who, a = 0, Action{Do: "goto", Game: games[luck.IntN(len(games))]}
		}
		odd := luck.IntN(120)
		if steady && odd < 15 && r.Game != "groups" {
			odd = 120
		}
		switch odd {
		case 0, 1:
			who, a = 0, Action{Do: "goto", Game: games[luck.IntN(len(games))]}
		case 2, 3, 4:
			who, a = 0, Action{Do: "goto", Game: "groups"}
		case 5:
			who, a = 0, Action{Do: "out", ID: p.id(luck.IntN(len(r.Members))), On: luck.IntN(2) > 0}
		case 6:
			who, a = 0, Action{Do: "hostPlays", On: luck.IntN(2) > 0}
		case 7:
			if len(r.Members) > 3 {
				who, a = 0, Action{Do: "kick", ID: p.id(luck.IntN(len(r.Members)))}
			}
		case 8:
			if who > 0 && len(r.Members) > 3 {
				a = Action{Do: "leave"}
			}
		case 9:
			if r.join(fmt.Sprint("Late ", step), "owl"); luck.IntN(2) > 0 {
				page(r.Members[len(r.Members)-1])
			}
		case 10:
			for c := range r.conns {
				if luck.IntN(3) == 0 {
					delete(r.conns, c)
				}
			}
		case 11:
			for _, m := range r.Members {
				page(m)
			}
		case 12: // A restart: everything comes from the file again.
			r.mu.Lock()
			data, err := json.Marshal(r)
			r.mu.Unlock()
			if err != nil {
				t.Fatal(err)
			}
			again := &Room{hub: r.hub, conns: map[*conn]bool{}}
			if err := json.Unmarshal(data, again); err != nil {
				t.Fatal(err)
			}
			r.mu.Lock()
			r.close()
			r.mu.Unlock()
			p.room, r = again, again
			for _, m := range r.Members {
				page(m)
			}
		}
		log = append(log, fmt.Sprintf("%d %s %s %d %d", who, r.Game, a.Do, a.N, a.Round))
		func() {
			defer func() {
				if trouble := recover(); trouble != nil {
					t.Log(strings.Join(log[max(0, len(log)-25):], "\n"))
					panic(trouble)
				}
			}()
			p.try(min(max(who, 0), len(r.Members)-1), a) // Somebody may have left.
			check(p)
		}()
		if t.Failed() {
			t.Log(strings.Join(log[max(0, len(log)-25):], "\n"))
			return
		}
	}
}

// check looks at everything that the pages get, and at what may never be.
func check(p *play) {
	p.t.Helper()
	r := p.room
	for who, m := range r.Members {
		s := p.sees(who)
		for _, name := range []string{"got", "clues", "tries", "cards", "answers", "won", "teams", "past", "hints", "done", "pool", "letters", "gone"} {
			if r.Game != "" && strings.Contains(s[strings.Index(s, `"view"`):], `"`+name+`":null`) {
				p.t.Errorf("%s: %s is null", r.Game, name)
			}
		}
		if g := r.Spies; r.Game == "spies" && g.plays() && !slices.Contains(g.Chiefs[:], m.ID) && strings.Contains(s, `"kind":3`) {
			p.t.Error("somebody can see the trap")
		}
		if g := r.Race; r.Game == "race" && g.Phase == "draw" && strings.Contains(s, `"word":`) && g.Artists[g.side(r, m.ID)] != m.ID {
			p.t.Error("somebody can see the word of the race")
		}
		if g := r.Three; r.Game == "three" && g.Phase == "play" && strings.Contains(s, `"word":`) && g.Speaker != m.ID {
			p.t.Error("somebody can see the word of three rounds")
		}
	}
	in := map[string]bool{}
	for _, team := range r.teams() {
		if team.Points < 0 || team.Points > teamsMost || len(team.IDs) == 0 {
			p.t.Errorf("team %+v", team)
		}
		for _, id := range team.IDs {
			if in[id] || r.member(id) == nil {
				p.t.Errorf("%s is in two teams, or gone", id)
			}
			in[id] = true
		}
	}
	p.room.mu.Lock()
	for c := range r.conns {
		r.news(c)
	}
	p.room.mu.Unlock()
}
