package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// fails is for what somebody should read a reason for.
func (p *play) fails(what string, who int, a Action) {
	p.t.Helper()
	if _, mine := p.try(who, a).(oops); !mine {
		p.t.Errorf("%s: no reason", what)
	}
}

// index is which member it is: 0 is the host.
// news is the quick part of the game for a page, as text. It needs the lock of the room.
func (p *play) news(c *conn) []byte {
	fresh := p.room.news(c)
	if fresh == nil {
		return nil
	}
	data, err := json.Marshal(fresh)
	if err != nil {
		p.t.Fatal(err)
	}
	return data
}

func (p *play) index(id string) int {
	return slices.IndexFunc(p.room.Members, func(m *Member) bool { return m.ID == id })
}

func (p *play) wakeAt(at int64) {
	p.t.Helper()
	p.at = at
	p.room.wake()
}

func TestPoll(t *testing.T) {
	p := newPlay(t, "poll", 3)
	g := p.room.Poll
	want(t, "choices for each person", g.Most, 1)
	want(t, "choices to add", g.Extra, 0)
	want(t, "minutes", g.Minutes, 5)
	start := Action{Do: "start", Text: "Lunch?", Choices: []string{"Pizza", " ", "Salad"}, N: 1, Minutes: 5}
	p.try(1, start)
	want(t, "phase after a guest wants to start", g.Phase, "setup")
	p.fails("one choice", 0, Action{Do: "start", Text: "Lunch?", Choices: []string{"Pizza"}})
	p.fails("no question", 0, Action{Do: "start", Choices: []string{"Pizza", "Salad"}})
	p.fails("the same twice", 0, Action{Do: "start", Text: "Lunch?", Choices: []string{"Pizza", "pizza"}})
	p.do(0, start)
	want(t, "choices", len(g.Choices), 2)
	want(t, "time", g.EndsAt-g.OpenAt, int64(5*60_000))

	vote := func(who, choice int, on bool) error {
		return p.try(who, Action{Do: "vote", N: choice, On: on, Round: g.Round})
	}
	vote(1, 1, true)
	vote(1, 2, true) // Only one is allowed, so it takes the place of the first.
	want(t, "votes", fmt.Sprint(g.Votes[p.id(1)]), "[2]")
	vote(1, 2, false)
	want(t, "voters after taking it back", len(g.Votes), 0)
	vote(1, 99, true)
	want(t, "voters after a choice that isn't there", len(g.Votes), 0)
	p.fails("nobody may add any", 1, Action{Do: "add", Text: "Soup", Round: g.Round})
	want(t, "choices when nobody may add any", len(g.Choices), 2)
	vote(1, 1, true)
	for _, who := range []int{0, 2} {
		if see := p.sees(who); strings.Contains(see, `"votes"`) || !strings.Contains(see, `"done":["`+p.id(1)+`"]`) {
			t.Error("the page shows votes too early, or doesn't say who has voted")
		}
	}
	p.wakeAt(g.EndsAt + 100)
	want(t, "phase while votes are on their way", g.Phase, "open")
	p.wakeAt(g.EndsAt + pollLate)
	want(t, "phase after the time", g.Phase, "done")
	if see := p.sees(2); !strings.Contains(see, `"text":"Pizza","votes":1`) || !strings.Contains(see, `"text":"Salad","votes":0`) || strings.Contains(see, `"mine":[1`) {
		t.Error("wrong result: " + see)
	}
	p.do(0, Action{Do: "new"})
	want(t, "choices that stay", len(g.Choices), 2)

	// Several choices, and some from the guests.
	p.do(0, Action{Do: "start", Text: "Lunch?", Choices: []string{"Pizza", "Salad", "Tacos"}, N: 2, Extra: 1, Minutes: 999, Round: g.Round})
	want(t, "most minutes", g.Minutes, 60)
	vote(1, 1, true)
	vote(1, 2, true)
	if vote(1, 3, true) == nil {
		t.Error("three votes, but only two are allowed")
	}
	p.fails("what is there already", 1, Action{Do: "add", Text: "TACOS", Round: g.Round})
	p.do(1, Action{Do: "add", Text: "Soup", Round: g.Round})
	p.fails("one more than allowed", 1, Action{Do: "add", Text: "Cake", Round: g.Round})
	want(t, "choices", len(g.Choices), 4)
	want(t, "more for me", p.view(1)["more"], any(0.0))
	want(t, "more for somebody else", p.view(2)["more"], any(1.0))
	vote(2, 4, true)
	p.try(1, Action{Do: "remove", N: 4})
	want(t, "choices after a guest wants to take one out", len(g.Choices), 4)
	p.do(0, Action{Do: "remove", N: 1}) // Not one that was there from the start.
	p.do(0, Action{Do: "remove", N: 4})
	want(t, "choices", len(g.Choices), 3)
	want(t, "voters", len(g.Votes), 1)
	p.do(0, Action{Do: "add", Text: "Curry", Round: g.Round}) // The host may always add one.
	want(t, "number of a new choice", g.Choices[3].ID, 5)
	p.do(0, Action{Do: "kick", ID: p.id(1)})
	want(t, "voters after one has left", len(g.Votes), 0)
	p.do(0, Action{Do: "reveal", Round: g.Round})
	vote(1, 2, true)
	want(t, "voters after the end", len(g.Votes), 0)
}

func TestPollEnds(t *testing.T) {
	p := newPlay(t, "poll", 3)
	g := p.room.Poll
	start := func(most, extra int, shared bool) {
		p.do(0, Action{Do: "new"})
		p.do(0, Action{Do: "start", Text: "Lunch?", Choices: []string{"Pizza", "Salad", "Tacos"}, N: most, Extra: extra, On: shared, Minutes: 5, Round: g.Round})
	}
	vote := func(who, choice int) { p.try(who, Action{Do: "vote", N: choice, On: true, Round: g.Round}) }
	everybody := func(choice int) {
		for who := 1; who <= 3; who++ {
			vote(who, choice)
		}
	}
	start(1, 0, false)
	vote(1, 1)
	vote(2, 1)
	want(t, "phase while one is missing", g.Phase, "open")
	vote(3, 2)
	want(t, "phase when all guests have voted", g.Phase, "done")
	start(2, 0, false)
	everybody(1)
	want(t, "phase while everybody has another vote", g.Phase, "open")
	everybody(2)
	want(t, "phase when all votes are used", g.Phase, "done")
	p.do(0, Action{Do: "hostPlays", On: true})
	start(1, 0, false)
	everybody(1)
	want(t, "phase while a host who plays is missing", g.Phase, "open")
	vote(0, 1)
	want(t, "phase when the host has voted, too", g.Phase, "done")
	p.do(0, Action{Do: "hostPlays"})
	start(1, 1, false)
	everybody(1)
	want(t, "phase when all have voted, but may add choices", g.Phase, "open")
	p.do(1, Action{Do: "reveal", Round: g.Round})
	want(t, "phase after a guest wants to close it", g.Phase, "open")
	p.do(0, Action{Do: "reveal", Round: g.Round})
	want(t, "phase after the host has closed it", g.Phase, "done")

	// Two more for the whole room.
	start(1, 2, true)
	p.do(0, Action{Do: "add", Text: "Curry", Round: g.Round}) // The host's don't count.
	p.do(1, Action{Do: "add", Text: "Soup", Round: g.Round})
	want(t, "more for the others", p.view(2)["more"], any(1.0))
	p.do(1, Action{Do: "add", Text: "Cake", Round: g.Round})
	p.fails("the room has added all", 2, Action{Do: "add", Text: "Rice", Round: g.Round})
	p.do(0, Action{Do: "remove", N: g.Choices[4].ID})
	p.do(2, Action{Do: "add", Text: "Rice", Round: g.Round})

	// Each person has an order of their own, and it stays. What was added comes last.
	order := func(id string) (ids []int) {
		for _, c := range g.mixed(id) {
			ids = append(ids, c.ID)
		}
		return ids
	}
	seen := map[string]int{}
	for i := range 6000 {
		ids := order(fmt.Sprint("person ", i))
		if !slices.Equal(ids, order(fmt.Sprint("person ", i))) {
			t.Fatal("the order changes")
		}
		want(t, "what was added", fmt.Sprint(ids[3:]), fmt.Sprint([]int{g.Choices[3].ID, g.Choices[4].ID, g.Choices[5].ID}))
		seen[fmt.Sprint(ids[:3])]++
	}
	want(t, "orders", len(seen), 6)
	for ids, n := range seen {
		if n < 850 || n > 1150 {
			t.Errorf("the order %s came %d times in 6000", ids, n)
		}
	}
	p.do(0, Action{Do: "reveal", Round: g.Round})
	if a, b := fmt.Sprint(p.view(1)["choices"]), fmt.Sprint(p.view(2)["choices"]); a != b {
		t.Error("the result has different orders")
	}
}

