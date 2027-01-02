package fair

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// mixed is a room with teams of a size, in which a game is open.
func mixed(t *testing.T, game string, guests, size int) *play {
	t.Helper()
	p := newPlay(t, "groups", guests)
	p.do(0, Action{Do: "shuffle", N: size, On: true})
	p.do(0, Action{Do: "goto", Game: game})
	return p
}

// of is somebody from a team, but not this one.
func (p *play) of(team, not string) int {
	p.t.Helper()
	for _, id := range p.room.team(team).IDs {
		if id != not {
			return p.index(id)
		}
	}
	p.t.Fatalf("nobody else in %q", team)
	return -1
}

func TestTopQuestions(t *testing.T) {
	seen := map[string]bool{}
	for _, q := range topQuestions {
		if seen[q.Text] || !strings.HasSuffix(q.Text, "?") {
			t.Errorf("question %q", q.Text)
		}
		seen[q.Text] = true
		want(t, q.Text, len(q.Answers), 6)
		for i, ways := range q.Answers {
			for _, way := range ways {
				want(t, q.Text+" "+way, topFind(q, way), i)
				if len([]rune(way)) > 40 || tidy(way, 40) != way {
					t.Errorf("%q can't be typed", way)
				}
			}
		}
		want(t, q.Text+" nonsense", topFind(q, "xylophonist"), -1)
	}
	q := topQuestions[0]
	want(t, "a sentence", topFind(q, "a big towel"), 0)
	want(t, "a typo", topFind(q, "suncreen"), 1)
}

func TestTalkCards(t *testing.T) {
	seen := map[string]bool{}
	for _, card := range talkCards {
		if key := plain(card.Word); seen[key] || key == "" {
			t.Errorf("card %q is there twice", card.Word)
		} else {
			seen[key] = true
		}
		want(t, card.Word, len(card.Not), 5)
		for i, not := range card.Not {
			if not == "" || tidy(not, 20) != not || alike(plain(not), plain(card.Word)) || slices.Contains(card.Not[:i], not) {
				t.Errorf("%q has %q", card.Word, not)
			}
		}
	}
	if len(spyWords) < 5*spyAll {
		t.Errorf("only %d words for Word Spies", len(spyWords))
	}
}

func TestQuizTeams(t *testing.T) {
	p := mixed(t, "quiz", 5, 2) // 3 + 2
	g := p.room.Quiz
	big, small := p.room.teams()[0], p.room.teams()[1]
	p.do(1, Action{Do: "teams", On: true})
	want(t, "a guest switches the teams on", g.Teams, false)
	p.do(0, Action{Do: "teams", On: true})
	questions := []Question{{Text: "One?", Choices: []string{"a", "b"}, Seconds: 10}, {Text: "Two?", Choices: []string{"a", "b"}, Seconds: 10}}
	p.do(0, Action{Do: "start", Questions: questions})
	answer := func(id string, n int) { p.do(p.index(id), Action{Do: "answer", N: n, Round: g.Round}) }
	p.at = g.OpenAt
	answer(big.IDs[0], 0)
	answer(big.IDs[1], 1)
	answer(big.IDs[2], 0)
	answer(small.IDs[0], 0)
	if strings.Contains(p.sees(1), `"plus":{`) {
		t.Error("the teams have points before the end of the question")
	}
	p.do(0, Action{Do: "skip", Round: g.Round})
	want(t, "the average of three", g.Points[big.Name], 667)
	want(t, "the average of two", g.Points[small.Name], 500)
	want(t, "points of one", g.Scores[big.IDs[0]], 1000)
	p.do(0, Action{Do: "next", Round: g.Round})
	p.at = g.OpenAt
	// Who has lost the connection doesn't cost the others anything.
	for c := range p.room.conns {
		if c.member.ID == small.IDs[1] {
			delete(p.room.conns, c)
		}
	}
	answer(small.IDs[0], 0)
	p.do(0, Action{Do: "skip", Round: g.Round})
	want(t, "the average without who isn't here", g.Points[small.Name], 1500)
	p.do(0, Action{Do: "next", Round: g.Round})
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "points of the room", p.points(small.Name), teamsGame)
	want(t, "points of the room", p.points(big.Name), 0)
	p.do(0, Action{Do: "stop"})
	want(t, "it stays a quiz for teams", g.Teams, true)

	// Mixing again in the middle of it: everybody plays on alone.
	p.do(0, Action{Do: "start", Questions: questions})
	p.do(0, Action{Do: "goto", Game: "groups"})
	p.do(0, Action{Do: "shuffle", N: 2, Round: p.room.Groups.Round})
	p.do(0, Action{Do: "goto", Game: "quiz"})
	p.at = g.OpenAt
	answer(big.IDs[0], 0)
	p.do(0, Action{Do: "skip", Round: g.Round})
	want(t, "teams", g.Teams, false)
	want(t, "points of one", g.Scores[big.IDs[0]], 1000)
}

