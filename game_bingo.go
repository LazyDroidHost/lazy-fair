package main

import (
	"cmp"
	"hash/fnv"
	"math/bits"
	"math/rand/v2"
	"slices"
)

// Bingo has 75 numbers, and a card with 24 of them for everybody.
type Bingo struct {
	Phase   string // setup, play
	Round   int
	Full    bool   // The whole card has to be full, not only a line.
	Seed    uint64 // All cards come from it, also those of people who come later. Nobody may see it.
	Called  []int
	Marks   map[string]uint32 // One bit for each field of the card.
	Winners []BingoWinner
	Auto    bool  // The numbers come by themselves,
	Seconds int   // this far apart.
	OpenAt  int64 // When the last one came,
	NextAt  int64 // and when the next one does. 0 while it's paused.
}

type BingoWinner struct {
	ID    string `json:"id"`
	After int    `json:"after"` // How many numbers it took. Whoever needed as many shares the place.
}

const (
	bingoFree = 12 // The field in the middle.
	bingoAll  = 1<<25 - 1
	bingoSlow = 8 // Seconds between two numbers, unless the host changes it.
)

// bingoLines are the rows, the columns and the two diagonals, as bits.
var bingoLines = func() (lines []uint32) {
	var down, up uint32
	for i := range 5 {
		var row, column uint32
		for j := range 5 {
			row |= 1 << (i*5 + j)
			column |= 1 << (j*5 + i)
		}
		down |= 1 << (i * 6)
		up |= 1 << (i*4 + 4)
		lines = append(lines, row, column)
	}
	return append(lines, down, up)
}()

// card is the card of a person, row by row. The columns have 1 to 15, 16 to 30 and so on.
func (g *Bingo) card(id string) []int {
	h := fnv.New64a()
	h.Write([]byte(id))
	chance := rand.New(rand.NewPCG(g.Seed, h.Sum64()))
	card := make([]int, 25)
	for column := range 5 {
		for row, n := range chance.Perm(15)[:5] {
			card[row*5+column] = column*15 + n + 1
		}
	}
	card[bingoFree] = 0
	return card
}

// missing is how many fields somebody still needs.
func (g *Bingo) missing(marks uint32) int {
	marks |= 1 << bingoFree
	if g.Full {
		return 25 - bits.OnesCount32(marks)
	}
	least := 5
	for _, line := range bingoLines {
		least = min(least, 5-bits.OnesCount32(marks&line))
	}
	return least
}

func (g *Bingo) won(id string) bool {
	return slices.ContainsFunc(g.Winners, func(w BingoWinner) bool { return w.ID == id })
}

// draw takes the next number out of the drum.
func (g *Bingo) draw() {
	rest := []int{}
	for n := 1; n <= 75; n++ {
		if !slices.Contains(g.Called, n) {
			rest = append(rest, n)
		}
	}
	g.Called = append(g.Called, rest[dice.IntN(len(rest))])
	g.run(g.NextAt > 0)
}

// run starts the time until the next number, or pauses it.
func (g *Bingo) run(on bool) {
	g.OpenAt, g.NextAt = 0, 0
	if on && g.Auto && len(g.Called) < 75 {
		g.OpenAt, g.NextAt = now(), until(g.Seconds)
	}
}

// pace sets how many seconds are between two numbers. With 0, the host draws them.
func (g *Bingo) pace(seconds int) {
	if g.Auto = seconds > 0; g.Auto {
		g.Seconds = min(max(seconds, 2), 30)
	}
}

func (g *Bingo) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "cross":
		if g.Phase != "play" || a.Round != g.Round || !r.inDraws(m) || a.N < 1 {
			return nil
		}
		at := slices.Index(g.card(m.ID), a.N)
		if at < 0 {
			return nil
		}
		if !slices.Contains(g.Called, a.N) {
			return oops("That number hasn't come yet.")
		}
		g.Marks[m.ID] |= 1 << at
		return nil
	case "bingo":
		if g.Phase != "play" || a.Round != g.Round || !r.inDraws(m) || g.won(m.ID) {
			return nil
		}
		if g.missing(g.Marks[m.ID]) > 0 {
			return oops("Not yet! Have you crossed out all of them?")
		}
		g.Winners = append(g.Winners, BingoWinner{m.ID, len(g.Called)})
		g.run(false) // Time to cheer.
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "start":
		if g.Phase != "setup" || a.Round != g.Round {
			return nil
		}
		if len(r.drawable()) == 0 {
			return oops("Nobody is playing yet.")
		}
		*g = Bingo{Phase: "play", Round: g.Round + 1, Full: a.On, Seed: dice.Uint64(), Marks: map[string]uint32{}, Seconds: cmp.Or(g.Seconds, bingoSlow)}
		g.pace(a.Seconds)
		g.run(true)
	case "call":
		if g.Phase != "play" || a.Round != g.Round || a.N != len(g.Called) || len(g.Called) == 75 {
			return nil // Also for two taps.
		}
		g.draw()
	case "auto":
		if g.Phase != "play" || a.Round != g.Round {
			return nil
		}
		paused := g.Auto && g.NextAt == 0
		g.pace(a.Seconds)
		g.run(!paused)
	case "pause":
		if g.Phase == "play" && a.Round == g.Round {
			g.run(!a.On)
		}
	case "new":
		*g = Bingo{Phase: "setup", Round: g.Round + 1, Full: g.Full, Auto: g.Auto, Seconds: g.Seconds}
	}
	return nil
}

func (g *Bingo) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "full": g.Full, "pool": r.drawable(), "auto": g.Auto, "seconds": cmp.Or(g.Seconds, bingoSlow), "openAt": g.OpenAt, "endsAt": g.NextAt}
	if g.Phase == "setup" {
		return view
	}
	winners := g.Winners
	if winners == nil {
		winners = []BingoWinner{}
	}
	view["called"], view["winners"] = append([]int{}, g.Called...), winners
	view["done"] = r.those(g.won)
	soon := 0
	for _, id := range r.drawable() {
		if !g.won(id) && g.missing(g.Marks[id]) == 1 {
			soon++
		}
	}
	view["soon"] = soon // People who need only one more.
	if r.inDraws(m) {
		view["card"], view["marks"], view["missing"] = g.card(m.ID), g.Marks[m.ID]|1<<bingoFree, g.missing(g.Marks[m.ID])
	}
	return view
}

func (g *Bingo) left(r *Room, id string) {
	delete(g.Marks, id)
	g.Winners = slices.DeleteFunc(g.Winners, func(w BingoWinner) bool { return w.ID == id })
}

func (g *Bingo) next() int64 { return g.NextAt }

func (g *Bingo) wake(r *Room, at int64) {
	if r.Game != "bingo" || len(r.conns) == 0 {
		g.run(false) // Nobody would see the number.
		return
	}
	g.draw()
}