func TestSidesAndLikely(t *testing.T) {
	p := newPlay(t, "sides", 3)
	s := p.room.Sides
	p.fails("one side", 0, Action{Do: "start", Text: "Cats"})
	p.do(0, Action{Do: "start", Text: "Cats", Value: "Dogs"})
	p.do(1, Action{Do: "pick", N: 1, Round: s.Round})
	p.do(1, Action{Do: "pick", N: 0, Round: s.Round})
	p.do(2, Action{Do: "pick", N: 2, Round: s.Round})
	p.do(0, Action{Do: "pick", N: 1, Round: s.Round})
	want(t, "picks", len(s.Picks), 2)
	want(t, "side", s.Picks[p.id(1)], 0)
	p.do(0, Action{Do: "reveal", Round: s.Round})
	p.do(2, Action{Do: "pick", N: 1, Round: s.Round})
	want(t, "picks after the end", len(s.Picks), 2)

	p.do(0, Action{Do: "goto", Game: "likely"})
	g := p.room.Likely
	p.do(0, Action{Do: "start", Text: "get lost in a supermarket"})
	vote := func(who, whom int) { p.try(who, Action{Do: "vote", ID: p.id(whom), Round: g.Round}) }
	vote(1, 0) // The host isn't in the draws.
	want(t, "votes", len(g.Votes), 0)
	p.fails("no votes yet", 0, Action{Do: "reveal", Round: g.Round})
	vote(1, 2)
	vote(2, 2)
	if see := p.sees(0); strings.Contains(see, "counts") || p.view(3)["mine"] != "" {
		t.Error("votes can be seen too early")
	}
	want(t, "phase", g.Phase, "open")
	vote(3, 1)
	want(t, "phase when all guests have voted", g.Phase, "done")
	want(t, "counts", fmt.Sprint(p.view(0)["counts"]), fmt.Sprint(map[string]any{p.id(2): 2.0, p.id(1): 1.0}))
	p.do(0, Action{Do: "kick", ID: p.id(2)})
	want(t, "votes after the winner has left", len(g.Votes), 1)

	// A host who plays is waited for, too.
	p.do(0, Action{Do: "hostPlays", On: true})
	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", Text: "become a pirate", Round: g.Round})
	want(t, "time without a limit", g.next(), int64(0))
	vote(1, 0)
	vote(2, 0)
	want(t, "phase while a host who plays is missing", g.Phase, "open")
	vote(0, 1)
	want(t, "phase when the host has voted, too", g.Phase, "done")
}

func TestLimits(t *testing.T) {
	p := newPlay(t, "likely", 3)
	l := p.room.Likely
	p.do(0, Action{Do: "start", Text: "become a pirate", Seconds: 1})
	want(t, "the shortest limit", l.Seconds, 5)
	p.try(1, Action{Do: "vote", ID: p.id(2), Round: l.Round})
	p.try(2, Action{Do: "vote", ID: p.id(2), Round: l.Round, at: l.EndsAt + 1})
	want(t, "votes that are too late", len(l.Votes), 1)
	p.wakeAt(l.EndsAt + 100)
	want(t, "phase while votes are on their way", l.Phase, "open")
	p.wakeAt(l.EndsAt + votesLate)
	want(t, "phase after the time", l.Phase, "done")
	p.do(0, Action{Do: "new"})
	want(t, "limit that stays", p.view(0)["seconds"], any(5.0))

	p.do(0, Action{Do: "goto", Game: "sides"})
	s := p.room.Sides
	p.do(0, Action{Do: "start", Text: "Cats", Value: "Dogs", Seconds: 999})
	want(t, "the longest limit", s.EndsAt-s.OpenAt, int64(300_000))
	p.do(1, Action{Do: "pick", N: 1, Round: s.Round, at: s.EndsAt})
	p.do(2, Action{Do: "pick", N: 1, Round: s.Round, at: s.EndsAt + 1})
	want(t, "picks", len(s.Picks), 1)
	p.wakeAt(s.EndsAt + votesLate)
	want(t, "phase after the time", s.Phase, "done")
	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", Text: "Cats", Value: "Dogs", Round: s.Round})
	want(t, "time without a limit", s.next(), int64(0))

	p.do(0, Action{Do: "goto", Game: "odd"})
	o := p.room.Odd
	p.do(0, Action{Do: "start", Seconds: 20})
	first := o.Queue[0]
	p.do(p.index(first), Action{Do: "hint", Text: "late", Round: o.Round, at: o.EndsAt + 1})
	want(t, "hints that are too late", len(o.Said), 0)
	p.wakeAt(o.EndsAt + votesLate)
	want(t, "hint of whoever was too slow", fmt.Sprint(o.Said), fmt.Sprint([]Said{{first, ""}}))
	want(t, "time for the next one", o.EndsAt, p.at+20_000)
	p.at += 5000
	p.do(p.index(o.Queue[0]), Action{Do: "hint", Text: "quick", Round: o.Round})
	want(t, "time for the next one", o.EndsAt, p.at+20_000)
	p.wakeAt(o.EndsAt + votesLate)
	want(t, "phase after the last hint", o.Phase, "vote")
	want(t, "time for the vote", o.EndsAt, p.at+20_000)
	p.do(1, Action{Do: "vote", ID: p.id(2), Round: o.Round, at: o.EndsAt + 1})
	want(t, "votes that are too late", len(o.Votes), 0)
	p.wakeAt(o.EndsAt + votesLate)
	want(t, "phase after the time", o.Phase, "done")
	want(t, "caught without votes", o.caught(), false)

	p.room.join("Guest 4", "owl")
	p.room.conns[&conn{room: p.room, member: p.room.Members[4], dirty: make(chan struct{}, 1), quick: make(chan struct{}, 1), out: make(chan []byte, 32)}] = true
	p.do(0, Action{Do: "start", Seconds: 20, Round: o.Round})
	o.Odd = o.Queue[3]
	p.at += 5000
	ends := o.EndsAt
	p.do(0, Action{Do: "kick", ID: o.Queue[1]})
	want(t, "time after somebody else has left", o.EndsAt, ends)
	p.do(0, Action{Do: "kick", ID: o.Queue[0]})
	want(t, "time after whoever was next has left", o.EndsAt, p.at+20_000)
	p.do(0, Action{Do: "new"})
	want(t, "limit that stays", o.Seconds, 20)
}

