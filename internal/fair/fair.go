// Package fair is the whole funfair: the rooms, their games, and the website for them.
//
// It's one package on purpose. A game works on its room, and the room asks its games, so a border between them would only be in the way.
package fair

import (
	"context"
	"io/fs"
	"net/http"
	"time"
)

// Options are what the program around it decides.
type Options struct {
	Rooms        string // The folder where they are saved.
	MaxPeople    int    // In one room, without the host.
	Files        fs.FS  // The pages.
	HostPassword string // Only who knows it can open a room. Empty for everybody.
	Proxy        string // Who may say where visitors come from: forwarded, cloudflare, lazydroidhost, or nobody.
	Version      string
}

// Fair has all rooms, and the website with them.
type Fair struct {
	hub  *hub
	site *site
}

var version = "dev"

// Open reads the rooms from before.
func Open(o Options) (*Fair, error) {
	version = o.Version
	h, err := openHub(o.Rooms)
	if err != nil {
		return nil, err
	}
	h.maxPeople = o.MaxPeople
	return &Fair{h, newSite(h, o.Files, o.HostPassword, o.Proxy)}, nil
}

// Count is how many rooms there are.
func (f *Fair) Count() int { return f.hub.count() }

// Run saves what changes, and clears away what nobody uses anymore, until it has to stop.
func (f *Fair) Run(ctx context.Context) { f.hub.run(ctx) }

// Stop says goodbye to all pages, and saves all rooms.
func (f *Fair) Stop() { f.hub.stop() }

// Server is the website at this address.
func (f *Fair) Server(address string) *http.Server { return newServer(address, f.site.handler()) }

// newServer ends requests that only drip in or out. The live connections aren't requests anymore, so the limits don't count for them.
func newServer(address string, handler http.Handler) *http.Server {
	return &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute}
}
