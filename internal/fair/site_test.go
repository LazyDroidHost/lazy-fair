package fair

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type fair struct {
	t   *testing.T
	hub *hub
	url string
}

func newFair(t *testing.T, dir, hostPassword string) *fair {
	h, err := openHub(dir)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(newSite(h, os.DirFS("../../web"), hostPassword, "").handler())
	t.Cleanup(func() { server.Close(); h.pages.Wait() }) // What goes on would still look at the clock, and other tests change it.
	return &fair{t, h, server.URL}
}

func (f *fair) post(path string, body any) (int, map[string]string) {
	f.t.Helper()
	data, _ := json.Marshal(body)
	answer, err := http.Post(f.url+path, "application/json", bytes.NewReader(data))
	if err != nil {
		f.t.Fatal(err)
	}
	defer answer.Body.Close()
	var got map[string]string
	json.NewDecoder(answer.Body).Decode(&got)
	return answer.StatusCode, got
}

type page struct {
	t  *testing.T
	ws *websocket.Conn
}

func (f *fair) page(code, token string) *page {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, strings.Replace(f.url, "http", "ws", 1)+"/ws/"+code, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	ws.SetReadLimit(1 << 20)
	f.t.Cleanup(func() { ws.CloseNow() })
	p := &page{f.t, ws}
	p.send(map[string]any{"token": token})
	return p
}

func (p *page) send(value any) {
	p.t.Helper()
	data, _ := json.Marshal(value)
	if err := p.ws.Write(context.Background(), websocket.MessageText, data); err != nil {
		p.t.Fatal(err)
	}
}

type message struct {
	T, Game, Why, Text string
	People             []person
	View               map[string]any
}

// until reads on until something is right.
func (p *page) until(what string, right func(m message) bool) message {
	p.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		_, data, err := p.ws.Read(ctx)
		if err != nil {
			p.t.Fatalf("never got %s: %v", what, err)
		}
		var m message
		if err := json.Unmarshal(data, &m); err != nil {
			p.t.Fatal(err)
		}
		if m.T == "ping" {
			p.send(map[string]string{"t": "pong"})
		}
		if right(m) {
			return m
		}
	}
}