func TestLies(t *testing.T) {
	p := newPlay(t, "lies", 3)
	g := p.room.Lies
	p.fails("nobody is ready", 0, Action{Do: "next"})
	write := func(who int) {
		p.do(who, Action{Do: "write", Choices: []string{fmt.Sprint("true one ", who), fmt.Sprint("true two ", who), fmt.Sprint("a lie ", who)}})
	}
	p.fails("only two", 1, Action{Do: "write", Choices: []string{"a", "b", ""}})
	p.fails("the same", 1, Action{Do: "write", Choices: []string{"a", "b", "A"}})
	p.do(0, Action{Do: "write", Choices: []string{"a", "b", "c"}})
	want(t, "sheets when the host isn't playing", len(g.Sheets), 0)
	write(1)
	write(2)
	if strings.Contains(p.sees(0), "a lie") || strings.Contains(p.sees(2), "a lie 1") {
		t.Error("others can read what somebody wrote")
	}
	p.do(0, Action{Do: "next", Seconds: 20})
	who := p.index(g.Who)
	other := 3 - who
	want(t, "the lie", g.Lines[g.Lie], fmt.Sprint("a lie ", who))
	for _, reader := range []int{0, other, 3} {
		if p.view(reader)["lie"] != nil || strings.Contains(p.sees(reader), `"sheet"`) && reader == 3 {
			t.Error("somebody can see the lie too early")
		}
	}
	p.do(who, Action{Do: "vote", N: g.Lie, Round: g.Round}) // Nobody votes for themselves.
	want(t, "votes", len(g.Votes), 0)
	p.do(other, Action{Do: "vote", N: g.Lie, Round: g.Round})
	p.do(3, Action{Do: "vote", N: (g.Lie + 1) % 3, Round: g.Round})
	want(t, "phase when all have voted", g.Phase, "show")
	want(t, "point for finding it", g.Scores[p.id(other)], 1)
	want(t, "point for fooling somebody", g.Scores[p.id(who)], 1)
	want(t, "no point", g.Scores[p.id(3)], 0)
	p.do(who, Action{Do: "write", Choices: []string{"x", "y", "z"}})
	want(t, "sheet after it was told", g.Sheets[p.id(who)].Lie, fmt.Sprint("a lie ", who))

	old := g.Round
	p.do(0, Action{Do: "next", Round: old})
	p.try(0, Action{Do: "next", Round: old}) // Two taps.
	want(t, "round", g.Round, old+1)
	want(t, "next person", p.index(g.Who), other)
	p.do(3, Action{Do: "vote", N: g.Lie, Round: g.Round, at: g.EndsAt + 1})
	want(t, "votes that are too late", len(g.Votes), 0)
	p.wakeAt(g.EndsAt + liesLate)
	want(t, "phase after the time", g.Phase, "show")
	p.do(0, Action{Do: "finish"})
	want(t, "phase", g.Phase, "over")
	p.do(0, Action{Do: "resume"})
	p.do(0, Action{Do: "kick", ID: g.Who})
	want(t, "phase after they have left", g.Phase, "write")
	p.do(0, Action{Do: "new"})
	want(t, "seconds that stay", g.Seconds, 20)
	want(t, "sheets", len(g.Sheets), 0)
}

func TestOdd(t *testing.T) {
	p := newPlay(t, "odd", 2)
	g := p.room.Odd
	p.fails("too few", 0, Action{Do: "start"})
	p.room.join("Guest 3", "owl")
	p.room.conns[&conn{room: p.room, member: p.room.Members[3], dirty: make(chan struct{}, 1), quick: make(chan struct{}, 1), out: make(chan []byte, 32)}] = true
	p.do(0, Action{Do: "start", N: 2})
	want(t, "hints to give", len(g.Queue), 6)
	odd := p.index(g.Odd)
	word := fmt.Sprintf("%q", g.Word)
	for who := range 4 {
		see := p.sees(who)
		if knows := strings.Contains(see, word); knows != (who != 0 && who != odd) {
			t.Errorf("person %d, who is odd: %v, knows the word: %v", who, who == odd, knows)
		}
		if strings.Contains(see, `"odd":true`) != (who == odd) || strings.Contains(see, `"who"`) {
			t.Error("the wrong person knows who is odd")
		}
	}
	for i := 0; g.Phase == "hints"; i++ {
		turn := p.index(g.Queue[0])
		p.do(turn%3+1, Action{Do: "hint", Text: "pushy", Round: g.Round}) // Not their turn.
		want(t, "hints", len(g.Said), i)
		p.fails("two words", turn, Action{Do: "hint", Text: "two words", Round: g.Round})
		if i > 0 {
			p.fails("the same hint", turn, Action{Do: "hint", Text: "HINT0", Round: g.Round})
		}
		if turn != odd && !strings.Contains(g.Word, " ") {
			p.fails("the word", turn, Action{Do: "hint", Text: strings.ToUpper(g.Word), Round: g.Round})
		}
		if i == 5 {
			p.do(0, Action{Do: "skip", ID: g.Queue[0], Round: g.Round})
		} else {
			p.do(turn, Action{Do: "hint", Text: fmt.Sprint("hint", i), Round: g.Round})
		}
	}
	want(t, "phase", g.Phase, "vote")
	p.do(odd, Action{Do: "vote", ID: p.id(odd), Round: g.Round})
	p.do(0, Action{Do: "vote", ID: p.id(odd), Round: g.Round})
	want(t, "votes for oneself or from who isn't playing", len(g.Votes), 0)
	for who := 1; who <= 3; who++ {
		whom := odd
		if who == odd {
			whom = who%3 + 1
		}
		p.do(who, Action{Do: "vote", ID: p.id(whom), Round: g.Round})
	}
	want(t, "phase when all have voted", g.Phase, "done")
	want(t, "caught", g.caught(), true)
	want(t, "the word in the end", p.view(odd)["word"], any(g.Word))
	g.Votes = map[string]string{p.id(1): p.id(2), p.id(2): p.id(1)}
	want(t, "caught without votes, or with as many as somebody else", g.caught(), false)

	p.do(0, Action{Do: "start", Round: g.Round})
	p.do(0, Action{Do: "kick", ID: g.Odd})
	want(t, "phase after the odd one has left", g.Phase, "done")
	want(t, "gone", g.Gone, true)
	seen := map[string]bool{}
	for _, words := range oddWords {
		for _, one := range words {
			if seen[one] {
				t.Errorf("%q is in two topics", one)
			}
			seen[one] = true
		}
	}
}

