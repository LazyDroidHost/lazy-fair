package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"runtime/debug"
	"slices"
	"time"

	"github.com/coder/websocket"
)

const (
	pingEvery = 8 * time.Second
	deadAfter = 30 * time.Second
	// The way from a phone to here takes time, and is different for each player. Half of the round trip is taken off, but
	// not more than this, so that nobody gains much by answering the pings late.
	mostDelay = 300
)

// conn is one open page. A member can have several, for example on a phone and on the big screen.
type conn struct {
	room   *Room
	member *Member
	cancel context.CancelFunc

	dirty chan struct{} // There is a new state. Slow pages only get the newest one.
	quick chan struct{} // The quick part of the game has changed.
	out   chan []byte

	// These belong to the lock of the room.
	trips  []int64
	asked  int64
	heard  int64
	budget float64
	spent  int64
	paper  int // Which drawing this page has,
	inked  int // and how many pieces of it.
}

func (c *conn) refresh() {
	select {
	case c.dirty <- struct{}{}:
	default:
	}
}

func (c *conn) hurry() {
	select {
	case c.quick <- struct{}{}:
	default:
	}
}

func (c *conn) send(value any) {
	data, _ := json.Marshal(value)
	select {
	case c.out <- data:
	default: // It doesn't keep up.
	}
}

func (c *conn) bye(why string) {
	c.send(map[string]string{"t": "bye", "why": why})
}

// delay is how long a tap was on its way.
func (c *conn) delay() int64 {
	if len(c.trips) == 0 {
		return 0
	}
	return min(slices.Min(c.trips)/2, mostDelay)
}

// allowed keeps one page from doing too much: 40 things at once, and 15 per second in the long run.
func (c *conn) allowed(at int64) bool {
	c.budget = min(c.budget+float64(at-c.spent)*15/1000, 40)
	c.spent = at
	if c.budget < 1 {
		return false
	}
	c.budget--
	return true
}

func (s *site) live(w http.ResponseWriter, req *http.Request) {
	ws, err := websocket.Accept(w, req, nil) // It refuses pages of other websites.
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(256 << 10)
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()

	leave := func(why string) {
		data, _ := json.Marshal(map[string]string{"t": "bye", "why": why})
		ws.Write(ctx, websocket.MessageText, data)
		ws.Close(websocket.StatusNormalClosure, why)
	}

	// The first message says who it is. In the address, the token would end up in logs.
	hello, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	_, data, err := ws.Read(hello)
	var first struct{ Token string }
	if err != nil || json.Unmarshal(data, &first) != nil {
		return
	}
	ip := s.visitor(req)
	r := s.hub.find(req.PathValue("code"))
	if !s.wrong.ok(ip) {
		leave("busy")
		return
	}
	if r == nil {
		s.wrong.add(ip)
		leave("closed")
		return
	}
	c := &conn{room: r, cancel: cancel, dirty: make(chan struct{}, 1), quick: make(chan struct{}, 1), out: make(chan []byte, 32), budget: 40, heard: now(), spent: now()}
	mark := fingerprint(first.Token)
	r.mu.Lock()
	pages := 0
	for _, m := range r.Members {
		if same(m.Token, mark) {
			c.member = m
		}
	}
	for other := range r.conns {
		if other.member == c.member {
			pages++
		}
	}
	if c.member == nil || r.closed || pages >= 8 {
		member := c.member
		r.mu.Unlock()
		if member == nil {
			s.wrong.add(ip)
			leave("unknown")
		} else {
			leave("busy")
		}
		return
	}
	r.conns[c] = true
	r.show()
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		delete(r.conns, c)
		r.show()
		r.mu.Unlock()
	}()

	go func() {
		defer cancel()
		c.write(ctx, ws)
	}()
	for {
		_, data, err := ws.Read(ctx)
		if err != nil {
			return
		}
		c.handle(data)
	}
}

func (c *conn) handle(data []byte) {
	r := c.room
	r.mu.Lock()
	defer r.mu.Unlock()
	defer func() {
		// A mistake in one game must not end all the others.
		if trouble := recover(); trouble != nil {
			log.Printf("Mistake in the game %q: %v\n%s", r.Game, trouble, debug.Stack())
			c.send(map[string]string{"t": "oops", "text": "Something went wrong. Please try again."})
		}
	}()
	at := now()
	c.heard = at
	var message struct {
		T string
		Action
	}
	if json.Unmarshal(data, &message) != nil {
		return
	}
	if message.T == "pong" {
		if c.asked > 0 {
			c.trips = append(c.trips, at-c.asked)
			c.trips = c.trips[max(0, len(c.trips)-6):]
			c.asked = 0
		}
		return
	}
	if !c.allowed(at) {
		return
	}
	if message.T == "boop" {
		for other := range r.conns {
			other.send(map[string]string{"t": "boop", "id": c.member.ID})
		}
		return
	}
	message.at = at - c.delay()
	if err := r.act(c.member, message.Action); err != nil {
		var mine oops
		if !errors.As(err, &mine) {
			log.Print(err)
			mine = "Something went wrong."
		}
		c.send(map[string]string{"t": "oops", "text": string(mine)})
	}
}

func (c *conn) write(ctx context.Context, ws *websocket.Conn) {
	send := func(data []byte) bool {
		soon, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		return ws.Write(soon, websocket.MessageText, data) == nil
	}
	ping := time.NewTimer(0)
	defer ping.Stop()
	c.refresh()
	for pings := 0; ; {
		select {
		case <-ctx.Done():
			ws.Close(websocket.StatusGoingAway, "restarting")
			return
		case data := <-c.out:
			if !send(data) {
				return
			}
			if last := struct{ T string }{}; json.Unmarshal(data, &last) == nil && last.T == "bye" {
				ws.Close(websocket.StatusNormalClosure, "bye")
				return
			}
		case <-c.dirty:
			c.room.mu.Lock()
			if c.room.closed || c.room.member(c.member.ID) == nil {
				c.room.mu.Unlock()
				continue // The goodbye is on its way.
			}
			data, news := c.room.state(c.member), c.room.news(c)
			c.room.mu.Unlock()
			if !send(data) || news != nil && !send(news) {
				return
			}
			// When a hundred people buzz at once, they don't all need each step in between.
			time.Sleep(25 * time.Millisecond)
		case <-c.quick:
			c.room.mu.Lock()
			var news []byte
			if !c.room.closed && c.room.member(c.member.ID) != nil {
				news = c.room.news(c)
			}
			c.room.mu.Unlock()
			if news != nil && !send(news) {
				return
			}
			time.Sleep(60 * time.Millisecond) // Smooth enough, and it doesn't keep a phone that hosts too busy.
		case <-ping.C:
			c.room.mu.Lock()
			at := now()
			dead := at-c.heard > deadAfter.Milliseconds()
			waiting := c.asked > 0 // The last answer is still on its way. A second ping would mix up the two.
			if !waiting {
				c.asked = at
			}
			c.room.mu.Unlock()
			if dead || !waiting && !send([]byte(`{"t":"ping"}`)) {
				return
			}
			// A few quick ones at the start, to know soon how far away the page is.
			pings++
			if pings < 4 {
				ping.Reset(700 * time.Millisecond)
			} else {
				ping.Reset(pingEvery)
			}
		}
	}
}