func TestTop(t *testing.T) {
	p := newPlay(t, "top", 4)
	g := p.room.Top
	p.fails("no teams", 0, Action{Do: "next"})
	p = mixed(t, "top", 4, 2)
	g = p.room.Top
	p.do(0, Action{Do: "next", Seconds: 20})
	one := g.Team
	say := func(text string) { p.do(p.of(g.Team, ""), Action{Do: "answer", Text: text, Round: g.Round}) }
	for who := range p.room.Members {
		if s := p.sees(who); strings.Contains(s, fmt.Sprintf(`"text":%q`, g.Question.Answers[3][0])) {
			t.Error("somebody can see an answer that nobody has found")
		}
	}
	other := g.Teams[0]
	if other == one {
		other = g.Teams[1]
	}
	p.do(p.of(other, ""), Action{Do: "answer", Text: g.Question.Answers[0][0], Round: g.Round})
	want(t, "answer of the other team", g.Found[0], "")
	round := g.Round
	say(g.Question.Answers[0][0])
	want(t, "points for the best answer", g.Scores[one], 6)
	want(t, "the other team is next", g.Team, other)
	p.do(p.of(one, ""), Action{Do: "answer", Text: g.Question.Answers[1][0], Round: round}) // Somebody from the same team was as fast.
	want(t, "a second answer", g.Scores[one], 6)
	p.fails("found already", p.of(other, ""), Action{Do: "answer", Text: g.Question.Answers[0][0], Round: g.Round})
	say("xylophonist")
	p.fails("wrong already", p.of(one, ""), Action{Do: "answer", Text: "Xylophonists", Round: g.Round})
	want(t, "misses for that", g.Misses[one], 0)
	p.wakeAt(g.EndsAt + votesLate)
	want(t, "misses after the time", g.Misses[one], 1)
	p.do(0, Action{Do: "skip", Round: g.Round})
	want(t, "misses of the other team", g.Misses[other], topMisses)
	for i := 1; i < 6; i++ { // Only one team is left.
		want(t, "team", g.Team, one)
		say(g.Question.Answers[i][0])
	}
	want(t, "phase", g.Phase, "show")
	want(t, "all points", g.Scores[one], 21)
	p.do(0, Action{Do: "next", Round: g.Round, Seconds: -1})
	want(t, "the other team begins", g.Team, other)
	want(t, "no limit", g.EndsAt, 0)
	p.do(0, Action{Do: "reveal", Round: g.Round})
	p.do(0, Action{Do: "finish"})
	want(t, "points of the room", p.points(one), teamsGame)
	p.do(0, Action{Do: "resume"})
	want(t, "points of the room", p.points(one), 0)
	p.do(0, Action{Do: "next", Round: g.Round})
	for range 2 { // The whole team leaves.
		p.do(0, Action{Do: "kick", ID: p.id(p.of(one, ""))})
	}
	want(t, "team", g.Team, other)
	for range topMisses {
		p.do(0, Action{Do: "skip", Round: g.Round})
	}
	want(t, "phase", g.Phase, "show")
}