func TestBingo(t *testing.T) {
	p := newPlay(t, "bingo", 2)
	g := p.room.Bingo
	p.do(0, Action{Do: "start"})
	card := g.card(p.id(1))
	want(t, "the same card again", fmt.Sprint(g.card(p.id(1))), fmt.Sprint(card))
	if slices.Equal(card, g.card(p.id(2))) {
		t.Error("two people have the same card")
	}
	seen := map[int]bool{}
	for i, n := range card {
		if i != bingoFree && (n <= i%5*15 || n > i%5*15+15 || seen[n]) {
			t.Errorf("wrong number %d at %d", n, i)
		}
		seen[n] = true
	}
	if see := p.sees(1); strings.Contains(strings.ToLower(see), "seed") || strings.Contains(see, fmt.Sprint(g.Seed)) {
		t.Error("the page gets the seed of all cards")
	}
	want(t, "card of a host who isn't playing", p.view(0)["card"], nil)
	p.fails("bingo without any number", 1, Action{Do: "bingo", Round: g.Round})
	p.fails("a number that hasn't come", 1, Action{Do: "cross", N: card[0], Round: g.Round})
	p.do(0, Action{Do: "call", N: 0, Round: g.Round})
	p.do(0, Action{Do: "call", N: 0, Round: g.Round}) // Two taps.
	want(t, "numbers", len(g.Called), 1)
	g.Called = slices.Clone(card[:5])
	for i, n := range card[:5] {
		want(t, "missing", g.missing(g.Marks[p.id(1)]), []int{4, 3, 3, 2, 1}[i]) // A corner and the middle share a diagonal.
		p.do(1, Action{Do: "cross", N: n, Round: g.Round})
	}
	p.do(1, Action{Do: "bingo", Round: g.Round})
	p.do(1, Action{Do: "bingo", Round: g.Round})
	want(t, "winners", len(g.Winners), 1)
	want(t, "numbers it took", g.Winners[0].After, 5)
	for len(g.Called) < 75 {
		p.do(0, Action{Do: "call", N: len(g.Called), Round: g.Round})
	}
	p.do(0, Action{Do: "call", N: 75, Round: g.Round})
	slices.Sort(g.Called)
	want(t, "different numbers", len(slices.Compact(g.Called)), 75)
	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", On: true, Round: g.Round})
	want(t, "missing for a full card", g.missing(0), 24)
	want(t, "missing on a full card", g.missing(bingoAll), 0)
	want(t, "lines", len(bingoLines), 12)
}

func TestBingoAuto(t *testing.T) {
	p := newPlay(t, "bingo", 2)
	g := p.room.Bingo
	want(t, "seconds between two numbers", p.view(0)["seconds"], any(8.0))
	p.do(0, Action{Do: "start"})
	want(t, "time when the host draws", g.next(), int64(0))
	p.do(1, Action{Do: "auto", Seconds: 5, Round: g.Round})
	want(t, "auto after a guest wants it", g.Auto, false)
	p.do(0, Action{Do: "auto", Seconds: 5, Round: g.Round})
	want(t, "time for the first number", g.NextAt, p.at+5000)
	p.wakeAt(g.NextAt)
	p.wakeAt(g.NextAt)
	want(t, "numbers", len(g.Called), 2)
	p.at += 1000
	p.do(0, Action{Do: "call", N: 2, Round: g.Round})
	want(t, "time after the host has drawn one", g.NextAt, p.at+5000)
	p.do(0, Action{Do: "pause", On: true, Round: g.Round})
	want(t, "time while it's paused", g.next(), int64(0))
	p.do(0, Action{Do: "auto", Seconds: 99, Round: g.Round})
	want(t, "the longest time", g.Seconds, 30)
	want(t, "time after changing it while it's paused", g.next(), int64(0))
	p.do(0, Action{Do: "call", N: 3, Round: g.Round})
	want(t, "time after a number while it's paused", g.next(), int64(0))
	p.do(0, Action{Do: "pause", Round: g.Round})
	want(t, "time after the pause", g.NextAt, p.at+30_000)

	// A bingo pauses it.
	g.Called = slices.Clone(g.card(p.id(1))[:5])
	for _, n := range g.Called {
		p.do(1, Action{Do: "cross", N: n, Round: g.Round})
	}
	p.do(1, Action{Do: "bingo", Round: g.Round})
	want(t, "time after a bingo", g.next(), int64(0))
	want(t, "auto after a bingo", g.Auto, true)

	// Nobody sees a number while another booth is open.
	p.do(0, Action{Do: "pause", Round: g.Round})
	p.do(0, Action{Do: "goto", Game: "wheel"})
	p.wakeAt(g.NextAt)
	want(t, "numbers while another booth is open", len(g.Called), 5)
	want(t, "time while another booth is open", g.next(), int64(0))
	p.do(0, Action{Do: "goto", Game: "bingo"})
	p.do(0, Action{Do: "pause", Round: g.Round})
	for g.NextAt > 0 {
		p.wakeAt(g.NextAt)
	}
	want(t, "numbers in the end", len(g.Called), 75)
	p.do(0, Action{Do: "pause", Round: g.Round})
	p.do(0, Action{Do: "auto", Seconds: 3, Round: g.Round})
	want(t, "time after the last number", g.next(), int64(0))

	p.do(0, Action{Do: "new"})
	want(t, "auto that stays", p.view(0)["auto"], any(true))
	want(t, "seconds that stay", p.view(0)["seconds"], any(3.0))
	p.do(0, Action{Do: "start", Seconds: 1, Round: g.Round})
	want(t, "the shortest time", g.NextAt, p.at+2000)
	p.do(0, Action{Do: "auto", Round: g.Round})
	want(t, "time after switching it off", g.next(), int64(0))
	want(t, "seconds after switching it off", g.Seconds, 2)
}

func TestTug(t *testing.T) {
	p := newPlay(t, "tug", 3)
	g := p.room.Tug
	p.do(0, Action{Do: "mix"})
	want(t, "people", len(g.Teams[0])+len(g.Teams[1]), 3)
	p.room.join("Guest 4", "owl")
	want(t, "the smaller team gets the next one", len(g.teams(p.room)[0]), 2)
	want(t, "the smaller team gets the next one", len(g.teams(p.room)[1]), 2)
	p.do(0, Action{Do: "start", Seconds: 10, Round: g.Round})
	one := p.index(g.Teams[0][0])
	pull := func(who, n int) { p.try(who, Action{Do: "pull", N: n, Round: g.Round}) }
	pull(one, 5)
	want(t, "taps before it starts", g.Pulls[p.id(one)], 0)
	p.at = g.OpenAt + 1000
	pull(one, 1000)
	want(t, "taps of a program", g.Pulls[p.id(one)], tugFast+4)
	pull(one, 1000)
	want(t, "taps of a program", g.Pulls[p.id(one)], tugFast+4)
	pull(0, 5)
	want(t, "people who pull", len(g.Pulls), 1)
	want(t, "rope", g.rope(), -float64(tugFast+4)/2/tugLead)
	p.wakeAt(g.EndsAt + tugLate)
	want(t, "phase", g.Phase, "done")
	want(t, "winner", g.Winner, 0)
	want(t, "wins", g.Wins, [2]int{1, 0})
	p.do(0, Action{Do: "start", Round: g.Round})
	p.wakeAt(g.EndsAt + tugLate)
	want(t, "winner if nobody pulls", g.Winner, -1)
	p.do(0, Action{Do: "start", Round: g.Round})
	for g.Phase == "pull" && p.at < g.EndsAt {
		if p.at += 250; p.at > g.OpenAt {
			for _, id := range g.Teams[1] {
				pull(p.index(id), 50)
			}
		}
	}
	want(t, "phase when one team is far ahead", g.Phase, "done")
	want(t, "winner", g.Winner, 1)
	if p.at >= g.EndsAt {
		t.Error("it didn't end earlier")
	}
	p.do(0, Action{Do: "start", Round: g.Round})
	for range 3 {
		p.do(0, Action{Do: "kick", ID: p.id(1)})
		g.rope()
	}
}

