package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// play has a room with a host and some guests, and a clock that only moves when told.
type play struct {
	t    *testing.T
	room *Room
	at   int64
}

func newPlay(t *testing.T, game string, guests int) *play {
	t.Helper()
	p := &play{t: t, at: 1_000_000}
	real := now
	now = func() int64 { return p.at }
	t.Cleanup(func() { now = real })
	h, err := openHub(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p.room, _, err = h.open("Host", "fox", "")
	if err != nil {
		t.Fatal(err)
	}
	for i := range guests {
		if _, err := p.room.join(fmt.Sprint("Guest ", i+1), "owl"); err != nil {
			t.Fatal(err)
		}
	}
	for _, m := range p.room.Members { // Everybody has the page open.
		p.room.conns[&conn{room: p.room, member: m, dirty: make(chan struct{}, 1), quick: make(chan struct{}, 1), out: make(chan []byte, 32)}] = true
	}
	t.Cleanup(func() {
		p.room.mu.Lock()
		p.room.close()
		p.room.mu.Unlock()
	})
	p.do(0, Action{Do: "goto", Game: game})
	return p
}

// do lets somebody act: 0 is the host, 1 the first guest.
func (p *play) do(who int, a Action) {
	p.t.Helper()
	if err := p.try(who, a); err != nil {
		p.t.Fatalf("%s: %v", a.Do, err)
	}
}

func (p *play) try(who int, a Action) error {
	p.room.mu.Lock()
	defer p.room.mu.Unlock()
	if a.Game == "" && a.Do != "goto" {
		a.Game = p.room.Game
	}
	if a.at == 0 {
		a.at = p.at
	}
	return p.room.act(p.room.Members[who], a)
}

func (p *play) id(who int) string { return p.room.Members[who].ID }

// sees is the whole state that a member's page gets, as text.
func (p *play) sees(who int) string {
	p.room.mu.Lock()
	defer p.room.mu.Unlock()
	return string(p.room.state(p.room.Members[who]))
}

func (p *play) view(who int) map[string]any {
	var state struct{ View map[string]any }
	if err := json.Unmarshal([]byte(p.sees(who)), &state); err != nil {
		p.t.Fatal(err)
	}
	return state.View
}

func want[T comparable](t *testing.T, what string, got, wanted T) {
	t.Helper()
	if got != wanted {
		t.Errorf("%s: got %v, want %v", what, got, wanted)
	}
}

func TestRps(t *testing.T) {
	p := newPlay(t, "rps", 3)
	g := p.room.Rps
	p.do(1, Action{Do: "any"})
	want(t, "fighters after a guest wants any two", g.Fighters, [2]string{})
	for c := range p.room.conns { // Somebody who isn't here can't fight.
		if c.member == p.room.Members[3] {
			delete(p.room.conns, c)
			defer func() { p.room.conns[c] = true }()
		}
	}
	chosen := map[string]int{}
	for range 3000 {
		p.do(0, Action{Do: "any"})
		chosen[g.Fighters[0]]++
		chosen[g.Fighters[1]]++
	}
	for who := range 3 {
		if n := chosen[p.id(who)]; n < 1850 || n > 2150 {
			t.Errorf("person %d was chosen %d times instead of about 2000", who, n)
		}
	}
	want(t, "people who were chosen", len(chosen), 3)
	if p.try(1, Action{Do: "start", IDs: []string{p.id(0), p.id(1)}, N: 2}) == nil {
		t.Error("a guest can start a fight")
	}
	p.do(0, Action{Do: "start", IDs: []string{p.id(1), p.id(2)}, N: 2, Seconds: 9})
	want(t, "seconds to choose", g.Seconds, 5)
	p.do(1, Action{Do: "pick", Text: "rock", Round: g.Round})
	want(t, "choice before the time starts", g.Picks[0], "")
	pick := func(a, b string) {
		p.at = g.OpenAt
		p.do(1, Action{Do: "pick", Text: a, Round: g.Round})
		p.do(3, Action{Do: "pick", Text: "rock", Round: g.Round}) // Only watches.
		want(t, "phase after one pick", g.Phase, "pick")
		if fmt.Sprint(p.view(2)["picks"], p.view(0)["picks"]) != "[ ] [ ]" {
			t.Error("the other fighter or the host can peek")
		}
		p.do(1, Action{Do: "pick", Text: "paper", Round: g.Round}) // Too late to change it.
		p.do(2, Action{Do: "pick", Text: b, Round: g.Round})
	}
	pick("rock", "scissors")
	want(t, "wins", g.Wins, [2]int{1, 0})
	old := g.Round
	p.do(2, Action{Do: "next", Round: old})
	want(t, "round after a fighter wants to go on", g.Round, old)
	p.do(0, Action{Do: "next", Round: old})
	p.do(0, Action{Do: "next", Round: old}) // Two taps.
	want(t, "round", g.Round, old+1)
	pick("rock", "rock")
	want(t, "wins after a tie", g.Wins, [2]int{1, 0})
	p.do(0, Action{Do: "next", Round: g.Round})
	pick("scissors", "rock")
	want(t, "wins", g.Wins, [2]int{1, 1})
	p.do(0, Action{Do: "next", Round: g.Round})
	pick("paper", "scissors")
	want(t, "phase", g.Phase, "over")
	want(t, "wins", g.Wins, [2]int{1, 2})
	p.do(2, Action{Do: "rematch", Round: g.Round})
	want(t, "phase after a fighter wants a rematch", g.Phase, "over")
	p.do(0, Action{Do: "rematch", Round: g.Round})
	want(t, "phase", g.Phase, "pick")
	p.do(0, Action{Do: "stop"})
	want(t, "fighters after starting over", g.Fighters, [2]string{p.id(1), p.id(2)})
	want(t, "wins after starting over", g.Wins, [2]int{0, 0})
	want(t, "seconds after starting over", g.Seconds, 5)

	// Who is too slow loses, and if both are, nobody wins.
	p.do(0, Action{Do: "start", IDs: []string{p.id(1), p.id(2)}, N: 2})
	want(t, "seconds to choose if nobody says", g.EndsAt-g.OpenAt, 3000)
	late := func() {
		p.room.mu.Lock()
		p.at = g.next()
		p.room.mu.Unlock()
		p.room.wake()
	}
	late()
	want(t, "phase when nobody chooses", g.Phase, "show")
	want(t, "wins when nobody chooses", g.Wins, [2]int{0, 0})
	p.do(0, Action{Do: "next", Round: g.Round})
	p.at = g.EndsAt + 100
	p.do(1, Action{Do: "pick", Text: "rock", Round: g.Round})                    // Too late.
	p.do(2, Action{Do: "pick", Text: "rock", Round: g.Round, at: g.EndsAt - 10}) // Was on its way.
	late()
	want(t, "wins when one is too slow", g.Wins, [2]int{0, 1})
	p.do(0, Action{Do: "kick", ID: p.id(1)})
	want(t, "phase without a fighter", g.Phase, "setup")
}

func TestBuzzer(t *testing.T) {
	p := newPlay(t, "buzzer", 4)
	g := p.room.Buzzer
	p.do(1, Action{Do: "buzz", Round: 0})
	want(t, "buzzes before it opens", len(g.Buzzes), 0)
	p.do(0, Action{Do: "open", Round: 0})
	want(t, "countdown", g.OpenAt-p.at, 3000)
	p.at += 2900
	p.do(1, Action{Do: "buzz", Round: 1})
	p.do(1, Action{Do: "early", Round: 1})
	want(t, "buzzes during the countdown", len(g.Buzzes), 0)
	p.at = g.OpenAt + buzzEarly - 1
	p.do(1, Action{Do: "buzz", Round: 1})
	want(t, "buzzes of somebody who tapped too early", len(g.Buzzes), 0)
	if p.view(1)["early"] != true || p.view(2)["early"] != false {
		t.Error("the wrong one was too early")
	}
	p.at = g.OpenAt - 100
	p.at += 1100
	p.do(2, Action{Do: "buzz", Round: 1, at: p.at - 10})
	p.do(3, Action{Do: "buzz", Round: 1, at: p.at - 200}) // Arrived later, but was faster: it has a slow connection.
	p.do(2, Action{Do: "buzz", Round: 1})
	p.do(0, Action{Do: "buzz", Round: 1})
	want(t, "buzzes", len(g.Buzzes), 2)
	want(t, "first", g.Buzzes[0], Buzz{ID: p.id(3), Ms: 800})
	want(t, "second", g.Buzzes[1], Buzz{ID: p.id(2), Ms: 990})
	p.do(0, Action{Do: "points", N: 5})
	p.do(0, Action{Do: "mark", ID: p.id(3), N: -1, Round: 1})
	want(t, "phase after a wrong answer", g.Phase, "open")
	p.do(0, Action{Do: "mark", ID: p.id(2), N: 1, Round: 1})
	want(t, "phase after a right answer", g.Phase, "closed")
	want(t, "score", g.Scores[p.id(2)], 5)
	p.do(0, Action{Do: "mark", ID: p.id(2), N: 0, Round: 1})
	want(t, "score after taking it back", g.Scores[p.id(2)], 0)
	p.do(1, Action{Do: "buzz", Round: 1})
	want(t, "buzzes after it closed", len(g.Buzzes), 2)
	p.do(0, Action{Do: "open", Round: 1})
	p.do(0, Action{Do: "open", Round: 1}) // Two taps.
	want(t, "round", g.Round, 2)
	p.do(0, Action{Do: "close"})
	want(t, "phase after the host closes the buzzers", g.Phase, "closed")
	want(t, "the room is closed with them", p.room.closed, false)
	p.do(0, Action{Do: "open", Round: 2})
	p.do(0, Action{Do: "close"})
	p.do(1, Action{Do: "buzz", Round: 1}) // Was for the round before.
	want(t, "buzzes", len(g.Buzzes), 0)
	want(t, "earlier rounds", len(g.Past[0].Buzzes), 2)
	p.do(0, Action{Do: "kick", ID: p.id(3)})
	want(t, "earlier buzzes of somebody who left", len(g.Past[0].Buzzes), 1)
	p.do(0, Action{Do: "finish"})
	p.do(0, Action{Do: "open", Round: g.Round})
	p.do(0, Action{Do: "mark", ID: p.id(2), N: 1, Round: g.Round})
	want(t, "phase at the podium", g.Phase, "over")
	p.do(0, Action{Do: "resume"})
	want(t, "phase after the podium", g.Phase, "closed")
	p.do(0, Action{Do: "wait", N: 1})
	p.do(0, Action{Do: "clear"})
	want(t, "round after starting over", p.view(0)["number"], any(0.0))
	p.do(0, Action{Do: "open", Round: g.Round})
	want(t, "first round after starting over", p.view(0)["number"], any(1.0))
	want(t, "the countdown that was chosen", g.OpenAt-p.at, 1000)
	p.at = g.OpenAt
	p.do(1, Action{Do: "buzz", Round: 1}) // Was for the first round before.
	want(t, "buzzes", len(g.Buzzes), 0)
	want(t, "points for a right answer", g.Points, 5)
}

func TestWheel(t *testing.T) {
	p := newPlay(t, "wheel", 3)
	g := p.room.Wheel
	p.do(1, Action{Do: "spin"})
	want(t, "spins by a guest", g.Spin, 0)
	p.do(0, Action{Do: "once", On: true})
	seen := map[string]bool{}
	for i := range 3 {
		p.do(0, Action{Do: "spin", Round: i})
		p.do(0, Action{Do: "spin", Round: i + 1}) // Still spinning.
		want(t, "spins", g.Spin, i+1)
		want(t, "winner", g.IDs[g.Winner], g.Won[0])
		seen[g.Won[0]] = true
		p.at += spinTime
	}
	want(t, "different winners", len(seen), 3)
	want(t, "the host wins", seen[p.id(0)], false)
	if p.try(0, Action{Do: "spin", Round: 3}) == nil {
		t.Error("an empty wheel spins")
	}
	p.do(0, Action{Do: "hostPlays", On: true})
	p.do(0, Action{Do: "spin", Round: 3})
	want(t, "the only one left", g.Won[0], p.id(0))

	p.do(0, Action{Do: "clear"})
	p.do(0, Action{Do: "once", On: false})
	p.do(0, Action{Do: "out", ID: p.id(1), On: true})
	counts := map[string]int{}
	for range 3000 {
		p.at += spinTime
		p.do(0, Action{Do: "spin", Round: g.Spin})
		counts[g.Won[0]]++
	}
	want(t, "wins of somebody who sits out", counts[p.id(1)], 0)
	for _, who := range []int{0, 2, 3} {
		if n := counts[p.id(who)]; n < 850 || n > 1150 {
			t.Errorf("not fair: %d of 3000", n)
		}
	}
}

func TestGroups(t *testing.T) {
	sizes := func(people, size int, fewer bool) string {
		ids := []string{}
		for i := range people {
			ids = append(ids, fmt.Sprint(i))
		}
		all, out, names := map[string]bool{}, []string{}, map[string]bool{}
		for _, g := range makeGroups(ids, size, fewer) {
			out = append(out, fmt.Sprint(len(g.IDs)))
			names[g.Name] = true
			for _, id := range g.IDs {
				all[id] = true
			}
		}
		want(t, "people in groups", len(all), people)
		want(t, "different names", len(names), len(out))
		return strings.Join(out, " ")
	}
	want(t, "7 by 3", sizes(7, 3, false), "3 2 2")
	want(t, "7 by 3, fewer", sizes(7, 3, true), "4 3")
	want(t, "6 by 3", sizes(6, 3, false), "3 3")
	want(t, "2 by 5", sizes(2, 5, false), "2")
	want(t, "2 by 5, fewer", sizes(2, 5, true), "2")
	sizes(500, 2, false)

	p := newPlay(t, "groups", 5)
	p.do(0, Action{Do: "shuffle", N: 2})
	p.do(0, Action{Do: "shuffle", N: 2}) // Two taps.
	want(t, "round", p.room.Groups.Round, 1)
	want(t, "groups", len(p.room.Groups.Groups), 3)
}

func TestOrder(t *testing.T) {
	p := newPlay(t, "order", 4)
	first := map[string]int{}
	for i := range 2000 {
		p.do(0, Action{Do: "shuffle", Round: i})
		g := p.room.Order
		want(t, "people", len(g.IDs), 4)
		first[g.IDs[0]]++
	}
	for id, n := range first {
		if n < 400 || n > 600 {
			t.Errorf("not fair: %s is first %d times of 2000", id, n)
		}
	}
	p.do(0, Action{Do: "kick", ID: p.id(1)})
	want(t, "people", len(p.room.Order.IDs), 3)
}

func TestNumbers(t *testing.T) {
	for _, c := range []struct {
		text     string
		decimals int
		want     string
	}{
		{"12.34", 2, "12.34"}, {"12,5", 2, "12.5"}, {"1,234", 2, "1,234"}, {"1,234.5", 2, "1,234.5"}, {"0,125", 3, "0.125"}, {"1,234,567", 0, "1,234,567"},
		{"-0.05", 2, "-0.05"}, {".5", 1, "0.5"}, {"7.00", 0, "7"}, {"5.", 2, "5"}, {"+3", 0, "3"}, {"007", 0, "7"}, {"-0", 2, "0"}, {" 1 000 ", 0, "1,000"}, {"999999999999.999999", 6, "999,999,999,999.999999"},
		{"12.345", 2, ""}, {"1.5", 0, ""}, {"", 2, ""}, {".", 2, ""}, {"-", 2, ""}, {"1e5", 2, ""}, {"1.2.3", 2, ""}, {"abc", 2, ""}, {"1000000000000", 2, ""}, {"--1", 2, ""},
	} {
		got := ""
		if n, err := parseNumber(c.text, c.decimals); err == nil {
			got = formatNumber(n, c.decimals)
		}
		want(t, fmt.Sprintf("%q with %d decimals", c.text, c.decimals), got, c.want)
	}
}

func TestClosest(t *testing.T) {
	p := newPlay(t, "closest", 4)
	g := p.room.Closest
	if p.try(0, Action{Do: "start", Value: "12.345", N: 2}) == nil {
		t.Error("three decimals with two allowed")
	}
	p.do(0, Action{Do: "start", Value: "77.31", N: 2, Text: "How heavy is the pumpkin?"})
	guess := func(who int, value string, after int64) {
		p.at = g.OpenAt + after
		p.do(who, Action{Do: "guess", Value: value, Round: 1})
	}
	guess(1, "77.30", 9000)
	guess(2, "77.32", 4000) // As close, and faster.
	guess(3, "77.31", 1000)
	guess(3, "90", 5000) // Changes a perfect guess.
	guess(4, "77.3", 12000)
	guess(0, "77.31", 100) // The host knows it.
	for who := range 4 {
		if strings.Contains(p.sees(who+1), "77.31") {
			t.Error("a guest sees the number too early")
		}
	}
	if strings.Contains(p.sees(0), "77.3") {
		t.Error("the big screen shows a number too early")
	}
	p.do(0, Action{Do: "reveal", Round: 1})
	got := []string{}
	for _, guess := range g.Guesses {
		got = append(got, guess.ID)
	}
	if !slices.Equal(got, []string{p.id(2), p.id(1), p.id(4), p.id(3)}) {
		t.Errorf("wrong ranking: %v", g.Guesses)
	}
	want(t, "the winner is off by", p.view(1)["ranking"].([]any)[0].(map[string]any)["off"], any("0.01"))
	p.do(1, Action{Do: "guess", Value: "77.31", Round: 1})
	want(t, "guesses after the end", len(g.Guesses), 4)

	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", Value: "5", N: 0, Seconds: 999, Round: g.Round})
	want(t, "seconds to guess", g.EndsAt-g.OpenAt, 300_000)
	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", Value: "5", N: 0, Round: g.Round})
	want(t, "seconds to guess if nobody says", g.EndsAt-g.OpenAt, 30_000)
	late := func() {
		p.room.mu.Lock()
		p.at = g.next()
		p.room.mu.Unlock()
		p.room.wake()
	}
	p.at = g.EndsAt + 100
	p.do(1, Action{Do: "guess", Value: "5", Round: g.Round})                    // Too late.
	p.do(2, Action{Do: "guess", Value: "9", Round: g.Round, at: g.EndsAt - 10}) // Was on its way.
	late()
	want(t, "phase when the time is over", g.Phase, "done")
	want(t, "guesses", len(g.Guesses), 1)
	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", Value: "5", N: 0, Round: g.Round})
	late()
	want(t, "phase when nobody guesses", g.Phase, "done")
	want(t, "ranking when nobody guesses", len(p.view(1)["ranking"].([]any)), 0)
}

func TestQuiz(t *testing.T) {
	p := newPlay(t, "quiz", 2)
	g := p.room.Quiz
	p.do(0, Action{Do: "save", Questions: []Question{{Text: "Half a question", Choices: []string{"", ""}}}})
	if p.try(0, Action{Do: "start", Questions: g.Questions}) == nil {
		t.Error("half a question starts")
	}
	if strings.Contains(p.sees(1), "Half a question") {
		t.Error("guests see the questions early")
	}
	p.do(0, Action{Do: "start", Questions: []Question{
		{Text: "One?", Choices: []string{"", "a", "b"}, Right: 2, Seconds: 10},
		{Text: "Two?", Choices: []string{"a", "b", "c", "d"}, Right: 0, Seconds: 20},
	}})
	want(t, "the right one moves along with the empty one gone", g.Questions[0].Right, 1)
	p.do(1, Action{Do: "answer", N: 1, Round: g.Round})
	want(t, "answers while reading", len(g.Answers), 0)
	p.at = g.OpenAt
	p.do(1, Action{Do: "answer", N: 1, Round: g.Round, at: p.at - 50}) // A fast tap with a slow connection still counts.
	p.do(1, Action{Do: "answer", N: 0, Round: g.Round})
	if view := p.sees(2); strings.Contains(view, `"right"`) || strings.Contains(p.sees(1), `"points"`) {
		t.Error("the right answer is in the page too early")
	}
	p.room.mu.Lock()
	want(t, "wakes up at", g.next(), g.EndsAt+quizLate)
	p.at = g.EndsAt + quizLate
	p.room.mu.Unlock()
	p.room.wake()
	want(t, "phase when the time is over", g.Phase, "show")
	want(t, "points", g.Scores[p.id(1)], 1000)
	p.do(2, Action{Do: "answer", N: 1, Round: g.Round})
	want(t, "points after the end", g.Scores[p.id(2)], 0)
	p.do(0, Action{Do: "next", Round: g.Round})
	p.at = g.OpenAt + 10_000
	p.do(2, Action{Do: "answer", N: 0, Round: g.Round})
	p.do(1, Action{Do: "answer", N: 3, Round: g.Round})
	p.do(0, Action{Do: "skip", Round: g.Round})
	p.do(0, Action{Do: "skip", Round: g.Round})
	want(t, "points for half of the time", g.Scores[p.id(2)], 750)
	want(t, "points", g.Scores[p.id(1)], 1000)
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "phase", g.Phase, "over")
	p.do(0, Action{Do: "stop"})
	want(t, "questions are kept", len(g.Questions), 2)
}

