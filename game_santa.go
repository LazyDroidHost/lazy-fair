package main

import (
	"net/url"
	"strings"
)

// Santa draws who gives a present to whom. Each Santa only gets to see their own person and that person's wishes.
type Santa struct {
	Note   string // From the host, for example the budget and the date.
	Wishes map[string][]Wish
	Pairs  map[string]string // From the Santa to the one who gets the present.
	Draw   int
	New    map[string]bool // Who got another person, because theirs has left.
}

type Wish struct {
	Text string `json:"text"`
	Link string `json:"link"`
}

const maxWishes = 10

// cleanLink only lets addresses of websites through, and none that pretend to be another one.
func cleanLink(link string) (string, error) {
	link = strings.TrimSpace(link)
	if link == "" {
		return "", nil
	}
	if !strings.Contains(link, "://") {
		link = "https://" + link
	}
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.User != nil || !strings.Contains(strings.Trim(u.Hostname(), "."), ".") || len(link) > 2000 {
		return "", oops("This doesn't look like a link to a website: " + tidy(link, 60))
	}
	return u.String(), nil
}

func (g *Santa) act(r *Room, m *Member, a Action) error {
	switch a.Do {
	case "wishes":
		if _, in := g.Pairs[m.ID]; !in && !r.inDraws(m) {
			return nil
		}
		wishes := []Wish{}
		for _, wish := range a.Wishes {
			link, err := cleanLink(wish.Link)
			if err != nil {
				return err
			}
			if text := tidy(wish.Text, 200); text != "" || link != "" {
				wishes = append(wishes, Wish{text, link})
			}
		}
		if len(wishes) > maxWishes {
			return oops("Up to 10 wishes. Santa's sleigh is small.")
		}
		if len(wishes) == 0 {
			delete(g.Wishes, m.ID)
		} else {
			g.Wishes[m.ID] = wishes
		}
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "note":
		g.Note = tidy(a.Text, 300)
	case "draw":
		if a.Round != g.Draw {
			return nil
		}
		ids := shuffled(r.drawable())
		if len(ids) < 3 {
			return oops("Instant Santa needs at least three people. With two, it's no secret.")
		}
		// Everybody stands in one big circle, and gives to the next one. So nobody draws themselves.
		g.Pairs, g.New = map[string]string{}, nil
		for i, id := range ids {
			g.Pairs[id] = ids[(i+1)%len(ids)]
		}
		g.Draw++
	case "undo":
		g.Pairs, g.New = map[string]string{}, nil
		g.Draw++
	}
	return nil
}

func (g *Santa) view(r *Room, m *Member) any {
	type entry struct {
		ID     string `json:"id"`
		Wishes int    `json:"wishes"`
		In     bool   `json:"in"`
	}
	drawn := len(g.Pairs) > 0
	people := []entry{}
	for _, p := range r.Members {
		in := r.inDraws(p)
		if drawn {
			_, in = g.Pairs[p.ID]
		}
		if in || r.inDraws(p) {
			people = append(people, entry{p.ID, len(g.Wishes[p.ID]), in})
		}
	}
	view := map[string]any{"note": g.Note, "drawn": drawn, "draw": g.Draw, "wishes": g.Wishes[m.ID], "people": people}
	if other, in := g.Pairs[m.ID]; in {
		view["mine"] = map[string]any{"id": other, "wishes": g.Wishes[other], "new": g.New[m.ID]}
	}
	return view
}

// left closes the gap in the circle: whoever had the one who left now gives to the next one.
func (g *Santa) left(r *Room, id string) {
	delete(g.Wishes, id)
	delete(g.New, id)
	after, in := g.Pairs[id]
	if !in {
		return
	}
	delete(g.Pairs, id)
	if len(g.Pairs) < 2 {
		g.Pairs, g.New = map[string]string{}, nil
		return
	}
	for santa, other := range g.Pairs {
		if other == id {
			g.Pairs[santa] = after
			if g.New == nil {
				g.New = map[string]bool{}
			}
			g.New[santa] = true
		}
	}
}

func (g *Santa) next() int64       { return 0 }
func (g *Santa) wake(*Room, int64) {}