func TestDoodle(t *testing.T) {
	p := newPlay(t, "doodle", 3)
	g := p.room.Doodle
	var page *conn
	for c := range p.room.conns {
		if c.member.Host {
			page = c
		}
	}
	// news is what a page gets of the drawing: where it starts, and how many pieces.
	news := func() string {
		p.room.mu.Lock()
		defer p.room.mu.Unlock()
		var message struct {
			What struct {
				From int
				Ink  []Ink
			}
		}
		data := p.news(page)
		if data == nil {
			return "nothing"
		}
		if err := json.Unmarshal(data, &message); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(message.What.From, "+", len(message.What.Ink))
	}
	p.do(0, Action{Do: "next", Seconds: 60})
	artist := p.index(g.Artist)
	a, b := artist%3+1, (artist+1)%3+1
	if words := fmt.Sprint(p.view(artist)["words"]); len(g.Words) != 3 || words != fmt.Sprint(g.Words) || p.view(0)["words"] != nil || p.view(a)["words"] != nil {
		t.Error("the wrong people can see the words")
	}
	p.do(a, Action{Do: "choose", N: 0, Round: g.Round})
	want(t, "phase after the wrong one chooses", g.Phase, "choose")
	g.Words[1] = "hot dog"
	p.do(artist, Action{Do: "choose", N: 1, Round: g.Round})
	want(t, "word for the artist", p.view(artist)["word"], any("hot dog"))
	for _, who := range []int{0, a, b} {
		if strings.Contains(p.sees(who), "hot dog") || fmt.Sprint(p.view(who)["letters"]) != "[3 3]" {
			t.Error("somebody can see the word")
		}
	}

	ink := func(who int, first bool, at ...int) {
		p.try(who, Action{Do: "ink", Round: g.Round, Ink: &Ink{First: first, Color: 99, At: at}})
	}
	want(t, "an empty paper", news(), "0+0")
	ink(artist, true, 1, 2, 5000, -5)
	want(t, "ink stays on the paper", fmt.Sprint(g.Ink[0].At, g.Ink[0].Color), "[1 2 1000 0] 8")
	ink(artist, false, 5, 6)
	ink(artist, true, 7, 8)
	ink(artist, true, 7)
	ink(a, true, 7, 8)
	want(t, "the first pieces", news(), "0+3")
	want(t, "nothing new", news(), "nothing")
	ink(artist, false, 9, 9)
	want(t, "one more", news(), "3+1")
	p.do(artist, Action{Do: "undo", Round: g.Round})
	want(t, "after taking a line back", news(), "0+2")
	p.do(a, Action{Do: "wipe", Round: g.Round})
	p.do(artist, Action{Do: "undo", Round: g.Round})
	p.do(artist, Action{Do: "undo", Round: g.Round})
	want(t, "after taking all lines back", news(), "0+0")

	p.do(artist, Action{Do: "guess", Text: "hot dog", Round: g.Round})
	p.do(a, Action{Do: "guess", Text: "banana", Round: g.Round})
	p.fails("close", a, Action{Do: "guess", Text: "hot dig", Round: g.Round})
	p.fails("close", a, Action{Do: "guess", Text: "a hot dog with mustard", Round: g.Round})
	want(t, "wrong guesses", len(g.Tries), 1)
	p.at = g.OpenAt + 30_000
	p.do(a, Action{Do: "guess", Text: " Hot-Dogs! ", Round: g.Round})
	want(t, "points", g.Found[p.id(a)], 750)
	if strings.Contains(p.sees(b), "hot dog") || strings.Contains(strings.ToLower(p.sees(b)), "hot-dog") {
		t.Error("the right guess can be seen")
	}
	p.do(b, Action{Do: "guess", Text: "hotdog", Round: g.Round})
	want(t, "phase when all have found it", g.Phase, "show")
	want(t, "points", g.Scores[p.id(a)], 750)
	want(t, "points of the artist", g.Scores[p.id(artist)], 1000)
	want(t, "the word in the end", p.view(0)["word"], any("hot dog"))

	// Everybody draws once before somebody draws again.
	drew := map[string]bool{g.Artist: true}
	for range 2 {
		p.do(0, Action{Do: "next", Round: g.Round})
		drew[g.Artist] = true
		p.do(p.index(g.Artist), Action{Do: "choose", N: 0, Round: g.Round})
		p.wakeAt(g.EndsAt + doodleLate)
		want(t, "phase after the time", g.Phase, "show")
	}
	want(t, "artists", len(drew), 3)
	last := g.Artist
	p.do(0, Action{Do: "next", Round: g.Round})
	if g.Artist == last {
		t.Error("somebody draws twice in a row")
	}
	p.do(0, Action{Do: "kick", ID: g.Artist})
	want(t, "phase after the artist has left", g.Phase, "setup")
	p.do(0, Action{Do: "next", Round: g.Round})
	p.do(p.index(g.Artist), Action{Do: "choose", N: 0, Round: g.Round})
	p.do(0, Action{Do: "kick", ID: g.Artist})
	want(t, "phase after the artist has left", g.Phase, "show")
	p.do(0, Action{Do: "finish"})
	want(t, "phase", g.Phase, "over")
}

func TestNear(t *testing.T) {
	for pair, wanted := range map[string]bool{"house mouse": true, "house houses": true, "giraffe girafe": true, "cat car": false, "house horses": false, "tent tents": true, "lemon melon": false, "tiger iger": true} {
		one, two, _ := strings.Cut(pair, " ")
		want(t, pair, near(one, two), wanted)
		want(t, pair, near(two, one), wanted)
	}
	for guess, wanted := range map[string]bool{"Atlantis": false, "elephant": false, "an ant": true, "Ant-hill": true, "ants": false, "my ANT!": true} {
		want(t, guess, within(guess, "ant"), wanted)
	}
	used := []string{}
	seen := map[string]bool{}
	for range 4 {
		for _, word := range unused([]string{"a", "b", "c", "d"}, &used, 1) {
			seen[word] = true
		}
	}
	want(t, "words before one comes again", len(seen), 4)
	for _, word := range doodleWords {
		if word != strings.TrimSpace(word) || plain(word) == "" {
			t.Errorf("a strange word: %q", word)
		}
	}
}