func TestSanta(t *testing.T) {
	p := newPlay(t, "santa", 2)
	if p.try(0, Action{Do: "draw"}) == nil {
		t.Error("two people can draw")
	}
	p.do(0, Action{Do: "hostPlays", On: true})
	g := p.room.Santa
	p.do(1, Action{Do: "wishes", Wishes: []Wish{{"Purple socks", "shop.example/socks"}, {"", ""}}})
	p.do(2, Action{Do: "wishes", Wishes: []Wish{{"Green teapot", ""}}})
	if p.try(1, Action{Do: "wishes", Wishes: make([]Wish, 0)}) != nil || len(g.Wishes[p.id(1)]) != 0 {
		t.Error("wishes can't be taken back")
	}
	p.do(1, Action{Do: "wishes", Wishes: []Wish{{"Purple socks", "shop.example/socks"}}})
	if p.try(1, Action{Do: "wishes", Wishes: slices.Repeat([]Wish{{"One", ""}}, 11)}) == nil {
		t.Error("eleven wishes")
	}
	if strings.Contains(p.sees(0), "socks") {
		t.Error("the host sees wishes before the draw")
	}
	for range 200 {
		p.do(0, Action{Do: "draw", Round: g.Draw})
		if len(g.Pairs) != 3 {
			t.Fatal("somebody is missing")
		}
		gets := map[string]bool{}
		for santa, other := range g.Pairs {
			if santa == other {
				t.Fatal("somebody has themselves")
			}
			gets[other] = true
		}
		want(t, "people with a present", len(gets), 3)
	}
	for who := range 3 {
		mine := p.view(who)["mine"].(map[string]any)["id"].(string)
		want(t, "my person", mine, g.Pairs[p.id(who)])
		if who != 1 && strings.Contains(p.sees(who), "socks") != (mine == p.id(1)) {
			t.Error("wrong people see the socks")
		}
	}
	p.room.join("Latecomer", "owl")
	if p.view(3)["mine"] != nil {
		t.Error("a latecomer has a person")
	}
}

