package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	maxRooms = 500
	day      = int64(24 * time.Hour / time.Millisecond)
	// A room goes away when nobody has used it for this long. Wish lists are needed for weeks.
	keepRoom  = 7 * day
	keepSanta = 90 * day
)

// No vowels, so no words by accident, and nothing that looks like something else.
const codeLetters = "BCDFGHJKLMNPQRSTVWXZ"

var codeShape = regexp.MustCompile("^[" + codeLetters + "]{5}$")

// hub has all rooms. They are in memory, and each is saved as a JSON file shortly after it changes.
type hub struct {
	dir       string
	maxPeople int

	mu    sync.Mutex
	rooms map[string]*Room

	disk sync.Mutex // One write or delete at a time. Take it before the lock of a room.

	pages sync.WaitGroup // The live connections. The tests wait for their end.
}

func openHub(dir string) (*hub, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	h := &hub{dir: dir, maxPeople: 100, rooms: map[string]*Room{}}
	// The program was stopped while it wrote these. The file from before is still there.
	halves, _ := filepath.Glob(filepath.Join(dir, "*.json.new"))
	for _, half := range halves {
		os.Remove(half)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		r := &Room{}
		if err := json.Unmarshal(data, r); err != nil || r.Code+".json" != filepath.Base(file) || !codeShape.MatchString(r.Code) || !r.sound() {
			log.Print("Can't read the room ", filepath.Base(file), ", so it is put aside: ", err)
			os.Rename(file, file+".bad")
			continue
		}
		r.hub = h
		r.conns = map[*conn]bool{}
		h.rooms[r.Code] = r
		r.mu.Lock()
		r.schedule()
		r.mu.Unlock()
	}
	return h, nil
}

func (h *hub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.rooms)
}

func (h *hub) all() []*Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	rooms := make([]*Room, 0, len(h.rooms))
	for _, r := range h.rooms {
		rooms = append(rooms, r)
	}
	return rooms
}

func (h *hub) find(code string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.rooms[strings.ToUpper(code)]
}

// open makes a new room with its host in it.
func (h *hub) open(name, avatar, password string) (*Room, string, error) {
	r := &Room{hub: h, conns: map[*conn]bool{}, Created: now(), Active: now()}
	if password != "" {
		r.Salt = secret()
		r.Password = scramble(password, r.Salt)
	}
	token, _ := r.add(name, avatar, true)
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.rooms) >= maxRooms {
		return nil, "", oops("The fairground is full right now. Please try again later.")
	}
	for r.Code == "" || h.rooms[r.Code] != nil {
		code := make([]byte, 5)
		for i := range code {
			code[i] = codeLetters[dice.IntN(len(codeLetters))]
		}
		r.Code = string(code)
	}
	r.unsaved = true
	h.rooms[r.Code] = r
	return r, token, nil
}

// drop deletes a room that is closed already.
func (h *hub) drop(r *Room) {
	h.mu.Lock()
	delete(h.rooms, r.Code)
	h.mu.Unlock()
	h.disk.Lock()
	defer h.disk.Unlock()
	if err := os.Remove(h.file(r)); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Print("Can't delete a room: ", err)
	}
}

func (h *hub) file(r *Room) string { return filepath.Join(h.dir, r.Code+".json") }

func (h *hub) save(r *Room) error {
	h.disk.Lock()
	defer h.disk.Unlock()
	r.mu.Lock()
	if !r.unsaved || r.closed {
		r.mu.Unlock()
		return nil
	}
	data, err := json.Marshal(r)
	r.unsaved, r.quicker = false, false
	r.mu.Unlock()
	if err == nil {
		err = write(h.file(r), data)
	}
	if err != nil {
		r.mu.Lock()
		r.unsaved = true // So it tries again.
		r.mu.Unlock()
		return fmt.Errorf("can't save the room: %w", err)
	}
	return nil
}

// write replaces a file as a whole, so a phone that turns off in between never leaves half of one.
func write(file string, data []byte) error {
	f, err := os.OpenFile(file+".new", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closing := f.Close(); err == nil {
		err = closing
	}
	if err != nil {
		return err
	}
	return os.Rename(file+".new", file)
}

func (h *hub) saveAll() {
	for _, r := range h.all() {
		if err := h.save(r); err != nil {
			log.Print(err)
		}
	}
}

// run saves what changes, and clears away what nobody uses anymore.
func (h *hub) run(ctx context.Context) {
	saving, clearing := time.NewTicker(2*time.Second), time.NewTicker(10*time.Minute)
	defer saving.Stop()
	defer clearing.Stop()
	for {
		select {
		case <-saving.C:
			h.saveAll()
		case <-clearing.C:
			h.clear(now())
		case <-ctx.Done():
			return
		}
	}
}

func (h *hub) clear(at int64) {
	// Rooms that were put aside also have names and wishes in them, so they don't stay longer than any other room.
	aside, _ := filepath.Glob(filepath.Join(h.dir, "*.bad"))
	for _, file := range aside {
		if info, err := os.Stat(file); err == nil && at-info.ModTime().UnixMilli() > keepSanta {
			os.Remove(file)
		}
	}
	for _, r := range h.all() {
		r.mu.Lock()
		if len(r.conns) > 0 {
			r.Active, r.unsaved = at, true
		}
		keep := keepRoom
		if r.Santa != nil && len(r.Santa.Wishes) > 0 {
			keep = keepSanta
		}
		old := at-r.Active > keep && !r.closed
		if old {
			r.close()
		}
		r.mu.Unlock()
		if old {
			h.drop(r)
		}
	}
}

func (h *hub) stop() {
	for _, r := range h.all() {
		r.mu.Lock()
		r.unsaved = r.unsaved || r.quicker
		for c := range r.conns {
			c.cancel()
		}
		r.mu.Unlock()
	}
	h.saveAll()
}
