// LazyFair: a little funfair of party games, made to run on an Android phone with LazyDroidHost.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"time"
)

//go:embed web
var web embed.FS

// version is set by the build. LazyDroidHost says which release it has installed.
var version = "dev"

func main() {
	version = env("LDH_VERSION", version)
	if len(os.Args) > 1 {
		fmt.Println("LazyFair", version) // It has no options, only settings in the environment.
		return
	}
	log.SetFlags(0) // LazyDroidHost writes the time next to each line, and so do containers and systemd.
	proxy := os.Getenv("TRUST_PROXY")
	if os.Getenv("LDH_APP") != "" {
		proxy = "lazydroidhost"
	}
	if !slices.Contains([]string{"", "forwarded", "cloudflare", "lazydroidhost"}, proxy) {
		log.Fatal("TRUST_PROXY has to be forwarded or cloudflare, or stay empty.")
	}
	hub, err := openHub(filepath.Join(env("LDH_DATA", env("DATA_DIR", ".")), "rooms"))
	if err != nil {
		log.Fatal("Can't open the rooms: ", err)
	}
	hub.maxPeople = number("MAX_PEOPLE", 100, 2, 500)
	files, _ := fs.Sub(web, "web")
	site := newSite(hub, files, os.Getenv("HOST_PASSWORD"), proxy)

	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	// Only this device can reach it, unless HOST says otherwise. On a phone, LazyDroidHost hands on the visitors.
	server := newServer(env("HOST", "127.0.0.1")+":"+env("PORT", "8080"), site.handler())
	done := make(chan struct{})
	go func() {
		defer close(done)
		hub.run(stop) // Until it has to stop.
		soon, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		server.Shutdown(soon)
		hub.stop()
	}()
	log.Print("LazyFair ", version, " with ", hub.count(), " rooms, listening on ", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-done
	log.Print("Stopped. All rooms are saved.")
}

// newServer ends requests that only drip in or out. The live connections aren't requests anymore, so the limits don't count for them.
func newServer(address string, handler http.Handler) *http.Server {
	return &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 2 * time.Minute, IdleTimeout: 2 * time.Minute}
}

func env(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return otherwise
}

func number(name string, otherwise, least, most int) int {
	n, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return otherwise
	}
	return min(max(n, least), most)
}