func TestSantaWithoutSomebody(t *testing.T) {
	p := newPlay(t, "santa", 5)
	g := p.room.Santa
	p.do(0, Action{Do: "draw"})
	for left := 4; left >= 2; left-- {
		p.do(0, Action{Do: "kick", ID: p.id(1)})
		want(t, "santas", len(g.Pairs), left)
		for santa, other := range g.Pairs {
			if santa == other || g.Pairs[other] == "" {
				t.Fatal("the circle is broken")
			}
		}
	}
	p.do(0, Action{Do: "kick", ID: p.id(1)})
	want(t, "santas", len(g.Pairs), 0)
}

func TestLinks(t *testing.T) {
	for link, wanted := range map[string]string{
		"https://shop.example/a?b=c#d": "https://shop.example/a?b=c#d", "shop.example": "https://shop.example", "http://shop.example:8080/x": "http://shop.example:8080/x", "": "",
		"javascript:alert(1)": "!", "javascript://shop.example/%0aalert(1)": "!", "data:text/html,x": "!", "https://bank.example@evil.example": "!", "ftp://shop.example": "!", "https://": "!", "hello world": "!", "https://localhost/x": "!",
	} {
		got, err := cleanLink(link)
		if err != nil {
			got = "!"
		}
		want(t, link, got, wanted)
	}
}