func TestHints(t *testing.T) {
	p := newPlay(t, "hints", 4)
	g := p.room.Hints
	p.do(0, Action{Do: "out", ID: p.id(3), On: true})
	p.do(0, Action{Do: "out", ID: p.id(4), On: true})
	p.fails("too few", 0, Action{Do: "next"})
	p.do(0, Action{Do: "out", ID: p.id(3), On: false})
	p.do(0, Action{Do: "out", ID: p.id(4), On: false})
	p.do(1, Action{Do: "next"})
	want(t, "phase after a guest wants to start", g.Phase, "setup")
	p.do(0, Action{Do: "next"})
	want(t, "writers", len(g.Writers), 3)
	want(t, "time without a limit", g.next(), int64(0))
	g.Word = "hot dog"
	guesser, w := p.index(g.Guesser), []int{}
	for _, id := range g.Writers {
		w = append(w, p.index(id))
	}
	secret := func(when string, hints ...string) {
		t.Helper()
		for who := range 5 {
			see, writes := p.sees(who), slices.Contains(w, who)
			if strings.Contains(see, `"hot dog"`) != writes {
				t.Errorf("%s: person %d, who writes: %v, sees the word: %v", when, who, writes, !writes)
			}
			for _, hint := range hints {
				if !writes && strings.Contains(see, hint) {
					t.Errorf("%s: person %d sees %q", when, who, hint)
				}
			}
		}
	}
	hint := func(who int, text string) error {
		return p.try(who, Action{Do: "hint", Text: text, Round: g.Round})
	}
	for _, text := range []string{"two words", "dog", "HOT", "Hotdogs", "hot-dog"} {
		p.fails(text, w[0], Action{Do: "hint", Text: text, Round: g.Round})
	}
	hint(guesser, "me")
	hint(0, "host")
	p.do(w[0], Action{Do: "hint", Text: "late", Round: g.Round - 1})
	want(t, "hints from who may not write, or for another word", len(g.Hints), 0)
	hint(w[0], "Bun")
	hint(w[0], "Mustard") // Changes their mind.
	hint(w[1], "mustards")
	secret("while they write", "Mustard", "mustards")
	if strings.Contains(p.sees(w[2]), "ustard") {
		t.Error("a hint can be seen before all are there")
	}
	want(t, "phase while one is missing", g.Phase, "write")
	hint(w[2], "Sausage")
	want(t, "phase when all have written", g.Phase, "guess")
	secret("while they guess", "Mustard", "mustards")
	if !strings.Contains(p.sees(guesser), "Sausage") || !strings.Contains(p.sees(w[2]), "Mustard") {
		t.Error("a hint is missing")
	}
	want(t, "hints that are gone", len(g.gone()), 2)
	p.do(w[0], Action{Do: "guess", Text: "hot dog", Round: g.Round})
	p.do(0, Action{Do: "skip", Value: "write", Round: g.Round}) // A second tap, when it has gone on already.
	want(t, "phase after somebody else guesses", g.Phase, "guess")
	p.do(guesser, Action{Do: "guess", Text: "Hot Dogs!", Round: g.Round})
	want(t, "right", g.Right, true)
	want(t, "points", g.Points, 1)
	want(t, "the word in the end", p.view(guesser)["word"], any("hot dog"))

	// The host can say that a guess counts, or doesn't.
	mark := func(on bool) { p.do(0, Action{Do: "mark", On: on, Round: g.Round}) }
	mark(true)
	want(t, "points when it's right already", g.Points, 1)
	mark(false)
	mark(false)
	want(t, "points after taking it back", fmt.Sprint(g.Points, g.Words, g.Past), "0 1 [{hot dog false}]")
	mark(true)

	// Everybody has a turn before somebody has a second one.
	had := map[string]bool{g.Guesser: true}
	for range 3 {
		p.do(0, Action{Do: "next", Round: g.Round})
		had[g.Guesser] = true
		for _, id := range g.Writers {
			hint(p.index(id), "same")
		}
		want(t, "hints that are gone when all are the same", len(g.gone()), 3)
		p.do(p.index(g.Guesser), Action{Do: "pass", Round: g.Round})
		mark(true)
		want(t, "right after passing", g.Right, false)
	}
	want(t, "people who have guessed", len(had), 4)
	last := g.Guesser
	p.do(0, Action{Do: "next", Round: g.Round})
	if g.Guesser == last {
		t.Error("somebody guesses twice in a row")
	}
	words := g.Words
	p.do(0, Action{Do: "kick", ID: g.Guesser})
	want(t, "phase after the one who guesses has left", g.Phase, "setup")
	want(t, "words after that", g.Words, words)
	p.do(0, Action{Do: "finish"})
	want(t, "phase in the end", g.Phase, "over")
	want(t, "words on the list", len(p.view(1)["past"].([]any)), 4)
	p.do(0, Action{Do: "resume"})
	want(t, "phase after going on", g.Phase, "setup")

	p.do(0, Action{Do: "next", Round: g.Round, Seconds: 20})
	p.wakeAt(g.EndsAt + votesLate)
	want(t, "phase after the time for hints", g.Phase, "guess")
	p.do(p.index(g.Guesser), Action{Do: "guess", Text: g.Word, Round: g.Round, at: g.EndsAt + 1})
	want(t, "phase after a guess that is too late", g.Phase, "guess")
	p.wakeAt(g.EndsAt + votesLate)
	want(t, "phase after the time for the guess", g.Phase, "show")
	p.do(0, Action{Do: "new"})
	want(t, "what stays", fmt.Sprint(g.Words, g.Points, g.Seconds), "0 0 20")
}

func TestTells(t *testing.T) {
	for _, one := range []struct {
		hint, word string
		tells      bool
	}{
		{"pineapples", "pineapple", true}, {"Pizzaparty", "pizza", true}, {"bulb", "light bulb", true}, {"star", "stars", true},
		{"giant", "ant", false}, {"fruit", "pineapple", false}, {"🍕", "pizza", false}, {"snow", "snowman", false},
	} {
		want(t, one.hint+" for "+one.word, tells(one.hint, one.word), one.tells)
	}
}

func TestCoin(t *testing.T) {
	p := newPlay(t, "coin", 5)
	g := p.room.Coin
	p.do(1, Action{Do: "start"})
	want(t, "phase after a guest wants to start", g.Phase, "setup")
	p.do(0, Action{Do: "start", Seconds: 1})
	want(t, "the shortest time", g.EndsAt-g.OpenAt, int64(5000))
	want(t, "standing", len(g.In), 5) // Not the host.
	pick := func(who, side int) { p.do(who, Action{Do: "pick", N: side, Round: g.Round}) }
	pick(0, 1)
	pick(1, 2)
	p.do(1, Action{Do: "pick", N: 1, Round: g.Round - 1})
	p.do(1, Action{Do: "pick", N: 1, Round: g.Round, at: g.EndsAt + 1})
	want(t, "picks that don't count", len(g.Picks), 0)
	pick(1, 0)
	pick(1, 1)
	if see := p.sees(2); strings.Contains(see, "picks") || strings.Contains(see, `"side"`) {
		t.Error("somebody sees what others have picked")
	}
	want(t, "my own pick", p.view(1)["mine"], any(1.0))
	pick(2, 1)
	pick(3, 0)
	p.wakeAt(g.EndsAt + votesLate) // The last two are asleep.
	right := []string{p.id(3)}
	if g.Side == 1 {
		right = []string{p.id(1), p.id(2)}
	}
	want(t, "who is right", fmt.Sprint(g.In), fmt.Sprint(right))
	want(t, "phase", g.Phase == "done", len(right) == 1)

	// The coin can't be told how to land, so these go on until each case has come up.
	p.do(0, Action{Do: "new"})
	sides, wrong, won := map[int]bool{}, false, false
	for range 200 {
		if g.Phase != "show" {
			p.do(0, Action{Do: "start", Round: g.Round})
		} else {
			p.do(0, Action{Do: "next", Round: g.Round})
		}
		before := slices.Clone(g.In)
		for i, id := range before {
			pick(p.index(id), i%2*(len(before)%2)) // All the same when they are even, or both sides.
		}
		sides[g.Side] = true
		if len(before)%2 == 0 {
			wrong = wrong || g.Side == 1
			want(t, "standing when all have the same", len(g.In), len(before))
			p.do(0, Action{Do: "new"})
			p.do(0, Action{Do: "start", Round: g.Round})
			for i, id := range slices.Clone(g.In) {
				pick(p.index(id), min(i, 1))
			}
			won = won || g.Phase == "done"
		}
	}
	want(t, "sides that came up, all wrong, and a winner", fmt.Sprint(len(sides), wrong, won), "2 true true")

	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", Round: g.Round})
	p.wakeAt(g.EndsAt + votesLate)
	want(t, "standing when all are asleep", len(g.In), 5)
	p.do(0, Action{Do: "next", Round: g.Round})
	for range 4 {
		want(t, "phase while there are others", g.Phase, "pick")
		p.do(0, Action{Do: "kick", ID: g.In[0]})
	}
	want(t, "phase when only one is left", g.Phase, "done")
	p.do(0, Action{Do: "kick", ID: g.In[0]})
	want(t, "phase after the winner has left", g.Phase, "setup")
	p.fails("nobody is here", 0, Action{Do: "start", Round: g.Round})
}