func TestDontsay(t *testing.T) {
	p := mixed(t, "dontsay", 4, 2)
	g := p.room.Dontsay
	p.do(0, Action{Do: "start", N: 1, Seconds: 30})
	one := g.Team
	other := g.Teams[1-slices.Index(g.Teams, one)]
	speaker, guesser, watcher := p.index(g.Speaker), p.of(one, g.Speaker), p.of(other, "")
	p.do(guesser, Action{Do: "go", Round: g.Round})
	want(t, "phase", g.Phase, "ready")
	p.do(speaker, Action{Do: "go", Round: g.Round})
	sees := func(who int) bool { return strings.Contains(p.sees(who), fmt.Sprintf(`"word":%q`, g.Card.Word)) }
	want(t, "the speaker sees the card", sees(speaker), true)
	want(t, "the other team sees the card", sees(watcher), true)
	want(t, "who guesses sees the card", sees(guesser), false)
	want(t, "the host sees the card", sees(0), false)
	tap := func(who int, do string, n int) { p.do(who, Action{Do: do, N: n, Round: g.Round}) }
	tap(guesser, "got", g.Number)
	tap(guesser, "said", g.Number)
	tap(speaker, "said", g.Number)
	tap(watcher, "got", g.Number)
	tap(0, "said", g.Number)
	want(t, "words", len(g.Got), 0)
	tap(speaker, "got", g.Number)
	n := g.Number
	tap(watcher, "said", n) // Nobody can hear it that soon.
	want(t, "words after an early bell", len(g.Got), 1)
	p.at += cardHeard
	tap(watcher, "said", n)
	tap(speaker, "got", n) // At the same moment.
	tap(speaker, "pass", g.Number)
	want(t, "words", len(g.Got), 2)
	want(t, "points", g.Scores[one], 1)
	p.wakeAt(g.EndsAt + votesLate)
	want(t, "phase", g.Phase, "show")
	p.do(0, Action{Do: "mark", N: 1, On: true, Round: g.Round})
	want(t, "points after the host has decided", g.Scores[one], 2)
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "team", g.Team, other)
	first := g.Speaker
	p.do(0, Action{Do: "other", Round: g.Round})
	want(t, "somebody else", g.Speaker != first, true)
	p.do(p.index(g.Speaker), Action{Do: "go", Round: g.Round})
	p.do(0, Action{Do: "stop", Round: g.Round})
	want(t, "all had their turns", g.ended(p.room), true)
	want(t, "no words", strings.Contains(p.sees(0), `"got":[]`), true)
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "phase", g.Phase, "over")
	want(t, "points of the room", p.points(one), teamsGame)
	p.do(0, Action{Do: "resume"})
	want(t, "phase after the real end", g.Phase, "over")
	p.do(0, Action{Do: "new"})
	want(t, "turns", g.Each, 1)
	p.do(0, Action{Do: "start", N: 1, Round: g.Round})
	p.do(0, Action{Do: "kick", ID: g.Speaker})
	want(t, "phase without the speaker", g.Phase, "show")
	p.do(0, Action{Do: "next", Round: g.Round})
	p.do(p.index(g.Speaker), Action{Do: "go", Round: g.Round})
	p.do(0, Action{Do: "stop", Round: g.Round})
	p.fails("the other team has only one player", 0, Action{Do: "next", Round: g.Round})
	p.do(0, Action{Do: "finish"})
	want(t, "phase", g.Phase, "over")
}

