package fair

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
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
	pause  time.Duration // After what it gets now.
	spent  int64
	doodle seen             // What this page has of the drawing in Doodle Guess,
	race   int              // and in which round of Doodle Race
	sheets map[string]*seen // what of each drawing.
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

// bye also has to arrive at a page that doesn't keep up, or it would stay open. So it takes the place of something else.
func (c *conn) bye(why string) {
	if len(c.out) == cap(c.out) {
		select {
		case <-c.out:
		default:
		}
	}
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
	s.hub.pages.Add(1)
	defer s.hub.pages.Done()
	ws, err := websocket.Accept(w, req, nil) // It refuses pages of other websites.
	if err != nil {
		return
	}
	defer ws.CloseNow()
	ws.SetReadLimit(4 << 10) // Until it has said who it is.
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
	// Only those who aren't in the room count, and have to wait after too many tries. At a party, all guests can have the same address,
	// and one who guesses codes must not keep the others from coming back.
	stranger := func(why string) {
		ip := s.visitor(req)
		if !s.wrong.ok(ip) {
			why = "busy"
		} else {
			s.wrong.add(ip)
		}
		leave(why)
	}
	r := s.hub.find(req.PathValue("code"))
	if r == nil {
		stranger("closed")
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
			stranger("unknown")
		} else {
			leave("busy")
		}
		return
	}
	ws.SetReadLimit(256 << 10)
	r.conns[c] = true
	r.show()
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		delete(r.conns, c)
		r.show()
		r.mu.Unlock()
	}()

	s.hub.pages.Go(func() {
		defer cancel()
		c.write(ctx, ws)
	})
	for {
		_, data, err := ws.Read(ctx)
		if err != nil {
			return
		}
		if !c.handle(data) {
			time.Sleep(50 * time.Millisecond) // What comes too fast also has to wait before it's read.
		}
	}
}

// handle does what a page asks for. It says no if that was too much.
func (c *conn) handle(data []byte) bool {
	// Before the lock, so that a big message doesn't hold up the others.
	var message struct {
		T string
		Action
	}
	broken := json.Unmarshal(data, &message) != nil
	r := c.room
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.survive(func() {
		c.send(map[string]string{"t": "oops", "text": "Something went wrong. Please try again."})
	})
	at := now()
	c.heard = at
	if !broken && message.T == "pong" && c.asked > 0 { // Without a ping, it counts like everything else.
		c.trips = append(c.trips, at-c.asked)
		c.trips = c.trips[max(0, len(c.trips)-6):]
		c.asked = 0
		return true
	}
	if !c.allowed(at) {
		return false
	}
	if broken || message.T == "pong" || r.closed || r.member(c.member.ID) != c.member {
		return true
	}
	if message.T == "boop" {
		for other := range r.conns {
			other.send(map[string]string{"t": "boop", "id": c.member.ID})
		}
		return true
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
	return true
}

// latest is what this page doesn't have yet: the whole state if all is true, and the quick part of the game. Both can be nil.
func (c *conn) latest(all bool) (state, news []byte) {
	state, fresh := c.look(all)
	if fresh != nil {
		news, _ = json.Marshal(fresh) // Nothing in there can fail.
	}
	// The more there is for a page, the longer the next one waits. So nobody can keep a phone that hosts busy with one big drawing.
	c.pause += time.Duration(len(news)) * 4 * time.Microsecond
	return state, news
}

func (c *conn) look(all bool) (state []byte, news any) {
	r := c.room
	r.mu.Lock()
	defer r.mu.Unlock()
	defer r.survive(nil)
	c.pause = time.Duration(len(r.Members)) * time.Millisecond // Each change goes to all of them.
	if r.closed || r.member(c.member.ID) == nil {
		return nil, nil // The goodbye is on its way.
	}
	if all {
		state = r.state(c.member)
	}
	return state, r.news(c)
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
			state, news := c.latest(true)
			if state != nil && !send(state) || news != nil && !send(news) {
				return
			}
			// When a hundred people buzz at once, they don't all need each step in between.
			time.Sleep(25*time.Millisecond + c.pause)
		case <-c.quick:
			if _, news := c.latest(false); news != nil && !send(news) {
				return
			}
			time.Sleep(60*time.Millisecond + c.pause) // Smooth enough, and it doesn't keep a phone that hosts too busy.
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
