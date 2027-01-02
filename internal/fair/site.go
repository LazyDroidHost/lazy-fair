package fair

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/netip"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"rsc.io/qr"
)

type site struct {
	hub          *hub
	hostPassword string
	proxy        string // Who may say where visitors come from.
	files        map[string]file
	avatars      map[string]bool

	opened limiter // Rooms that one address has opened.
	wrong  limiter // Wrong codes and passwords from one address.
	hosts  limiter // Wrong passwords for hosts from one address. On its own, so that wrong codes never keep a host out.
	tries  limiter // Wrong passwords for one room, from wherever.
}

type file struct {
	data       []byte
	kind, etag string
}

func newSite(h *hub, files fs.FS, hostPassword, proxy string) *site {
	s := &site{
		hub: h, hostPassword: hostPassword, proxy: proxy, files: map[string]file{}, avatars: map[string]bool{},
		opened: limiter{most: 20, per: time.Hour}, wrong: limiter{most: 30, per: 10 * time.Minute}, hosts: limiter{most: 30, per: 10 * time.Minute}, tries: limiter{most: 100, per: 10 * time.Minute},
	}
	kinds := map[string]string{".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8", ".html": "text/html; charset=utf-8", ".webp": "image/webp", ".woff2": "font/woff2", ".svg": "image/svg+xml", ".png": "image/png", ".txt": "text/plain; charset=utf-8"}
	err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		if kinds[path.Ext(name)] == "" {
			return nil // For example .DS_Store.
		}
		s.files["/"+name] = file{data, kinds[path.Ext(name)], fmt.Sprintf(`"%x"`, sha256.Sum256(data))[:18] + `"`}
		if folder, avatar := path.Split(name); folder == "img/a/" {
			s.avatars[strings.TrimSuffix(avatar, ".webp")] = true
		}
		return nil
	})
	if err != nil {
		log.Fatal(err) // They are a part of the program.
	}
	return s
}

func (s *site) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "ok") })
	mux.HandleFunc("GET /{$}", s.page)
	mux.HandleFunc("GET /r/{code}", s.page)
	mux.HandleFunc("GET /guide", s.page)
	mux.HandleFunc("GET /guide/{game}", s.page)
	mux.HandleFunc("GET /", s.file)
	mux.HandleFunc("GET /api/about", func(w http.ResponseWriter, r *http.Request) {
		answer(w, map[string]any{"hostPassword": s.hostPassword != "", "version": version})
	})
	mux.HandleFunc("POST /api/rooms", s.openRoom)
	mux.HandleFunc("GET /api/rooms/{code}", s.aboutRoom)
	mux.HandleFunc("POST /api/rooms/{code}/join", s.joinRoom)
	mux.HandleFunc("GET /api/rooms/{code}/qr.svg", s.qr)
	mux.HandleFunc("GET /ws/{code}", s.live)
	own := http.NewCrossOriginProtection().Handler(mux) // Other websites can't open or join rooms with the browser of a visitor.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		head := w.Header()
		head.Set("X-Content-Type-Options", "nosniff")
		head.Set("Referrer-Policy", "no-referrer") // The address of a page has the code of its room.
		head.Set("X-Frame-Options", "DENY")
		head.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if !strings.HasPrefix(r.URL.Path, "/img/") { // Chats may show the picture of a link.
			head.Set("Cross-Origin-Resource-Policy", "same-origin")
		}
		sockets := ""
		if name := hostName(r); name != "" {
			sockets = " ws://" + name + " wss://" + name // Older iPhones don't count these as 'self'.
		}
		head.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'"+sockets+"; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		own.ServeHTTP(w, r)
	})
}

var hostShape = regexp.MustCompile(`^(\[[0-9A-Fa-f:]+\]|[0-9A-Za-z.-]+)(:[0-9]{1,5})?$`)

func hostName(r *http.Request) string {
	if hostShape.MatchString(r.Host) {
		return r.Host
	}
	return ""
}

// origin is the address that the visitor has opened. Anybody can send the header, but it only changes the answer to themselves, and no
// answer with it is ever cached. So it also counts without TRUST_PROXY: otherwise, QR codes behind such a proxy would lead to http.
func origin(r *http.Request) string {
	scheme := "http"
	if r.Header.Get("X-Forwarded-Proto") == "https" || r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + hostName(r)
}

// page is the same for all rooms. Only the picture for chats needs a full address.
func (s *site) page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(bytes.ReplaceAll(s.files["/index.html"].data, []byte("{{origin}}"), []byte(origin(r))))
}

func (s *site) file(w http.ResponseWriter, r *http.Request) {
	f, found := s.files[r.URL.Path]
	if !found && path.Ext(r.URL.Path) != "" {
		http.NotFound(w, r)
		return
	}
	if !found || r.URL.Path == "/index.html" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	w.Header().Set("Content-Type", f.kind)
	w.Header().Set("ETag", f.etag)
	if strings.HasPrefix(r.URL.Path, "/img/") || strings.HasPrefix(r.URL.Path, "/font/") {
		w.Header().Set("Cache-Control", "public, max-age=604800")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(f.data))
}

type visit struct{ Name, Avatar, Password, HostPassword string }

// arrival reads the form that opens or joins a room.
func (s *site) arrival(w http.ResponseWriter, r *http.Request) (v visit, err error) {
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&v) != nil {
		return v, oops("That didn't work. Please try again.")
	}
	if v.Name, err = cleanName(v.Name); err != nil {
		return v, err
	}
	if !s.avatars[v.Avatar] {
		v.Avatar = "fox"
	}
	if len(v.Password) > 200 {
		return v, oops("That password is too long.")
	}
	return v, nil
}

