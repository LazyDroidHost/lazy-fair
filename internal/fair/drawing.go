package fair

// Drawing is one sheet of paper. Doodle Guess has one, and Doodle Race one for each team.
type Drawing struct {
	Paper  int   // Goes up when lines are taken away, so each page knows that it has to start again.
	Ink    []Ink // The lines, in pieces.
	Points int   // How many points all of its lines have.
}

// Ink is a piece of a line. While somebody draws, each line comes in many of them.
type Ink struct {
	Key   int   `json:"k"` // From the page that drew it, which has it already.
	First bool  `json:"f"` // A new line starts here.
	Color int   `json:"c"`
	Width int   `json:"w"`
	At    []int `json:"p"` // x and y by turns: 0 to 1000, and 0 to 750.
}

const (
	paperFull  = 40000 // Points on one paper.
	sketchFull = 10000 // And on one of many.
)

// seen is what a page has of a drawing already.
type seen struct {
	paper int
	inked int // How many pieces.
}

// paint does what an artist does to their drawing: "ink", "undo" and "wipe".
func (d *Drawing) paint(a Action, full int) error {
	switch a.Do {
	case "ink":
		if a.Ink == nil || len(a.Ink.At) < 2 || len(a.Ink.At) > 600 || len(a.Ink.At)%2 > 0 {
			return nil
		}
		if d.Points+len(a.Ink.At)/2 > full {
			return oops("The paper is full. That's a lot of ink!")
		}
		ink := *a.Ink
		ink.Color, ink.Width = min(max(ink.Color, 0), 8), min(max(ink.Width, 0), 3)
		for i := range ink.At {
			ink.At[i] = min(max(ink.At[i], 0), 1000-250*(i%2))
		}
		d.Ink = append(d.Ink, ink)
		d.Points += len(ink.At) / 2
	case "undo":
		if len(d.Ink) == 0 {
			return nil
		}
		last := len(d.Ink) - 1
		for last > 0 && !d.Ink[last].First {
			last--
		}
		for _, ink := range d.Ink[last:] {
			d.Points = max(d.Points-len(ink.At)/2, 0)
		}
		d.Ink = d.Ink[:last:last]
		d.Paper++
	case "wipe":
		d.clean()
	}
	return quickly
}

func (d *Drawing) clean() {
	d.Ink, d.Points = nil, 0
	d.Paper++
}

// since is what a page doesn't have yet, and from which piece on. It says no if there is nothing new.
func (d *Drawing) since(s *seen) (from int, ink []Ink, fresh bool) {
	if s.paper != d.Paper {
		s.paper, s.inked = d.Paper, 0
	} else if s.inked == len(d.Ink) {
		return 0, nil, false
	}
	from = s.inked
	s.inked = len(d.Ink)
	return from, append([]Ink{}, d.Ink[from:]...), true
}
