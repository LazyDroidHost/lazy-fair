package fair

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// quiet is for tests in which something goes wrong on purpose.
func quiet(t *testing.T) *bytes.Buffer {
	var said bytes.Buffer
	log.SetOutput(&said)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &said
}

func TestManyPasswordsAtOnce(t *testing.T) {
	f := newFair(t, t.TempDir(), "")
	_, room := f.post("/api/rooms", visit{Name: "Ana", Password: "sesame"})
	s := newSite(f.hub, os.DirFS("../../web"), "", "")
	var guesses sync.WaitGroup
	var lock sync.Mutex
	got := map[error]int{}
	for i := range 200 {
		guesses.Go(func() {
			err := s.knock(f.hub.find(room["code"]), "192.0.2.1", fmt.Sprint(i))
			lock.Lock()
			defer lock.Unlock()
			got[err]++
		})
	}
	guesses.Wait()
	want(t, "passwords that were looked at", got[oops("That isn't the password of this room.")], 30)
	want(t, "the others", got[tooMany], 170)
	want(t, "the right one from somewhere else", s.knock(f.hub.find(room["code"]), "192.0.2.2", "sesame"), nil)
}

func TestGuesserNextToOthers(t *testing.T) {
	f := newFair(t, t.TempDir(), "only me")
	_, room := f.post("/api/rooms", visit{Name: "Ana", HostPassword: "only me"})
	for range 31 {
		f.post("/api/rooms/BBBBB/join", visit{Name: "Eve"})
	}
	f.page(room["code"], room["token"]).until("the room", func(m message) bool { return m.T == "state" })
	f.page(room["code"], "made up").until("a no", func(m message) bool { return m.T == "bye" && m.Why == "busy" })
	status, _ := f.post("/api/rooms", visit{Name: "Ben", HostPassword: "only me"})
	want(t, "opening a room after somebody else guessed codes", status, 200)
	for range 30 {
		f.post("/api/rooms", visit{Name: "Eve", HostPassword: "guess"})
	}
	status, _ = f.post("/api/rooms", visit{Name: "Eve", HostPassword: "only me"})
	want(t, "after guessing the password for hosts", status, 429)
}

func TestOtherWebsites(t *testing.T) {
	f := newFair(t, t.TempDir(), "")
	for _, c := range []struct {
		name, value string
		status      int
	}{{"Origin", "https://evil.example", 403}, {"Sec-Fetch-Site", "cross-site", 403}, {"Origin", f.url, 200}, {"Sec-Fetch-Site", "same-origin", 200}} {
		ask, _ := http.NewRequest("POST", f.url+"/api/rooms", strings.NewReader(`{"name":"Ana"}`))
		ask.Header.Set(c.name, c.value)
		answer, err := http.DefaultClient.Do(ask)
		if err != nil {
			t.Fatal(err)
		}
		answer.Body.Close()
		want(t, c.name+" "+c.value, answer.StatusCode, c.status)
	}
	for path, wanted := range map[string]string{"/": "same-origin", "/js/app.js": "same-origin", "/img/card.png": ""} {
		answer, err := http.Get(f.url + path)
		if err != nil {
			t.Fatal(err)
		}
		answer.Body.Close()
		want(t, path, answer.Header.Get("Cross-Origin-Resource-Policy"), wanted)
	}
}

func TestTwins(t *testing.T) {
	p := newPlay(t, "", 1)
	for _, name := range []string{"Host\u200d", "HOST\ufe0f", "\u3164Host", "Ho\u034fst"} {
		if _, err := p.room.join(name, "owl"); err == nil {
			t.Errorf("%q looks like the host", name)
		}
	}
	for _, name := range []string{"\u3164", "\u2800\u200d", " \ufe0f"} {
		if _, err := cleanName(name); err == nil {
			t.Errorf("nobody can see the name %q", name)
		}
	}
	for _, name := range []string{"👨‍👩‍👧", "❤️", "José"} {
		got, err := cleanName(name)
		want(t, name, got, name)
		want(t, name, err, nil)
	}
}

// broken is a room in which the quiz makes a mistake as soon as its time is over.
func broken(p *play) {
	p.room.mu.Lock()
	defer p.room.mu.Unlock()
	p.room.Quiz = &Quiz{Phase: "ask", EndsAt: 1, Answers: map[string]Answer{"x": {0, 5}}} // No scores, and no questions.
	p.room.Game = "quiz"
}

func TestMistakes(t *testing.T) {
	p := newPlay(t, "", 1)
	said := quiet(t)
	broken(p)
	p.room.wake()
	for c := range p.room.conns {
		if state, news := c.latest(true); state != nil || news != nil {
			t.Error("there is a state after a mistake")
		}
		break
	}
	want(t, "mistakes in the log", strings.Count(said.String(), "Mistake in the game"), 2)
	p.do(0, Action{Do: "goto", Game: "wheel"}) // It would wait forever if the lock was still taken.
	p.do(0, Action{Do: "spin", Game: "wheel"})
}