func TestSpies(t *testing.T) {
	p := mixed(t, "spies", 9, 3)
	g := p.room.Spies
	names := p.room.pair(g.Names)
	third := p.room.teams()[2].Name
	p.do(0, Action{Do: "team", Value: third})
	p.do(0, Action{Do: "start", Round: g.Round})
	want(t, "who plays", g.Names, [2]string{names[1], third})
	count := [4]int{}
	for _, kind := range g.Kinds {
		count[kind]++
	}
	want(t, "words of the team that begins", count[g.Side], 9)
	want(t, "the other words", [3]int{count[1-g.Side], count[spyNobody], count[spyTrap]}, [3]int{8, 6, 1})
	chief := func() int { return p.index(g.Chiefs[g.Side]) }
	guesser := func() int { return p.of(g.Names[g.Side], g.Chiefs[g.Side]) }
	for who := range p.room.Members {
		knows := slices.Contains(g.Chiefs[:], p.id(who))
		want(t, fmt.Sprint("who knows: ", who), strings.Contains(p.sees(who), `"kind":3`), knows)
	}
	// word is one that is still hidden.
	word := func(kind int) int {
		for i := range g.Words {
			if g.Kinds[i] == kind && !g.Open[i] {
				return i
			}
		}
		t.Fatal("no word is left")
		return -1
	}
	clue := func(n int) { t.Helper(); p.do(chief(), Action{Do: "clue", Text: "Xylophonist", N: n, Round: g.Round}) }
	turn := func(n int) { t.Helper(); p.do(guesser(), Action{Do: "turn", N: n, Round: g.Round}) }
	side := g.Side
	p.do(guesser(), Action{Do: "clue", Text: "Xylophonist", N: 1, Round: g.Round})
	want(t, "phase after a clue from somebody else", g.Phase, "clue")
	p.fails("a word from the table", chief(), Action{Do: "clue", Text: g.Words[0], N: 1, Round: g.Round})
	p.fails("two words", chief(), Action{Do: "clue", Text: "two words", N: 1, Round: g.Round})
	clue(1)
	p.do(chief(), Action{Do: "turn", N: word(side), Round: g.Round})
	p.do(p.index(g.Chiefs[1-side]), Action{Do: "turn", N: word(side), Round: g.Round})
	want(t, "words of the team", g.hidden(side), 9)
	round := g.Round
	turn(word(side))
	p.do(guesser(), Action{Do: "turn", N: word(spyTrap), Round: round}) // Somebody else from the team, at the same moment.
	want(t, "phase", g.Phase, "guess")
	want(t, "words of the team", g.hidden(side), 8)
	if !strings.Contains(p.sees(guesser()), `"open":true`) {
		t.Error("the word isn't open")
	}
	turn(word(side)) // One more than the number.
	want(t, "the other team is next", g.Side, 1-side)
	clue(2)
	turn(word(spyNobody))
	want(t, "after a word of nobody", g.Side, side)
	clue(2)
	turn(word(1 - side))
	want(t, "after a word of the others", g.Side, 1-side)
	want(t, "their words", g.hidden(1-side), 7)
	clue(7)
	for g.Phase == "guess" {
		turn(word(g.Side))
	}
	want(t, "phase", g.Phase, "over")
	want(t, "winner", g.Winner, 1-side)
	want(t, "points of the room", p.points(g.Names[1-side]), teamsGame)
	want(t, "everybody sees all", strings.Contains(p.sees(0), `"kind":3`), true)

	old := g.Chiefs
	p.do(0, Action{Do: "start", Round: g.Round})
	want(t, "new chiefs", g.Chiefs[0] != old[0] && g.Chiefs[1] != old[1], true)
	side = g.Side
	p.do(chief(), Action{Do: "clue", Text: "Xylophonist", N: 1, Round: g.Round})
	p.do(guesser(), Action{Do: "enough", Round: g.Round})
	want(t, "after enough", g.Side, 1-side)
	clue(1)
	turn(word(spyTrap))
	want(t, "winner after the trap", g.Winner, side)
	want(t, "trap", g.Trap, true)

	// With a time limit, and a chief who leaves.
	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", Round: g.Round})
	want(t, "no clues", strings.Contains(p.sees(0), `"clues":[]`), true)
	p.do(0, Action{Do: "skip", Round: g.Round})
	g.Phase = "over"
	p.do(0, Action{Do: "new"})
	p.do(0, Action{Do: "start", Seconds: 30, Round: g.Round})
	side = g.Side
	p.wakeAt(g.EndsAt + votesLate)
	want(t, "after the time", g.Side, 1-side)
	gone := g.Chiefs[0]
	p.do(0, Action{Do: "kick", ID: gone})
	want(t, "a new chief", g.Chiefs[0] != gone && slices.Contains(p.room.team(g.Names[0]).IDs, g.Chiefs[0]), true)
	p.do(0, Action{Do: "kick", ID: g.Chiefs[0]})
	want(t, "phase without enough people", g.Phase, "setup")
	p.fails("not enough people", 0, Action{Do: "start", Round: g.Round})
}

// In the middle of each game, somebody mixes again, and then there are no teams at all.
func TestMixingInTheMiddle(t *testing.T) {
	for game, start := range map[string]Action{"top": {Do: "next"}, "dontsay": {Do: "start"}, "spies": {Do: "start"}, "tug": {Do: "start"}, "race": {Do: "next"}} {
		p := mixed(t, game, 6, 3)
		p.do(0, start)
		p.do(0, Action{Do: "goto", Game: "groups"})
		p.do(0, Action{Do: "clear"})
		p.do(0, Action{Do: "goto", Game: game})
		for who := range p.room.Members {
			want(t, game, p.view(who)["phase"], any("setup"))
		}
	}
}

// A room from version 1.5.1 has its drawing right in the game.
func TestOldDrawing(t *testing.T) {
	var g Doodle
	if err := json.Unmarshal([]byte(`{"Phase":"draw","Paper":4,"Ink":[{"k":1,"f":true,"c":2,"w":1,"p":[1,2,3,4]}],"Points":2}`), &g); err != nil {
		t.Fatal(err)
	}
	want(t, "an old drawing", fmt.Sprint(g.Paper, len(g.Ink), g.Points), "4 1 2")
}