func TestOnlyTheHost(t *testing.T) {
	p := newPlay(t, "wheel", 2)
	for _, do := range []string{"goto", "hostPlays", "out", "kick", "closeRoom"} {
		if p.try(1, Action{Do: do, ID: p.id(2)}) == nil {
			t.Errorf("a guest can do %q", do)
		}
	}
	p.do(0, Action{Do: "kick", ID: p.id(0)})
	want(t, "people", len(p.room.Members), 3)
	// Nothing that guests send to a game of the host's may change anything or end the program.
	for _, game := range []string{"rps", "buzzer", "wheel", "groups", "order", "closest", "quiz", "santa", "poll", "sides", "likely", "lies", "odd", "bingo", "tug", "doodle", "hints", "coin", "three", "top", "dontsay", "spies", "race"} {
		p.do(0, Action{Do: "goto", Game: game})
		before := p.sees(0)
		actions := []string{"start", "open", "close", "mark", "points", "clear", "wait", "early", "finish", "resume", "spin", "once", "shuffle", "reveal", "new", "save", "skip", "next", "stop", "note", "draw", "undo", "rematch", "remove", "call", "mix", "wipe", "undo", "ink", "pull", "cross", "bingo", "hint", "guess", "pass", "pick", "write", "each", "go", "got", "other", "own", "team", "teams", "answer", "said", "clue", "turn", "enough", "nonsense"}
		for _, do := range actions {
			p.try(1, Action{Do: do, N: 3, Value: "5", Text: "x", IDs: []string{p.id(0), p.id(1)}})
		}
		want(t, "a guest in "+game, p.sees(0), before)
		// The host may do all of that, but a game never closes the room, leaves it, or sends somebody away.
		for _, do := range actions {
			p.try(0, Action{Do: do, N: 3, Value: "5", Text: "x", IDs: []string{p.id(0), p.id(1)}})
			if p.room.closed || len(p.room.Members) != 3 || p.room.Game != game {
				t.Fatalf("%q in %s is taken for something that the room does", do, game)
			}
		}
	}
}
