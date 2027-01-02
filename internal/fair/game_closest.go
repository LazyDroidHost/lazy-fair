package fair

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Closest has a secret number. The closest guess wins, and if two are equally close, the faster one.
type Closest struct {
	Phase    string // setup, open, done
	Round    int
	Question string
	Decimals int
	Target   int64 // In the smallest unit: 12.34 with two decimals is 1234. So nothing is ever rounded.
	Seconds  int   // To guess. Rooms from before this existed have 0 here.
	OpenAt   int64
	EndsAt   int64
	Guesses  []Guess
}

type Guess struct {
	ID string
	N  int64
	Ms int64
}

const (
	maxDecimals = 6
	closestLate = 400 // For guesses that were on their way when the time ended.
)

// parseNumber reads what people type, such as 1,234.5 or 12,5, in the smallest unit.
func parseNumber(text string, decimals int) (int64, error) {
	text = strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "", "'", "", "−", "-").Replace(strings.TrimSpace(text))
	if !strings.Contains(text, ".") && strings.Count(text, ",") == 1 {
		// Many keyboards only have a comma. 1,234 is a thousand, 12,5 is twelve and a half.
		if before, after, _ := strings.Cut(text, ","); len(after) != 3 || strings.Trim(before, "-+0") == "" {
			text = before + "." + after
		}
	}
	text = strings.ReplaceAll(text, ",", "")
	minus := strings.HasPrefix(text, "-")
	text = strings.TrimPrefix(strings.TrimPrefix(text, "-"), "+")
	whole, part, _ := strings.Cut(text, ".")
	if whole+part == "" || strings.Trim(whole+part, "0123456789") != "" {
		return 0, oops("Please type a number.")
	}
	part = strings.TrimRight(part, "0")
	if len(part) > decimals {
		if decimals == 0 {
			return 0, oops("Only whole numbers in this round.")
		}
		return 0, oops(fmt.Sprintf("Only up to %d digits after the point.", decimals))
	}
	whole = strings.TrimLeft(whole, "0")
	if len(whole) > 12 {
		return 0, oops("That number is too big.")
	}
	n, err := strconv.ParseInt("0"+whole+part+strings.Repeat("0", decimals-len(part)), 10, 64)
	if err != nil {
		return 0, oops("Please type a number.")
	}
	if minus {
		n = -n
	}
	return n, nil
}

func formatNumber(n int64, decimals int) string {
	minus := ""
	if n < 0 {
		minus, n = "-", -n
	}
	digits := fmt.Sprintf("%0*d", decimals+1, n)
	whole, part := digits[:len(digits)-decimals], digits[len(digits)-decimals:]
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if part = strings.TrimRight(part, "0"); part != "" {
		part = "." + part
	}
	return minus + whole + part
}

func (g *Closest) off(guess Guess) int64 {
	if guess.N > g.Target {
		return guess.N - g.Target
	}
	return g.Target - guess.N
}

// reveal puts the closest guess first, and of two that are as close the faster one.
func (g *Closest) reveal() {
	slices.SortStableFunc(g.Guesses, func(a, b Guess) int {
		return cmp.Or(cmp.Compare(g.off(a), g.off(b)), cmp.Compare(a.Ms, b.Ms))
	})
	g.Phase = "done"
}

func (g *Closest) act(r *Room, m *Member, a Action) error {
	if a.Do == "guess" {
		if g.Phase != "open" || a.Round != g.Round || m.Host || g.EndsAt > 0 && a.at > g.EndsAt {
			return nil
		}
		n, err := parseNumber(a.Value, g.Decimals)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(g.Guesses, func(other Guess) bool { return other.ID == m.ID })
		if i >= 0 && g.Guesses[i].N == n {
			return nil
		}
		// Whoever changes their mind also gets a new time.
		g.Guesses = slices.DeleteFunc(g.Guesses, func(other Guess) bool { return other.ID == m.ID })
		g.Guesses = append(g.Guesses, Guess{m.ID, n, max(a.at-g.OpenAt, 0)})
		return nil
	}
	if !m.Host {
		return nil
	}
	switch a.Do {
	case "start":
		if a.N < 0 || a.N > maxDecimals {
			return oops(fmt.Sprintf("Between 0 and %d digits after the point.", maxDecimals))
		}
		target, err := parseNumber(a.Value, a.N)
		if err != nil {
			return err
		}
		if a.Round != g.Round || g.Phase == "open" {
			return nil
		}
		seconds := min(max(cmp.Or(a.Seconds, 30), 1), 300)
		*g = Closest{Phase: "open", Round: g.Round + 1, Question: tidy(a.Text, 200), Decimals: a.N, Target: target, Seconds: seconds, OpenAt: now()}
		g.EndsAt = g.OpenAt + int64(seconds)*1000
	case "reveal":
		if g.Phase != "open" || a.Round != g.Round {
			return nil
		}
		if len(g.Guesses) == 0 {
			return oops("Nobody has guessed yet.")
		}
		g.reveal()
	case "new":
		*g = Closest{Phase: "setup", Round: g.Round + 1, Decimals: g.Decimals, Seconds: g.Seconds}
	}
	return nil
}

func (g *Closest) view(r *Room, m *Member) any {
	view := map[string]any{"phase": g.Phase, "round": g.Round, "question": g.Question, "decimals": g.Decimals, "openAt": g.OpenAt, "endsAt": g.EndsAt, "seconds": cmp.Or(g.Seconds, 30)}
	done := []string{}
	ranking := []map[string]any{}
	for _, guess := range g.Guesses {
		done = append(done, guess.ID)
		if guess.ID == m.ID {
			view["mine"] = formatNumber(guess.N, g.Decimals)
		}
		if g.Phase == "done" {
			ranking = append(ranking, map[string]any{"id": guess.ID, "value": formatNumber(guess.N, g.Decimals), "off": formatNumber(g.off(guess), g.Decimals), "ms": guess.Ms})
		}
	}
	view["guessed"] = done
	if g.Phase == "done" {
		view["target"] = formatNumber(g.Target, g.Decimals)
		view["ranking"] = ranking
	}
	return view
}

func (g *Closest) left(r *Room, id string) {
	g.Guesses = slices.DeleteFunc(g.Guesses, func(guess Guess) bool { return guess.ID == id })
}

func (g *Closest) next() int64 {
	if g.Phase == "open" && g.EndsAt > 0 {
		return g.EndsAt + closestLate
	}
	return 0
}

func (g *Closest) wake(r *Room, at int64) { g.reveal() }