func TestRace(t *testing.T) {
	p := mixed(t, "race", 7, 2) // 3 + 2 + 2
	g := p.room.Race
	pages := map[int]*conn{}
	for c := range p.room.conns {
		pages[slices.Index(p.room.Members, c.member)] = c
	}
	// news is what a page gets of the drawings: if it starts again, and then how many pieces of each, from which one on.
	news := func(who int) string {
		p.room.mu.Lock()
		defer p.room.mu.Unlock()
		first, got := -1, map[string]string{}
		for data := p.news(pages[who]); data != nil; data = p.news(pages[who]) { // One drawing at a time.
			var m struct {
				What struct {
					From   int
					Papers map[string]struct {
						From int
						Ink  []Ink
					}
				}
			}
			if err := json.Unmarshal(data, &m); err != nil {
				t.Fatal(err)
			}
			if first < 0 {
				first = m.What.From
			}
			if len(m.What.Papers) > 1 {
				t.Error("more than one drawing at once")
			}
			for name, paper := range m.What.Papers {
				got[name] = fmt.Sprint(paper.From, "+", len(paper.Ink))
			}
		}
		if first < 0 {
			return "nothing"
		}
		all := []string{}
		for _, team := range p.room.teams() {
			if got[team.Name] != "" {
				all = append(all, got[team.Name])
			}
		}
		return fmt.Sprint(first, " ", strings.Join(all, " "))
	}
	p.do(0, Action{Do: "next", Seconds: 60})
	want(t, "teams that play", len(g.Artists), 3)
	one, two := p.room.teams()[0].Name, p.room.teams()[1].Name
	artist, guesser := p.index(g.Artists[one]), p.of(one, g.Artists[one])
	rival, rivals := p.index(g.Artists[two]), p.of(two, g.Artists[two])
	g.Word = "hot dog"
	for who := range p.room.Members {
		draws := false
		for _, id := range g.Artists {
			draws = draws || id == p.id(who)
		}
		want(t, fmt.Sprint("who sees the word: ", who), strings.Contains(p.sees(who), "hot dog"), draws)
	}
	draw := func(who int) {
		p.try(who, Action{Do: "ink", Round: g.Round, Ink: &Ink{First: true, At: []int{1, 2, 3, 4}}})
	}
	guess := func(who int, text string) { p.do(who, Action{Do: "guess", Text: text, Round: g.Round}) }
	draw(artist)
	guess(guesser, "hot dog")
	want(t, "lines before the start", len(g.Papers[one].Ink), 0)
	want(t, "phase after a guess before the start", g.Phase, "draw")
	p.at = g.OpenAt
	want(t, "the first news", news(guesser), "0 0+0")
	draw(artist)
	draw(artist)
	draw(guesser)
	draw(rival)
	want(t, "the drawing of the own team", news(guesser), "1 0+2")
	want(t, "nothing new", news(guesser), "nothing")
	want(t, "the drawing of the other team", news(rivals), "0 0+1")
	want(t, "the big screen", news(0), "0 ")
	draw(rival)
	want(t, "others draw on", news(guesser), "nothing")
	p.do(artist, Action{Do: "undo", Round: g.Round})
	want(t, "after taking a line back", news(guesser), "1 0+1")
	p.do(guesser, Action{Do: "wipe", Round: g.Round})
	want(t, "somebody else empties the paper", len(g.Papers[one].Ink), 1)

	guess(guesser, "a sausage")
	p.fails("close", guesser, Action{Do: "guess", Text: "hot dig", Round: g.Round})
	guess(artist, "hot dog")
	guess(0, "hot dog")
	want(t, "phase", g.Phase, "draw")
	want(t, "who sees the guess", fmt.Sprint(strings.Contains(p.sees(artist), "sausage"), strings.Contains(p.sees(rivals), "sausage"), strings.Contains(p.sees(0), "sausage")), "true false false")
	round := g.Round
	guess(rivals, "Hotdogs")
	p.do(guesser, Action{Do: "guess", Text: "hot dog", Round: round}) // A moment later.
	want(t, "phase", g.Phase, "show")
	want(t, "winner", g.Winner, two)
	want(t, "points", fmt.Sprint(g.Scores[one], g.Scores[two]), "0 1")
	want(t, "all drawings in the end", news(0), "1 0+1 0+2 0+0")
	want(t, "the others in the end", news(guesser), "1 0+2 0+0")
	want(t, "the word in the end", strings.Contains(p.sees(0), "hot dog"), true)

	old := g.Artists
	p.do(0, Action{Do: "next", Round: g.Round})
	for name, id := range g.Artists {
		want(t, name+" has another artist", id != old[name], true)
	}
	want(t, "a new paper", news(0), "0 ")
	p.wakeAt(g.EndsAt + doodleLate)
	want(t, "nobody has found it", g.Phase+g.Winner, "show")
	p.do(0, Action{Do: "finish"})
	want(t, "points of the room", p.points(two), teamsGame)
	p.do(0, Action{Do: "resume"})
	want(t, "points of the room", p.points(two), 0)

	// Without two people who are here, a team waits. The artist leaves, and the others go on.
	for _, id := range p.room.team(two).IDs {
		delete(p.room.conns, pages[p.index(id)])
	}
	p.do(0, Action{Do: "next", Round: g.Round})
	want(t, "teams that play", len(g.Artists), 2)
	p.do(0, Action{Do: "kick", ID: g.Artists[one]})
	want(t, "phase without an artist", g.Phase, "draw")
	for who := range p.room.Members {
		p.sees(who)
	}
}

