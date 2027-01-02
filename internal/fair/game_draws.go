package fair

import (
	"slices"
)

func shuffled(ids []string) []string {
	dice.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	return ids
}

// without is a new list. The old one stays as it is, because somebody may still need it.
func without(ids []string, id string) []string {
	return slices.DeleteFunc(slices.Clone(ids), func(other string) bool { return other == id })
}

// Wheel picks one person.
type Wheel struct {
	Spin   int
	IDs    []string // Who was on the wheel, in its order.
	Winner int      // Which one of them.
	Land   float64  // Where in the winner's slice the pointer stops, from 0 to 1.
	At     int64
	Once   bool     // Whoever has won isn't on the wheel anymore.
	Won    []string // The newest first.
}

const spinTime = 6500 // The pages need the same number.

func (g *Wheel) pool(r *Room) []string {
	ids := r.drawable()
	if g.Once {
		ids = slices.DeleteFunc(ids, func(id string) bool { return slices.Contains(g.Won, id) })
	}
	return ids
}

func (g *Wheel) act(r *Room, m *Member, a Action) error {
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "spin":
		if a.Round != g.Spin || now() < g.At+spinTime {
			return nil // Two taps, or it's still spinning.
		}
		ids := g.pool(r)
		if len(ids) == 0 {
			return oops("There is nobody on the wheel.")
		}
		g.Spin++
		g.IDs, g.Winner, g.Land, g.At = ids, dice.IntN(len(ids)), 0.12+0.76*dice.Float64(), now()
		g.Won = append([]string{ids[g.Winner]}, g.Won...)
		g.Won = g.Won[:min(len(g.Won), 1000)]
	case "once":
		g.Once = a.On
	case "clear":
		*g = Wheel{Spin: g.Spin + 1, Once: g.Once}
	}
	return nil
}

func (g *Wheel) view(r *Room, m *Member) any {
	return map[string]any{"spin": g.Spin, "ids": g.IDs, "winner": g.Winner, "land": g.Land, "at": g.At, "once": g.Once, "won": g.Won, "pool": g.pool(r)}
}

func (g *Wheel) left(r *Room, id string) {
	g.Won = without(g.Won, id)
	if slices.Contains(g.IDs, id) {
		g.IDs, g.Winner = nil, 0
	}
}

func (g *Wheel) next() int64       { return 0 }
func (g *Wheel) wake(*Room, int64) {}

// Groups puts everybody into random groups. They are also the teams of the room, see teams.go.
type Groups struct {
	Size   int
	Fewer  bool // If it doesn't work out: fewer and bigger groups, instead of more and smaller ones.
	Round  int
	At     int64
	Groups []Group
}

type Group struct {
	Name    string   `json:"name"`
	Picture string   `json:"picture"`
	IDs     []string `json:"ids"`
	Points  int      `json:"points"` // From all team games.
}

var (
	groupMoods = []string{"Wobbly", "Sneaky", "Mighty", "Dizzy", "Fancy", "Grumpy", "Turbo", "Cosmic", "Sleepy", "Spicy", "Jolly", "Secret", "Bouncy", "Fearless", "Wild", "Golden", "Noisy", "Royal", "Lucky", "Cheeky", "Groovy", "Electric", "Dramatic", "Invincible", "Suspicious", "Flying"}
	groupFoods = [][2]string{{"Tacos", "taco"}, {"Pizzas", "pizza"}, {"Pineapples", "pineapple"}, {"Doughnuts", "doughnut"}, {"Avocados", "avocado"}, {"Peppers", "hot-pepper"}, {"Cupcakes", "cupcake"}, {"Popcorns", "popcorn"}, {"Watermelons", "watermelon"}, {"Sushis", "sushi"}, {"Croissants", "croissant"}, {"Bananas", "banana"}, {"Cheeses", "cheese-wedge"}, {"Cherries", "cherries"}, {"Cookies", "cookie"}, {"Burgers", "hamburger"}, {"Ice Creams", "ice-cream"}, {"Lollipops", "lollipop"}, {"Mushrooms", "mushroom"}, {"Carrots", "carrot"}, {"Broccolis", "broccoli"}, {"Pretzels", "pretzel"}, {"Coconuts", "coconut"}, {"Waffles", "waffle"}, {"Pancakes", "pancakes"}, {"Bubble Teas", "bubble-tea"}, {"Dumplings", "dumpling"}, {"Peaches", "peach"}, {"Tomatoes", "tomato"}, {"Fries", "french-fries"}, {"Shortcakes", "shortcake"}, {"Potatoes", "potato"}}
)

func makeGroups(ids []string, size int, fewer bool) []Group {
	n := (len(ids) + size - 1) / size
	if fewer {
		n = max(len(ids)/size, 1)
	}
	moods, foods := dice.Perm(len(groupMoods)), dice.Perm(len(groupFoods))
	groups := make([]Group, n)
	for i := range groups {
		// With more groups than foods, the second round of foods gets other moods.
		food := groupFoods[foods[i%len(foods)]]
		groups[i] = Group{Name: groupMoods[moods[(i+i/len(foods))%len(moods)]] + " " + food[0], Picture: food[1]}
	}
	// One by one, like cards, so no group is more than one person bigger than another.
	for i, id := range shuffled(ids) {
		groups[i%n].IDs = append(groups[i%n].IDs, id)
	}
	return groups
}

func (g *Groups) act(r *Room, m *Member, a Action) error {
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "shuffle":
		if a.Round != g.Round {
			return nil
		}
		ids := r.drawable()
		if len(ids) < 2 {
			return oops("Groups need at least two people.")
		}
		g.Size, g.Fewer = min(max(a.N, 1), 500), a.On
		g.Groups = makeGroups(ids, g.Size, g.Fewer)
		g.Round++
		g.At = now()
		r.remixed()
	case "points": // For what LazyFair doesn't know, such as a game of darts.
		r.gets(a.Value, min(max(a.N, -1), 1))
	case "clear":
		*g = Groups{Size: g.Size, Fewer: g.Fewer, Round: g.Round + 1}
		r.remixed()
	}
	return nil
}

func (g *Groups) view(r *Room, m *Member) any {
	return map[string]any{"size": g.Size, "fewer": g.Fewer, "round": g.Round, "at": g.At, "pool": r.drawable()}
}

func (g *Groups) left(r *Room, id string) {
	for i := range g.Groups {
		g.Groups[i].IDs = without(g.Groups[i].IDs, id)
	}
	g.Groups = slices.DeleteFunc(g.Groups, func(one Group) bool { return len(one.IDs) == 0 })
}

func (g *Groups) next() int64       { return 0 }
func (g *Groups) wake(*Room, int64) {}

// Order puts everybody into a random order.
type Order struct {
	Round int
	At    int64
	IDs   []string
}

func (g *Order) act(r *Room, m *Member, a Action) error {
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "shuffle":
		if a.Round != g.Round {
			return nil
		}
		ids := r.drawable()
		if len(ids) < 2 {
			return oops("An order needs at least two people.")
		}
		g.IDs, g.At = shuffled(ids), now()
		g.Round++
	case "clear":
		*g = Order{Round: g.Round + 1}
	}
	return nil
}

func (g *Order) view(r *Room, m *Member) any {
	return map[string]any{"round": g.Round, "at": g.At, "ids": g.IDs, "pool": r.drawable()}
}

func (g *Order) left(r *Room, id string) { g.IDs = without(g.IDs, id) }
func (g *Order) next() int64             { return 0 }
func (g *Order) wake(*Room, int64)       {}
