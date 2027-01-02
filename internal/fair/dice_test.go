package fair

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func TestDice(t *testing.T) {
	// All orders of four people come equally often, also when many rooms draw at the same time.
	var mu sync.Mutex
	var all sync.WaitGroup
	seen := map[string]int{}
	for range 8 {
		all.Go(func() {
			for range 3000 {
				order := fmt.Sprint(shuffled([]string{"a", "b", "c", "d"}))
				mu.Lock()
				seen[order]++
				mu.Unlock()
			}
		})
	}
	all.Wait()
	want(t, "orders", len(seen), 24)
	off := 0.0
	for _, n := range seen {
		off += float64(n-1000) * float64(n-1000) / 1000
	}
	if off > 70 { // Once in a million runs, a fair shuffle is off by more.
		t.Errorf("some orders come more often than others: %v", seen)
	}
}

// Everything that is drawn has to come from dice.
func TestOnlyDice(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	files = append(files, "../../main.go")
	other := regexp.MustCompile(`\brand\.(Int|Uint|N\(|Float|Perm|Shuffle|Norm|Exp)\w*`)
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if found := other.FindString(string(text)); found != "" {
			t.Errorf("%s uses %s instead of dice", name, found)
		}
	}
}