// What nobody plays anymore must come to rest, and one room must not become too big for an old phone.
func TestTeamLimits(t *testing.T) {
	p := mixed(t, "spies", 6, 3)
	spies := p.room.Spies
	p.do(0, Action{Do: "start", Seconds: 30, Round: spies.Round})
	for range spyIdle {
		want(t, "the clock runs", spies.EndsAt > 0, true)
		p.wakeAt(spies.next())
	}
	want(t, "the clock stands still", spies.next(), 0)
	p.do(p.index(spies.Chiefs[spies.Side]), Action{Do: "clue", Text: "Xylophonist", N: 1, Round: spies.Round})
	want(t, "the clock runs again", spies.EndsAt > 0, true)

	p = mixed(t, "dontsay", 4, 2)
	talk := p.room.Dontsay
	p.do(0, Action{Do: "start", N: 1, Seconds: 300})
	p.do(p.index(talk.Speaker), Action{Do: "go", Round: talk.Round})
	for range cardsMost + 5 {
		p.do(p.index(talk.Speaker), Action{Do: "got", N: talk.Number, Round: talk.Round})
	}
	want(t, "cards of one turn", fmt.Sprint(len(talk.Got), talk.Phase), fmt.Sprint(cardsMost, "show"))

	p = mixed(t, "race", 20, 2)
	race := p.room.Race
	p.do(0, Action{Do: "next"})
	want(t, "teams that draw", len(race.Papers), 10)
	p.at, race.Word = race.OpenAt, "hot dog"
	last := p.room.teams()[9].Name
	first := p.room.teams()[0].Name
	guess := func(team string, text string) {
		p.do(p.of(team, race.Artists[team]), Action{Do: "guess", Text: text, Round: race.Round})
	}
	guess(last, "only one")
	for i := range raceTries + 9 {
		guess(first, fmt.Sprint("number ", i))
	}
	want(t, "guesses of a team that tries a lot", len(race.latest(first, 999)), raceTries)
	want(t, "guesses of another team", len(race.latest(last, 999)), 1)
	artist := p.index(race.Artists[first])
	line := Action{Do: "ink", Round: race.Round, Ink: &Ink{First: true, At: make([]int, 600)}}
	for range sketchFull/300 + 5 {
		p.try(artist, line)
	}
	paper := race.Papers[first]
	want(t, "points on a full paper", paper.Points, sketchFull/300*300)
	p.try(artist, Action{Do: "undo", Round: race.Round})
	want(t, "points after taking a line back", paper.Points, sketchFull/300*300-300)
	want(t, "the last line fits again", p.try(artist, line) == nil, true)
	guess(last, "hot dog")
	own := p.room.teams()[8].Name
	sees := p.view(p.of(own, ""))["shown"].([]any)
	want(t, "drawings in the end", fmt.Sprint(len(sees), sees[0] == last, sees[1] == own), fmt.Sprint(raceShown, true, true))
	p.room.mu.Lock()
	for c := range p.room.conns {
		n := 0
		for data := p.news(c); data != nil; data = p.news(c) {
			n += strings.Count(string(data), `"ink":`)
		}
		want(t, "drawings that a page gets", n, raceShown)
	}
	p.room.mu.Unlock()
}