var tooMany = oops("That was a lot of tries. Please wait a few minutes.")

func (s *site) openRoom(w http.ResponseWriter, r *http.Request) {
	v, err := s.arrival(w, r)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	ip := s.visitor(r)
	if !s.hosts.ok(ip) || !s.opened.ok(ip) {
		fail(w, http.StatusTooManyRequests, tooMany)
		return
	}
	if s.hostPassword != "" && !same(fingerprint(s.hostPassword), fingerprint(v.HostPassword)) {
		s.hosts.add(ip)
		fail(w, http.StatusForbidden, oops("That isn't the password for hosts."))
		return
	}
	s.opened.add(ip)
	room, token, err := s.hub.open(v.Name, v.Avatar, v.Password)
	if err != nil {
		fail(w, http.StatusServiceUnavailable, err)
		return
	}
	answer(w, map[string]string{"code": room.Code, "token": token})
}

// room finds the one in the address. Whoever only guesses codes has to stop soon.
func (s *site) room(w http.ResponseWriter, r *http.Request) *Room {
	ip := s.visitor(r)
	if !s.wrong.ok(ip) {
		fail(w, http.StatusTooManyRequests, tooMany)
		return nil
	}
	room := s.hub.find(r.PathValue("code"))
	if room == nil {
		s.wrong.add(ip)
		fail(w, http.StatusNotFound, oops("There is no room with this code. Is it still open?"))
	}
	return room
}

func (s *site) aboutRoom(w http.ResponseWriter, r *http.Request) {
	room := s.room(w, r)
	if room == nil {
		return
	}
	answer(w, room.about())
}

// about is what somebody gets to see before they join.
func (room *Room) about() map[string]any {
	room.mu.Lock()
	defer room.mu.Unlock()
	host := room.host()
	taken := []string{} // So that newcomers get an animal that nobody has yet.
	for _, m := range room.Members {
		taken = append(taken, m.Avatar)
	}
	return map[string]any{"taken": taken, "code": room.Code, "password": room.Password != "", "host": host.Name, "avatar": host.Avatar, "people": len(room.Members)}
}

func (s *site) joinRoom(w http.ResponseWriter, r *http.Request) {
	room := s.room(w, r)
	if room == nil {
		return
	}
	v, err := s.arrival(w, r)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	if room.Password != "" { // It never changes, so this needs no lock.
		switch err := s.knock(room, s.visitor(r), v.Password); err {
		case nil:
		case tooMany:
			fail(w, http.StatusTooManyRequests, err)
			return
		default:
			fail(w, http.StatusForbidden, err)
			return
		}
	}
	token, err := room.join(v.Name, v.Avatar)
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	answer(w, map[string]string{"code": room.Code, "token": token})
}

// knock checks the password of a room. It looks at the limits when it's their turn, not when they come: otherwise, somebody
// could send a thousand passwords at once, and all of them would count as the first one.
func (s *site) knock(room *Room, ip, password string) error {
	scrambling.Lock()
	defer scrambling.Unlock()
	if !s.tries.ok(room.Code) || !s.wrong.ok(ip) {
		return tooMany
	}
	if !same(room.Password, derive(password, room.Salt)) {
		s.wrong.add(ip)
		s.tries.add(room.Code)
		return oops("That isn't the password of this room.")
	}
	return nil
}

func (s *site) qr(w http.ResponseWriter, r *http.Request) {
	room := s.room(w, r)
	if room == nil {
		return
	}
	code, err := qr.Encode(origin(r)+"/r/"+room.Code, qr.M)
	if err != nil {
		http.Error(w, "No QR code for this address.", http.StatusInternalServerError)
		return
	}
	const quiet = 3
	size := code.Size + 2*quiet
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><path fill="#fff" d="M0 0h%dv%dH0z"/><path fill="#33184a" d="`, size, size, size, size)
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x+quiet, y+quiet)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(b.String()))
}

// visitor is the address of whoever asks. Anybody can send the headers for it, so they only count if a proxy that
// replaces them is in front. Otherwise, a new made-up address for each try would go around the limits.
func (s *site) visitor(r *http.Request) string { return network(s.address(r)) }

// network is what the limits count. With IPv6, each home and each phone gets so many addresses that it could take a new one for each
// try. They all start with the same half. At home, in the same Wi-Fi, those of different people can start the same, so they stay whole.
func network(address string) string {
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return address
	}
	if ip = ip.Unmap(); ip.Is4() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return ip.String()
	}
	half, _ := ip.WithZone("").Prefix(64)
	return half.String()
}

func (s *site) address(r *http.Request) string {
	if s.proxy == "cloudflare" || s.proxy == "lazydroidhost" {
		if ip := r.Header.Get("CF-Connecting-IP"); ip != "" {
			return ip
		}
	}
	if s.proxy == "forwarded" || s.proxy == "lazydroidhost" {
		// Visitors can send some of their own. Only the last one is from the proxy.
		all := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if ip := strings.TrimSpace(all[len(all)-1]); ip != "" {
			return ip
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// limiter counts what somebody does in a span of time.
type limiter struct {
	most int
	per  time.Duration

	mu    sync.Mutex
	since time.Time
	seen  map[string]int
}

func (l *limiter) fresh() {
	if l.seen == nil || time.Since(l.since) > l.per {
		l.seen, l.since = map[string]int{}, time.Now()
	}
}

func (l *limiter) ok(who string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fresh()
	return l.seen[who] < l.most
}

func (l *limiter) add(who string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fresh()
	l.seen[who]++
}

func answer(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, status int, err error) {
	text := "Something went wrong."
	var mine oops
	if errors.As(err, &mine) {
		text = string(mine)
	} else {
		log.Print(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": text})
}
