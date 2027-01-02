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

	"github.com/LazyDroidHost/lazy-fair/internal/fair"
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
	files, _ := fs.Sub(web, "web")
	all, err := fair.Open(fair.Options{
		Rooms:        filepath.Join(env("LDH_DATA", env("DATA_DIR", ".")), "rooms"),
		MaxPeople:    number("MAX_PEOPLE", 100, 2, 500),
		Files:        files,
		HostPassword: os.Getenv("HOST_PASSWORD"),
		Proxy:        proxy,
		Version:      version,
	})
	if err != nil {
		log.Fatal("Can't open the rooms: ", err)
	}

	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	// Only this device can reach it, unless HOST says otherwise. On a phone, LazyDroidHost hands on the visitors.
	server := all.Server(env("HOST", "127.0.0.1") + ":" + env("PORT", "8080"))
	done := make(chan struct{})
	go func() {
		defer close(done)
		all.Run(stop) // Until it has to stop.
		soon, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		server.Shutdown(soon)
		all.Stop()
	}()
	log.Print("LazyFair ", version, " with ", all.Count(), " rooms, listening on ", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-done
	log.Print("Stopped. All rooms are saved.")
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