// The quick way to find the same words has to find what alike finds.
func TestThreeWords(t *testing.T) {
	p := newPlay(t, "three", 1)
	g := p.room.Three
	for range 300 {
		words, all := []string{}, []string{}
		for range 8 {
			words = append(words, []string{"a", "as", "ass", "A S", "b", "bs", "s", "ss", "🎉", "🎉🎉", "🎉s", "c d", "cds"}[dice.IntN(13)])
		}
		for _, word := range words {
			if !slices.ContainsFunc(all, func(other string) bool { return alike(hintKey(other), hintKey(word)) }) {
				all = append(all, word)
			}
		}
		g.Sheets[p.id(1)] = words
		want(t, fmt.Sprint(words), fmt.Sprint(g.words(p.room)), fmt.Sprint(all))
	}
}

// When a whole team goes for a walk, the host can still go on.
func TestSkipTeam(t *testing.T) {
	for _, game := range []string{"three", "dontsay"} {
		p := mixed(t, game, 6, 2)
		for who := 1; who <= 6; who++ {
			p.try(who, Action{Do: "write", Choices: []string{fmt.Sprint("word ", who)}})
		}
		p.do(0, Action{Do: "start", N: 1})
		phase := func() string { return p.view(0)["phase"].(string) }
		team := func() string { return p.view(0)["team"].(string) }
		want(t, game, phase(), "ready")
		first := team()
		for _, id := range p.room.team(first).IDs {
			for c := range p.room.conns {
				if c.member.ID == id {
					delete(p.room.conns, c)
				}
			}
		}
		round := func() int { return int(p.view(0)["round"].(float64)) }
		p.fails("nobody else is here", 0, Action{Do: "other", Round: round()})
		p.do(1, Action{Do: "stop", Round: round()})
		want(t, "after a guest wants to skip", phase(), "ready")
		p.do(0, Action{Do: "stop", Round: round()})
		want(t, game, phase(), "show")
		p.do(0, Action{Do: "next", Round: round()})
		want(t, game, phase(), "ready")
		want(t, "another team", team() != first, true)
	}
}

// The best team has gone home. Then the next one wins.
func TestWinnersWhoLeft(t *testing.T) {
	p := mixed(t, "top", 6, 2)
	p.do(0, Action{Do: "next"})
	teams := slices.Clone(p.room.teams())
	p.room.Top.Scores = map[string]int{teams[0].Name: 9, teams[1].Name: 5, teams[2].Name: 1}
	for _, id := range teams[0].IDs {
		p.do(0, Action{Do: "kick", ID: id})
	}
	p.do(0, Action{Do: "reveal", Round: p.room.Top.Round})
	p.do(0, Action{Do: "finish"})
	want(t, "winner", fmt.Sprint(p.room.Top.Won), fmt.Sprint([]string{teams[1].Name}))
	want(t, "points of the room", p.points(teams[1].Name), teamsGame)
}

// Who was a chief has seen whose words they are.
func TestOldChief(t *testing.T) {
	p := mixed(t, "spies", 8, 4)
	g := p.room.Spies
	p.do(0, Action{Do: "start", Round: g.Round})
	side := g.Side
	old := p.index(g.Chiefs[side])
	p.do(0, Action{Do: "other", Round: g.Round})
	want(t, "a new chief", g.Chiefs[side] != p.id(old), true)
	want(t, "who has seen it", p.view(old)["knew"], any(true))
	p.do(p.index(g.Chiefs[side]), Action{Do: "clue", Text: "Xylophonist", N: 1, Round: g.Round})
	p.do(old, Action{Do: "turn", N: 0, Round: g.Round})
	want(t, "words that the old chief turned over", slices.Contains(g.Open, true), false)
	id := p.id(old)
	p.do(0, Action{Do: "kick", ID: g.Chiefs[side]}) // Then it's the old chief again.
	want(t, "the chief", g.Chiefs[side], id)
	want(t, "phase", g.Phase, "guess")
	p.do(0, Action{Do: "new"})
	want(t, "who has seen the next one", len(g.Knew), 0)
}