func TestTooMuch(t *testing.T) {
	p := newPlay(t, "", 1)
	var c *conn
	for other := range p.room.conns {
		if !other.member.Host {
			c = other
		}
	}
	c.budget, c.spent, c.asked = 40, now(), now()
	pong := []byte(`{"t":"pong"}`)
	want(t, "the answer to a ping", c.handle(pong), true)
	want(t, "is for free", c.budget, 40)
	for range 40 {
		want(t, "a pong without a ping", c.handle(pong), true)
	}
	want(t, "too many of them", c.handle(pong), false)
	c.budget = 40
	for range 40 {
		c.handle([]byte("{"))
	}
	want(t, "too much nonsense", c.handle([]byte("{")), false)

	// A page that doesn't keep up still hears that it has to go, and then can't do anything anymore.
	for len(c.out) < cap(c.out) {
		c.send("x")
	}
	p.do(0, Action{Do: "kick", ID: c.member.ID})
	var last []byte
	for len(c.out) > 0 {
		last = <-c.out
	}
	want(t, "the last message", string(last), `{"t":"bye","why":"kicked"}`)
	c.budget = 40
	c.handle([]byte(`{"t":"boop"}`))
	want(t, "boops of somebody who is gone", len(c.out), 0)

	p.do(0, Action{Do: "goto", Game: "poll"})
	choices := make([]string, 40_000)
	for i := range choices {
		choices[i] = fmt.Sprint(i)
	}
	start := time.Now()
	p.fails("thousands of choices", 0, Action{Do: "start", Text: "What?", Choices: choices})
	if took := time.Since(start); took > 200*time.Millisecond {
		t.Error("thousands of choices take ", took)
	}
}

func TestFilesOfRooms(t *testing.T) {
	quiet(t)
	dir := t.TempDir()
	put := func(name, text string) { os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600) }
	put("BBBBB.json", `{"Code":"BBBBB","Members":[{"ID":"a","Name":"Ana","Host":true}]}`)
	put("CCCCC.json", `{"Code":"CCCCC","Members":[{"ID":"a","Name":"Ana"}]}`) // No host.
	put("DDDDD.json", `{"Code":"DDDDD","Members":[null]}`)
	put("FFFFF.json", `{"Code":`)
	put("BBBBB.json.new", `{"Co`)
	h, err := openHub(dir)
	want(t, "opening", err, nil)
	want(t, "rooms", h.count(), 1)
	names := func() (names string) {
		files, _ := os.ReadDir(dir)
		for _, file := range files {
			names += file.Name() + " "
		}
		return
	}
	want(t, "files", names(), "BBBBB.json CCCCC.json.bad DDDDD.json.bad FFFFF.json.bad ")
	h.clear(now() + 89*day)
	want(t, "files after 89 days", names(), "CCCCC.json.bad DDDDD.json.bad FFFFF.json.bad ")
	h.clear(now() + 91*day)
	want(t, "files after 91 days", names(), "")
}

func TestDrawingSurvivesRestart(t *testing.T) {
	p := newPlay(t, "doodle", 2)
	p.do(0, Action{Do: "next"})
	g := p.room.Doodle
	artist := p.index(g.Artist)
	p.do(artist, Action{Do: "choose", Round: g.Round})
	p.room.hub.saveAll()
	p.do(artist, Action{Do: "ink", Round: g.Round, Ink: &Ink{First: true, At: []int{1, 2, 3, 4}}})
	for c := range p.room.conns {
		c.cancel = func() {}
	}
	p.room.hub.stop()
	again, err := openHub(p.room.hub.dir)
	want(t, "opening", err, nil)
	r := again.find(p.room.Code)
	r.mu.Lock()
	defer r.mu.Unlock()
	want(t, "ink after a restart", len(r.Doodle.Ink), 1)
	r.close()
}

// The time limits for requests must not end the live connections.
func TestSlowRequests(t *testing.T) {
	h, err := openHub(t.TempDir())
	want(t, "opening", err, nil)
	server := httptest.NewUnstartedServer(newSite(h, os.DirFS("../../web"), "", "").handler())
	real := newServer("", nil)
	if real.ReadTimeout == 0 || real.WriteTimeout == 0 {
		t.Error("slow requests have no limit")
	}
	server.Config.ReadTimeout, server.Config.WriteTimeout = 100*time.Millisecond, 100*time.Millisecond
	server.Start()
	t.Cleanup(func() { server.Close(); h.pages.Wait() })
	f := &fair{t, h, server.URL}
	_, room := f.post("/api/rooms", visit{Name: "Ana"})
	page := f.page(room["code"], room["token"])
	page.until("the room", func(m message) bool { return m.T == "state" })
	time.Sleep(300 * time.Millisecond)
	page.send(map[string]any{"t": "act", "do": "goto", "game": "wheel"})
	page.until("the game", func(m message) bool { return m.Game == "wheel" })

	// A stranger can't send much before saying who it is.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, strings.Replace(f.url, "http", "ws", 1)+"/ws/"+room["code"], nil)
	want(t, "calling", err, nil)
	defer ws.CloseNow()
	ws.Write(ctx, websocket.MessageText, []byte(`{"token":"`+strings.Repeat("x", 5000)+`"}`))
	_, _, err = ws.Read(ctx)
	want(t, "a huge hello", websocket.CloseStatus(err), websocket.StatusMessageTooBig)
}