// points are those of a team of the room.
func (p *play) points(name string) int {
	p.t.Helper()
	team := p.room.team(name)
	if team == nil {
		p.t.Fatalf("no team %q", name)
	}
	return team.Points
}

func TestTeams(t *testing.T) {
	p := newPlay(t, "groups", 6)
	p.do(0, Action{Do: "shuffle", N: 2})
	names := []string{}
	for _, team := range p.room.teams() {
		names = append(names, team.Name)
	}
	want(t, "teams", len(names), 3)
	p.do(0, Action{Do: "points", Value: names[2], N: 50})
	p.do(0, Action{Do: "points", Value: names[2], N: 1})
	p.do(0, Action{Do: "points", Value: names[0], N: -1})
	want(t, "points from the host", p.points(names[2]), 2)
	want(t, "no points", p.points(names[0]), 0)
	p.do(0, Action{Do: "points", Value: "Nobody", N: 1})
	if !strings.Contains(p.sees(3), `"points":2`) {
		t.Error("the points don't reach the guests")
	}

	// Tug of War takes the teams of the room.
	p.do(0, Action{Do: "goto", Game: "tug"})
	g := p.room.Tug
	want(t, "who pulls", g.names(p.room), [2]string{names[0], names[1]})
	p.do(0, Action{Do: "mix"})
	want(t, "mixing teams of the room", len(g.Teams[0]), 0)
	p.do(0, Action{Do: "team", Value: names[2]})
	p.do(0, Action{Do: "team", Value: names[2]}) // Two taps.
	p.do(0, Action{Do: "team", Value: "Nobody"})
	want(t, "who pulls", g.names(p.room), [2]string{names[1], names[2]})
	pull := func(side int) {
		p.t.Helper()
		p.do(0, Action{Do: "start", Round: g.Round})
		p.at = g.OpenAt + 1000
		p.do(p.index(g.Teams[side][0]), Action{Do: "pull", N: 5, Round: g.Round})
		p.wakeAt(g.EndsAt + tugLate)
		want(t, "winner", g.Winner, side)
	}
	p.do(0, Action{Do: "out", ID: p.room.team(names[1]).IDs[0], On: true})
	p.room.join("Late", "owl") // Names[1] has one who plays, so it's the smallest.
	pull(1)
	want(t, "points for a win", p.points(names[2]), 2+tugWorth)
	want(t, "wins of its own teams", g.Wins, [2]int{})
	want(t, "the late one has a team", slices.Contains(p.room.team(names[1]).IDs, p.id(7)), true)
	want(t, "the late one pulls", slices.Contains(g.Teams[0], p.id(7)), true)
	want(t, "who sits out pulls", len(g.Teams[0]), 2)
	p.do(0, Action{Do: "new"})
	want(t, "points after starting over", p.points(names[2]), 2+tugWorth)
	want(t, "the same two", g.names(p.room), [2]string{names[1], names[2]})
	p.do(0, Action{Do: "own", On: true})
	p.do(0, Action{Do: "mix"})
	want(t, "everybody pulls", len(g.Teams[0])+len(g.Teams[1]), 6)
	pull(0)
	want(t, "wins of its own teams", g.Wins, [2]int{1, 0})
	want(t, "points of the room", p.points(names[0])+p.points(names[1])+p.points(names[2]), 2+tugWorth)
	p.do(0, Action{Do: "own"})

	// Mixing again in the middle of it is the end of all points.
	p.do(0, Action{Do: "start", Round: g.Round})
	p.do(0, Action{Do: "goto", Game: "groups"})
	p.do(0, Action{Do: "shuffle", N: 3, Round: p.room.Groups.Round})
	want(t, "phase", g.Phase, "setup")
	want(t, "teams", len(p.room.teams()), 2)
	for _, team := range p.room.teams() {
		want(t, "points", team.Points, 0)
	}
	p.do(0, Action{Do: "clear"})
	p.do(0, Action{Do: "goto", Game: "tug"})
	want(t, "no teams of the room", g.names(p.room), [2]string{})
	if teams := g.teams(p.room); len(teams[0])+len(teams[1]) != 6 {
		t.Error("it doesn't draw its own")
	}
}

