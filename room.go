package main

import (
	"crypto/pbkdf2"
	crand "crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// oops is a mistake that the visitor gets to read.
type oops string

func (o oops) Error() string { return string(o) }

// now is the time in milliseconds. The tests change it.
var now = func() int64 { return time.Now().UnixMilli() }

// Member is somebody in a room: the host, or a player.
type Member struct {
	ID     string
	Name   string
	Avatar string
	Token  string // Only its fingerprint.
	Host   bool   `json:",omitempty"`
	Out    bool   `json:",omitempty"` // Sits out: isn't in draws.
}

// Room is one group of people and the games they play. Each game keeps what happened while the others are played.
type Room struct {
	Code      string
	Salt      string `json:",omitempty"`
	Password  string `json:",omitempty"`
	Created   int64
	Active    int64
	Game      string
	HostPlays bool
	Members   []*Member

	Rps     *Rps     `json:",omitempty"`
	Buzzer  *Buzzer  `json:",omitempty"`
	Wheel   *Wheel   `json:",omitempty"`
	Groups  *Groups  `json:",omitempty"`
	Order   *Order   `json:",omitempty"`
	Closest *Closest `json:",omitempty"`
	Quiz    *Quiz    `json:",omitempty"`
	Santa   *Santa   `json:",omitempty"`

	hub     *hub
	mu      sync.Mutex
	conns   map[*conn]bool
	timer   *time.Timer
	unsaved bool
	closed  bool
}

// Action is what somebody does. Each one only uses some of the fields.
type Action struct {
	Do        string
	Game      string
	ID        string
	IDs       []string
	Text      string
	Value     string
	N         int
	Seconds   int
	Round     int // The round that the person saw, so a late tap never counts for the next one.
	On        bool
	Questions []Question
	Wishes    []Wish

	at int64 // When it happened, without the way to the phone.
}

// Game is one of the booths.
type Game interface {
	act(r *Room, m *Member, a Action) error
	view(r *Room, m *Member) any // What this member may see.
	left(r *Room, id string)
	next() int64 // When something happens by itself, or 0.
	wake(r *Room, at int64)
}

func (r *Room) game(name string) Game {
	switch name {
	case "rps":
		if r.Rps == nil {
			r.Rps = &Rps{Phase: "setup", Target: 2, Seconds: 3}
		}
		return r.Rps
	case "buzzer":
		if r.Buzzer == nil {
			r.Buzzer = &Buzzer{Phase: "wait", Points: 1, Wait: 3, Scores: map[string]int{}}
		}
		return r.Buzzer
	case "wheel":
		if r.Wheel == nil {
			r.Wheel = &Wheel{}
		}
		return r.Wheel
	case "groups":
		if r.Groups == nil {
			r.Groups = &Groups{Size: 2}
		}
		return r.Groups
	case "order":
		if r.Order == nil {
			r.Order = &Order{}
		}
		return r.Order
	case "closest":
		if r.Closest == nil {
			r.Closest = &Closest{Phase: "setup", Decimals: 2, Seconds: 30}
		}
		return r.Closest
	case "quiz":
		if r.Quiz == nil {
			r.Quiz = &Quiz{Phase: "setup"}
		}
		return r.Quiz
	case "santa":
		if r.Santa == nil {
			r.Santa = &Santa{Wishes: map[string][]Wish{}, Pairs: map[string]string{}}
		}
		return r.Santa
	}
	return nil
}

// started are the games that somebody has opened.
func (r *Room) started() []Game {
	var games []Game
	if r.Rps != nil {
		games = append(games, r.Rps)
	}
	if r.Buzzer != nil {
		games = append(games, r.Buzzer)
	}
	if r.Wheel != nil {
		games = append(games, r.Wheel)
	}
	if r.Groups != nil {
		games = append(games, r.Groups)
	}
	if r.Order != nil {
		games = append(games, r.Order)
	}
	if r.Closest != nil {
		games = append(games, r.Closest)
	}
	if r.Quiz != nil {
		games = append(games, r.Quiz)
	}
	if r.Santa != nil {
		games = append(games, r.Santa)
	}
	return games
}

func (r *Room) member(id string) *Member {
	for _, m := range r.Members {
		if m.ID == id {
			return m
		}
	}
	return nil
}

func (r *Room) online(m *Member) bool {
	for c := range r.conns {
		if c.member == m {
			return true
		}
	}
	return false
}

// guests is everybody but the host.
func (r *Room) guests() []*Member {
	return slices.DeleteFunc(slices.Clone(r.Members), func(m *Member) bool { return m.Host })
}

// inDraws says if somebody takes part when names are drawn.
func (r *Room) inDraws(m *Member) bool { return !m.Out && (!m.Host || r.HostPlays) }

func (r *Room) drawable() []string {
	ids := []string{}
	for _, m := range r.Members {
		if r.inDraws(m) {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

func (r *Room) host() *Member {
	for _, m := range r.Members {
		if m.Host {
			return m
		}
	}
	return nil
}

func secret() string {
	b := make([]byte, 20)
	crand.Read(b)
	return hex.EncodeToString(b)
}

func fingerprint(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// Old phones are slow at this, so only one at a time.
var scrambling sync.Mutex

func scramble(password, salt string) string {
	scrambling.Lock()
	defer scrambling.Unlock()
	key, err := pbkdf2.Key(sha256.New, password, []byte(salt), 30_000, 32)
	if err != nil {
		panic(err) // Only for wrong numbers above.
	}
	return hex.EncodeToString(key)
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// tidy takes out what can't be seen, makes one space of many, and cuts what is too long.
func tidy(text string, longest int) string {
	text = strings.Map(func(c rune) rune {
		if unicode.IsSpace(c) {
			return ' '
		}
		if c == '\u200d' { // It holds emoji such as families together.
			return c
		}
		if unicode.In(c, unicode.Cc, unicode.Cf, unicode.Co) || c == unicode.ReplacementChar {
			return -1
		}
		return c
	}, text)
	letters := []rune(strings.Join(strings.Fields(text), " "))
	if len(letters) > longest {
		letters = letters[:longest]
	}
	return strings.TrimSpace(string(letters))
}

func cleanName(name string) (string, error) {
	name = tidy(name, 20)
	if strings.Trim(name, "\u200d ") == "" {
		return "", oops("Please type a name.")
	}
	return name, nil
}

func (r *Room) add(name, avatar string, host bool) (token string, err error) {
	for _, m := range r.Members {
		if strings.EqualFold(m.Name, name) {
			return "", oops(fmt.Sprintf("Somebody here is called %s already. Please add a letter or a nickname.", m.Name))
		}
	}
	token = secret()
	r.Members = append(r.Members, &Member{ID: secret()[:10], Name: name, Avatar: avatar, Token: fingerprint(token), Host: host})
	return token, nil
}

// join lets a guest in. The password has been checked already.
func (r *Room) join(name, avatar string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return "", oops("This room is closed.")
	}
	if len(r.Members) > r.hub.maxPeople {
		return "", oops("This room is full.")
	}
	token, err := r.add(name, avatar, false)
	if err == nil {
		r.changed()
	}
	return token, err
}

func (r *Room) remove(id string, why string) {
	r.Members = slices.DeleteFunc(r.Members, func(m *Member) bool { return m.ID == id })
	for _, g := range r.started() {
		g.left(r, id)
	}
	for c := range r.conns {
		if c.member.ID == id {
			c.bye(why)
		}
	}
}

// close says goodbye to everybody. Whoever calls it also drops the room from the hub.
func (r *Room) close() {
	r.closed = true
	if r.timer != nil {
		r.timer.Stop()
	}
	for c := range r.conns {
		c.bye("closed")
	}
}

func (r *Room) act(m *Member, a Action) error {
	if r.closed || r.member(m.ID) != m {
		return nil
	}
	switch a.Do {
	case "leave":
		if m.Host {
			return oops("You're the host. Close the room instead.")
		}
		r.remove(m.ID, "left")
	case "goto", "hostPlays", "out", "kick", "closeRoom": // No game may use these names: it would never hear of them.
		if !m.Host {
			return oops("Only the host can do that.")
		}
		switch a.Do {
		case "goto":
			if a.Game != "" && r.game(a.Game) == nil {
				return oops("There is no such game.")
			}
			r.Game = a.Game
		case "hostPlays":
			r.HostPlays = a.On
		case "out":
			if other := r.member(a.ID); other != nil {
				other.Out = a.On
			}
		case "kick":
			if other := r.member(a.ID); other != nil && !other.Host {
				r.remove(other.ID, "kicked")
			}
		case "closeRoom":
			r.close()
			go r.hub.drop(r)
			return nil
		}
	default:
		if a.Game == "" || a.Game != r.Game {
			return nil // The host has moved on.
		}
		if err := r.game(r.Game).act(r, m, a); err != nil {
			return err
		}
	}
	r.changed()
	return nil
}

// changed tells all open pages, and saves the room soon.
func (r *Room) changed() {
	r.Active = now()
	r.unsaved = true
	r.schedule()
	r.show()
}

func (r *Room) show() {
	for c := range r.conns {
		c.refresh()
	}
}

// schedule makes sure that the room wakes up when a game has to go on by itself.
func (r *Room) schedule() {
	if r.timer != nil {
		r.timer.Stop()
		r.timer = nil
	}
	var first int64
	for _, g := range r.started() {
		if at := g.next(); at > 0 && (first == 0 || at < first) {
			first = at
		}
	}
	if first > 0 {
		r.timer = time.AfterFunc(time.Duration(max(first-now(), 0)+1)*time.Millisecond, r.wake)
	}
}

func (r *Room) wake() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	at, due := now(), false
	for _, g := range r.started() {
		if when := g.next(); when > 0 && when <= at {
			g.wake(r, at)
			due = true
		}
	}
	if due {
		r.changed()
	} else {
		r.schedule()
	}
}

type person struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
	On     bool   `json:"on"`
	Host   bool   `json:"host"`
	Out    bool   `json:"out"`
}

// state is everything that one member's page shows.
func (r *Room) state(m *Member) []byte {
	on := map[*Member]bool{}
	for c := range r.conns {
		on[c.member] = true
	}
	people := make([]person, len(r.Members))
	for i, p := range r.Members {
		people[i] = person{p.ID, p.Name, p.Avatar, on[p], p.Host, p.Out}
	}
	var view any
	if g := r.game(r.Game); g != nil {
		view = g.view(r, m)
	}
	data, err := json.Marshal(map[string]any{
		"t": "state", "now": now(), "code": r.Code, "password": r.Password != "", "game": r.Game, "hostPlays": r.HostPlays,
		"me": m.ID, "people": people, "view": view,
	})
	if err != nil {
		panic(err) // Nothing in there can fail.
	}
	return data
}