func TestEvening(t *testing.T) {
	dir := t.TempDir()
	f := newFair(t, dir, "")
	status, room := f.post("/api/rooms", visit{Name: "Ana", Avatar: "owl", Password: "sesame"})
	want(t, "status", status, 200)
	code := room["code"]
	if !codeShape.MatchString(code) {
		t.Fatal("strange code ", code)
	}
	status, _ = f.post("/api/rooms/"+code+"/join", visit{Name: "Ben", Password: "wrong"})
	want(t, "wrong password", status, 403)
	status, guest := f.post("/api/rooms/"+strings.ToLower(code)+"/join", visit{Name: "Ben", Avatar: "../../x", Password: "sesame"})
	want(t, "right password", status, 200)
	status, _ = f.post("/api/rooms/"+code+"/join", visit{Name: " ben ", Password: "sesame"})
	want(t, "the same name", status, 409)

	host, ben := f.page(code, room["token"]), f.page(code, guest["token"])
	host.until("both people", func(m message) bool {
		return len(m.People) == 2 && m.People[1].On && m.People[1].Avatar == "fox" && m.People[1].Name == "Ben"
	})
	host.send(map[string]any{"t": "act", "do": "goto", "game": "buzzer"})
	host.send(map[string]any{"t": "act", "do": "wait", "game": "buzzer", "n": 1})
	host.send(map[string]any{"t": "act", "do": "open", "game": "buzzer"})
	ben.until("open buzzers", func(m message) bool { return m.View["phase"] == "open" })
	time.Sleep(1050 * time.Millisecond) // The countdown.
	ben.send(map[string]any{"t": "act", "do": "buzz", "game": "buzzer", "round": 1})
	host.until("a buzz", func(m message) bool { b, _ := m.View["buzzes"].([]any); return len(b) == 1 })
	ben.send(map[string]any{"t": "act", "do": "kick", "id": "x"})
	ben.until("a no", func(m message) bool { return m.T == "oops" })
	ben.send(map[string]any{"t": "boop"})
	host.until("a boop", func(m message) bool { return m.T == "boop" })

	// The phone restarts.
	f.hub.stop()
	again := newFair(t, dir, "")
	want(t, "rooms", again.hub.count(), 1)
	ben = again.page(code, guest["token"])
	m := ben.until("the same game", func(m message) bool { return m.Game == "buzzer" })
	want(t, "buzzes", len(m.View["buzzes"].([]any)), 1)
	host = again.page(code, room["token"])
	host.send(map[string]any{"t": "act", "do": "closeRoom"})
	ben.until("a goodbye", func(m message) bool { return m.T == "bye" && m.Why == "closed" })
	for range 100 {
		if left, _ := os.ReadDir(dir); len(left) == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Error("the file of a closed room stays")
}

func TestStrangers(t *testing.T) {
	f := newFair(t, t.TempDir(), "only me")
	status, _ := f.post("/api/rooms", visit{Name: "Eve"})
	want(t, "opening without the host password", status, 403)
	_, room := f.post("/api/rooms", visit{Name: "Ana", HostPassword: "only me"})
	eve := f.page(room["code"], "made up")
	eve.until("a no", func(m message) bool { return m.T == "bye" && m.Why == "unknown" })
	data, _ := json.Marshal(f.hub.find(room["code"]))
	if strings.Contains(string(data), room["token"]) {
		t.Error("the token is in the file")
	}
	for range 40 {
		f.post("/api/rooms/BBBBB/join", visit{Name: "Eve"})
	}
	status, _ = f.post("/api/rooms/"+room["code"]+"/join", visit{Name: "Eve"})
	want(t, "after guessing many codes", status, 429)

	// Another website can't open a connection.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, answer, err := websocket.Dial(ctx, strings.Replace(f.url, "http", "ws", 1)+"/ws/"+room["code"], &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://evil.example"}}})
	if err == nil || answer.StatusCode != 403 {
		t.Error("another website gets in")
	}
}

func TestClearingUp(t *testing.T) {
	f := newFair(t, t.TempDir(), "")
	_, short := f.post("/api/rooms", visit{Name: "Ana"})
	_, long := f.post("/api/rooms", visit{Name: "Ana"})
	r := f.hub.find(long["code"])
	r.mu.Lock()
	r.game("santa").(*Santa).Wishes["x"] = []Wish{{"Socks", ""}}
	r.mu.Unlock()
	f.hub.saveAll()
	f.hub.clear(now() + 6*day)
	want(t, "rooms after 6 days", f.hub.count(), 2)
	f.hub.clear(now() + 8*day)
	want(t, "rooms after 8 days", f.hub.count(), 1)
	want(t, "the wish lists are still there", f.hub.find(short["code"]) == nil && f.hub.find(long["code"]) != nil, true)
	f.hub.clear(now() + 91*day)
	want(t, "rooms after 91 days", f.hub.count(), 0)
	left, _ := os.ReadDir(f.hub.dir)
	want(t, "files", len(left), 0)
}

func TestFiles(t *testing.T) {
	f := newFair(t, t.TempDir(), "")
	get := func(path string) (*http.Response, string) {
		answer, err := http.Get(f.url + path)
		if err != nil {
			t.Fatal(err)
		}
		defer answer.Body.Close()
		var b bytes.Buffer
		b.ReadFrom(answer.Body)
		return answer, b.String()
	}
	answer, text := get("/r/BCDFG")
	if !strings.Contains(text, f.url) || strings.Contains(text, "{{") {
		t.Error("the page has no address")
	}
	if policy := answer.Header.Get("Content-Security-Policy"); !strings.Contains(policy, "default-src 'none'") || strings.Contains(policy, "unsafe") {
		t.Error("weak policy: ", policy)
	}
	answer, _ = get("/img/a/fox.webp")
	want(t, "picture", answer.Header.Get("Content-Type"), "image/webp")
	answer, _ = get("/img/a/nobody.webp")
	want(t, "no picture", answer.StatusCode, 404)
	for _, path := range []string{"/guide", "/guide/word-spies"} {
		answer, text = get(path)
		want(t, path, answer.StatusCode == 200 && strings.Contains(text, `id="app"`), true)
	}
	_, room := f.post("/api/rooms", visit{Name: "Ana"})
	_, text = get("/api/rooms/" + room["code"] + "/qr.svg")
	want(t, "QR code", strings.HasPrefix(text, "<svg"), true)
}

func TestVisitor(t *testing.T) {
	both := httptest.NewRequest("GET", "/", nil) // Comes from 192.0.2.1.
	both.Header.Set("X-Forwarded-For", "1.1.1.1, 2.2.2.2")
	both.Header.Set("CF-Connecting-IP", "3.3.3.3")
	home := httptest.NewRequest("GET", "/", nil)
	home.Header.Set("X-Forwarded-For", "2.2.2.2")
	for _, c := range []struct{ proxy, both, home string }{
		{"", "192.0.2.1", "192.0.2.1"}, {"forwarded", "2.2.2.2", "2.2.2.2"}, {"cloudflare", "3.3.3.3", "192.0.2.1"}, {"lazydroidhost", "3.3.3.3", "2.2.2.2"},
	} {
		s := &site{proxy: c.proxy}
		want(t, c.proxy+" with both headers", s.visitor(both), c.both)
		want(t, c.proxy+" at home", s.visitor(home), c.home)
	}
}

func TestNetwork(t *testing.T) {
	for address, wanted := range map[string]string{
		"2001:db8:1:2:3:4:5:6": "2001:db8:1:2::/64", "2001:db8:1:2:ffff::1": "2001:db8:1:2::/64", "::ffff:192.0.2.1": "192.0.2.1",
		"192.0.2.1": "192.0.2.1", "fd00::5": "fd00::5", "fe80::1%en0": "fe80::1%en0", "::1": "::1", "what?": "what?",
	} {
		want(t, address, network(address), wanted)
	}
}