func TestThree(t *testing.T) {
	p := newPlay(t, "three", 5)
	g := p.room.Three
	write := func(who int, words ...string) { p.do(who, Action{Do: "write", Choices: words}) }
	p.fails("no words", 1, Action{Do: "write", Choices: []string{" "}})
	write(0, "secret of a host who doesn't play")
	want(t, "words of the host", len(g.Sheets), 0)
	p.do(0, Action{Do: "each", N: 9})
	want(t, "words each", g.Each, threeMost)
	write(1, "Pizza", "", " Bear  trap ", "a", "b", "c", "d")
	want(t, "words of one", len(g.Sheets[p.id(1)]), threeMost)
	write(1, "Pizza", "Bear trap")
	write(2, "pizzas", "Moon")
	write(3, "Zebra")
	if s := p.sees(0) + p.sees(2); strings.Contains(s, "Bear") || strings.Contains(s, "Zebra") {
		t.Error("the words of others can be seen")
	}
	p.fails("no teams", 0, Action{Do: "start"})
	p.do(0, Action{Do: "goto", Game: "groups"})
	p.do(0, Action{Do: "shuffle", N: 2})
	p.do(0, Action{Do: "goto", Game: "three"})
	p.fails("a team of one", 0, Action{Do: "start"})
	p.do(0, Action{Do: "goto", Game: "groups"})
	p.do(0, Action{Do: "shuffle", N: 2, On: true, Round: 1})
	p.do(0, Action{Do: "goto", Game: "three"})
	want(t, "the words are still there", len(g.Sheets), 3)
	p.do(1, Action{Do: "start"})
	want(t, "phase after a guest wants to start", g.Phase, "write")
	p.do(0, Action{Do: "start", Seconds: 30, Round: g.Round})
	want(t, "words without the same ones", len(g.Words), 4)
	want(t, "phase", g.Phase, "ready")

	one := g.Team
	speaker := func() int { return p.index(g.Speaker) }
	want(t, "the speaker is in the team", slices.Contains(p.room.team(one).IDs, g.Speaker), true)
	first := g.Speaker
	p.do(0, Action{Do: "other", Round: g.Round})
	if g.Speaker == first || g.Team != one {
		t.Error("nobody else explains")
	}
	want(t, "who was skipped has a turn later", slices.Contains(g.Had, first), false)
	for who := range p.room.Members {
		if who != speaker() {
			p.do(who, Action{Do: "go", Round: g.Round})
		}
	}
	want(t, "phase after others are ready", g.Phase, "ready")
	p.do(speaker(), Action{Do: "go", Round: g.Round})
	want(t, "phase", g.Phase, "play")
	word := g.Pile[0]
	for who := range p.room.Members {
		want(t, fmt.Sprint("who sees the word: ", who), strings.Contains(p.sees(who), fmt.Sprintf("%q", word)), who == speaker())
	}
	p.do(speaker(), Action{Do: "pass", Round: g.Round, N: g.Card})
	want(t, "the word after passing", g.Pile[len(g.Pile)-1], word)
	card := g.Card
	p.do(speaker(), Action{Do: "got", Round: g.Round, N: card})
	p.do(speaker(), Action{Do: "got", Round: g.Round, N: card}) // Two taps.
	p.do(0, Action{Do: "got", Round: g.Round, N: g.Card})
	want(t, "points", g.Scores[one], 1)
	p.at = g.EndsAt + 1
	p.do(speaker(), Action{Do: "got", Round: g.Round, N: g.Card})
	want(t, "points after the time", g.Scores[one], 1)
	p.wakeAt(g.EndsAt + votesLate)
	want(t, "phase", g.Phase, "show")
	p.do(0, Action{Do: "mark", Round: g.Round})
	p.do(0, Action{Do: "mark", Round: g.Round})
	want(t, "points after it doesn't count", g.Scores[one], 0)
	want(t, "words that are left", len(g.Pile), 4)
	p.do(0, Action{Do: "mark", Round: g.Round, On: true})
	want(t, "points", g.Scores[one], 1)
	want(t, "words that are left", len(g.Pile), 3)

	p.do(0, Action{Do: "next", Round: g.Round})
	two := g.Team
	want(t, "the other team", two != one, true)
	all := func() {
		t.Helper()
		p.do(speaker(), Action{Do: "go", Round: g.Round})
		for g.Phase == "play" {
			if len(g.Pile) == 1 {
				p.fails("passing the last word", speaker(), Action{Do: "pass", Round: g.Round, N: g.Card})
			}
			p.do(speaker(), Action{Do: "got", Round: g.Round, N: g.Card})
		}
	}
	all()
	want(t, "stage until the host goes on", g.Stage, 1)
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "stage", g.Stage, 2)
	want(t, "all words again", len(g.Pile), 4)
	want(t, "the turns go on", g.Team, one)

	// Too soon, and back again. The points of the room come and go with it.
	p.do(speaker(), Action{Do: "go", Round: g.Round})
	p.do(0, Action{Do: "stop", Round: g.Round})
	p.do(0, Action{Do: "finish"})
	p.do(0, Action{Do: "finish"})
	want(t, "points of the room", p.points(two), teamsGame)
	p.do(0, Action{Do: "resume"})
	want(t, "points of the room", p.points(two), 0)
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "team", g.Team, two)

	// Who explains leaves the room.
	gone := speaker()
	p.do(speaker(), Action{Do: "go", Round: g.Round})
	p.do(0, Action{Do: "kick", ID: p.id(gone)})
	want(t, "phase without the speaker", g.Phase, "show")
	p.sees(0)
	p.do(0, Action{Do: "next", Round: g.Round})
	all()
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "stage", g.Stage, 3)
	all()
	won := g.Team
	g.Scores = map[string]int{one: 5, two: 5}
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "phase", g.Phase, "over")
	want(t, "both have won", p.points(one)+p.points(two), 2*teamsGame)
	p.do(0, Action{Do: "resume"})
	want(t, "phase after the real end", g.Phase, "over")
	_ = won
	p.do(0, Action{Do: "new"})
	want(t, "words", len(g.Sheets)+len(g.Words), 0)
	want(t, "points of the room stay", p.points(one), teamsGame)
}

func TestThreeTurns(t *testing.T) {
	p := newPlay(t, "groups", 7)
	p.do(0, Action{Do: "shuffle", N: 3, On: true})
	p.do(0, Action{Do: "goto", Game: "three"})
	g := p.room.Three
	p.do(1, Action{Do: "write", Choices: []string{"one", "two", "three", "four"}})
	p.do(0, Action{Do: "start"})
	team, explained := "", map[string]int{}
	for range 24 {
		want(t, "the teams take turns", g.Team != team, true)
		team = g.Team
		explained[g.Speaker]++
		p.do(p.index(g.Speaker), Action{Do: "go", Round: g.Round})
		p.wakeAt(g.EndsAt + votesLate)
		p.do(0, Action{Do: "next", Round: g.Round})
	}
	for id, n := range explained {
		if size := len(p.room.team(func() string {
			for _, team := range p.room.teams() {
				if slices.Contains(team.IDs, id) {
					return team.Name
				}
			}
			return ""
		}()).IDs); n != 12/size {
			t.Errorf("somebody in a team of %d explained %d times of 12", size, n)
		}
	}
	// A team without two people who are here waits, and without any team, nothing changes.
	away := p.room.team(team).IDs
	for c := range p.room.conns {
		if slices.Contains(away, c.member.ID) {
			delete(p.room.conns, c)
		}
	}
	p.do(0, Action{Do: "other", Round: g.Round})
	p.do(p.index(g.Speaker), Action{Do: "go", Round: g.Round})
	p.do(0, Action{Do: "stop", Round: g.Round})
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "team", g.Team != team, true)
	p.do(p.index(g.Speaker), Action{Do: "go", Round: g.Round})
	p.do(0, Action{Do: "stop", Round: g.Round})
	clear(p.room.conns)
	round := g.Round
	p.fails("nobody is here", 0, Action{Do: "next", Round: round})
	want(t, "phase", g.Phase, "show")
	want(t, "round", g.Round, round)
}

// The quick way to find the same hints has to find what alike finds.
func TestHintsGone(t *testing.T) {
	for range 300 {
		g := &Hints{Hints: map[string]string{}}
		for i := range 6 {
			id := fmt.Sprint(i)
			g.Writers = append(g.Writers, id)
			g.Hints[id] = []string{"", "a", "as", "ass", "A", "b", "bs", "s", "🎉", "🎉🎉", "🎉s", "c"}[dice.IntN(12)]
		}
		gone := []string{}
		for _, id := range g.Writers {
			if g.Hints[id] != "" && slices.ContainsFunc(g.Writers, func(other string) bool {
				return other != id && g.Hints[other] != "" && alike(hintKey(g.Hints[id]), hintKey(g.Hints[other]))
			}) {
				gone = append(gone, id)
			}
		}
		want(t, fmt.Sprint(g.Hints), fmt.Sprint(g.gone()), fmt.Sprint(gone))
	}
}

// When everybody has guessed once, it starts again from the first one, and still everybody else may write.
func TestHintsAllAgain(t *testing.T) {
	p := newPlay(t, "hints", 4)
	g := p.room.Hints
	for range 12 {
		p.do(0, Action{Do: "next", Round: g.Round})
		want(t, "who writes", len(g.Writers), 3)
		for who := 1; who <= 4; who++ {
			if p.id(who) != g.Guesser {
				want(t, "may write", slices.Contains(g.Writers, p.id(who)), true)
				p.do(who, Action{Do: "hint", Text: fmt.Sprint("Xylophonist", who), Round: g.Round})
			}
		}
		want(t, "phase", g.Phase, "guess")
		p.do(p.index(g.Guesser), Action{Do: "pass", Round: g.Round})
	}
}

// Without a time limit, and when nobody has an idea, the host can take another word. The points stay.
func TestHintsNobodyWrites(t *testing.T) {
	p := newPlay(t, "hints", 3)
	g := p.room.Hints
	g.Words, g.Points = 3, 2
	p.do(0, Action{Do: "next", Round: g.Round})
	round := g.Round
	p.do(0, Action{Do: "skip", Value: "write", Round: round})
	want(t, "phase", g.Phase, "setup")
	want(t, "words and points", fmt.Sprint(g.Words, g.Points), "3 2")
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "phase", g.Phase, "write")
}
