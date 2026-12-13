package plex

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakePlex is plex.tv and one server in one.
type fakePlex struct {
	*httptest.Server
	claimed atomic.Bool
	fetched atomic.Int32
	extra   string // another connection's address, listed first
}

func newFake(t *testing.T) *fakePlex {
	f := &fakePlex{}
	mux := http.NewServeMux()
	js := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	mc := func(w http.ResponseWriter, ms ...map[string]any) {
		js(w, map[string]any{"MediaContainer": map[string]any{"size": len(ms), "Metadata": ms}})
	}
	authed := func(r *http.Request) bool {
		return r.Header.Get("X-Plex-Token") == "srvtok" || r.URL.Query().Get("X-Plex-Token") == "srvtok"
	}
	mux.HandleFunc("POST /api/v2/pins", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Plex-Client-Identifier") == "" {
			http.Error(w, "no client", 400)
			return
		}
		js(w, map[string]any{"id": 42, "code": "AB12", "expiresIn": 900})
	})
	mux.HandleFunc("GET /api/v2/pins/42", func(w http.ResponseWriter, r *http.Request) {
		var tok any
		if f.claimed.Load() {
			tok = "usertok"
		}
		js(w, map[string]any{"id": 42, "code": "AB12", "authToken": tok})
	})
	mux.HandleFunc("GET /api/v2/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Plex-Token") != "usertok" {
			w.WriteHeader(401)
			return
		}
		js(w, map[string]any{"username": "julia", "friendlyName": "Julia"})
	})
	mux.HandleFunc("GET /api/v2/resources", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Plex-Token") != "usertok" {
			w.WriteHeader(401)
			return
		}
		conns := []map[string]any{}
		if f.extra != "" {
			conns = append(conns, map[string]any{"uri": f.extra, "local": true})
		}
		conns = append(conns, map[string]any{"uri": f.URL, "local": false})
		js(w, []map[string]any{
			{"name": "Phone", "provides": "client,player", "clientIdentifier": "p"},
			{"name": "Home", "provides": "server", "clientIdentifier": "srv1", "accessToken": "srvtok", "owned": true, "connections": conns},
		})
	})
	mux.HandleFunc("GET /identity", func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) {
			w.WriteHeader(401)
			return
		}
		js(w, map[string]any{})
	})
	mux.HandleFunc("GET /library/sections", func(w http.ResponseWriter, r *http.Request) {
		js(w, map[string]any{"MediaContainer": map[string]any{"Directory": []map[string]any{
			{"key": "1", "type": "movie", "title": "Films"}, {"key": "2", "type": "artist", "title": "Music"}}}})
	})
	mux.HandleFunc("GET /library/sections/2/all", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("type") {
		case typeAlbum:
			mc(w, map[string]any{"ratingKey": "20", "type": "album", "title": "Zed", "parentTitle": "The Band", "year": 2001, "leafCount": 2},
				map[string]any{"ratingKey": "21", "type": "album", "title": "Alpha", "parentTitle": "Abba", "year": 1976, "leafCount": 1})
		case typeArtist:
			mc(w, map[string]any{"ratingKey": "10", "type": "artist", "title": "Abba"})
		}
	})
	track := func(key, title string, n int) map[string]any {
		return map[string]any{"ratingKey": key, "type": "track", "title": title, "grandparentTitle": "The Band", "parentTitle": "Zed",
			"parentRatingKey": "20", "index": n, "parentIndex": 1, "duration": 180000, "parentThumb": "/library/metadata/20/thumb/1",
			"Media": []map[string]any{{"container": "flac", "Part": []map[string]any{{"key": "/library/parts/" + key + "/1/file.flac", "file": "/music/" + title + ".flac", "container": "flac"}}}}}
	}
	mux.HandleFunc("GET /library/metadata/20/children", func(w http.ResponseWriter, r *http.Request) {
		mc(w, track("31", "Two", 2), track("30", "One", 1))
	})
	mux.HandleFunc("GET /library/metadata/30", func(w http.ResponseWriter, r *http.Request) { mc(w, track("30", "One", 1)) })
	mux.HandleFunc("GET /library/parts/30/1/file.flac", func(w http.ResponseWriter, r *http.Request) {
		if !authed(r) || r.URL.Query().Get("download") != "1" {
			w.WriteHeader(401)
			return
		}
		f.fetched.Add(1)
		w.Write([]byte("fLaC-song-bytes"))
	})
	f.Server = httptest.NewServer(mux)
	t.Cleanup(f.Close)
	return f
}

func newLib(t *testing.T, f *fakePlex, dir string) *Library {
	c := &Client{HTTP: f.Client(), TV: f.URL, Clients: f.URL, Device: "Test"}
	l := New(Options{Client: c, Dir: dir, Supported: func(p string) bool {
		return strings.HasSuffix(p, ".flac") || strings.HasSuffix(p, ".mp3")
	}})
	t.Cleanup(l.Close)
	return l
}

// waitFor polls cond until it holds or a few seconds pass.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestSignInConnectAndBrowse(t *testing.T) {
	f := newFake(t)
	dir := t.TempDir()
	l := newLib(t, f, dir)
	if l.Status().State != SignedOut {
		t.Fatalf("state = %v, want signed out", l.Status().State)
	}
	l.SignIn()
	waitFor(t, "a code", func() bool { return l.Status().Pin != nil })
	st := l.Status()
	if st.Pin.Code != "AB12" || !strings.Contains(st.AuthURL, "code=AB12") {
		t.Fatalf("pin = %+v, url %q", st.Pin, st.AuthURL)
	}
	f.claimed.Store(true)
	waitFor(t, "connected", func() bool { return l.Status().State == Ready })
	if st := l.Status(); st.Account != "Julia" || st.Server != "Home" {
		t.Fatalf("status = %+v", st)
	}
	var albums []Album
	waitFor(t, "albums", func() bool {
		var have bool
		albums, have, _ = l.Albums()
		return have
	})
	if len(albums) != 2 || albums[0].Title != "Alpha" || albums[1].Artist != "The Band" {
		t.Fatalf("albums = %+v", albums)
	}
	var tracks []Track
	waitFor(t, "tracks", func() bool {
		var have bool
		tracks, have, _ = l.Tracks("20")
		return have
	})
	if len(tracks) != 2 || tracks[0].Title != "One" || tracks[0].Duration != 3*time.Minute || tracks[0].Container != "flac" {
		t.Fatalf("tracks = %+v", tracks)
	}
	if u := l.Picture(tracks[0].Thumb, 300); !strings.Contains(u, "X-Plex-Token=srvtok") || !strings.Contains(u, "width=300") {
		t.Fatalf("picture = %q", u)
	}

	// The account is kept: a new Library is ready at once from the address
	// kept, offline included.
	l.Close()
	l2 := newLib(t, f, dir)
	if st := l2.Status(); st.State != Ready || st.Server != "Home" {
		t.Fatalf("relaunched status = %+v", st)
	}
	l2.SignOut()
	if l2.SignedIn() {
		t.Fatal("still signed in")
	}
	b, _ := os.ReadFile(filepath.Join(dir, "account.json"))
	if strings.Contains(string(b), "usertok") {
		t.Fatalf("token kept after signing out: %s", b)
	}
}

func TestConnectPrefersHomeThatAnswers(t *testing.T) {
	f := newFake(t)
	c := &Client{HTTP: f.Client(), TV: f.URL, Clients: f.URL, ClientID: "x"}
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer dead.Close()
	srv := Server{Token: "srvtok", Conns: []Conn{{URI: dead.URL, Local: true}, {URI: f.URL}, {URI: "http://relay.invalid", Relay: true}}}
	got, err := c.Connect(context.Background(), srv, "")
	if err != nil || got != f.URL {
		t.Fatalf("Connect = %q, %v; want the address that answers", got, err)
	}
	if _, err := c.Connect(context.Background(), Server{Token: "srvtok", Conns: []Conn{{URI: dead.URL}}}, ""); err != ErrUnreachable {
		t.Fatalf("err = %v, want unreachable", err)
	}
}

func TestFetchKeepsSongs(t *testing.T) {
	f := newFake(t)
	dir := t.TempDir()
	l := newLib(t, f, dir)
	l.SignIn()
	f.claimed.Store(true)
	waitFor(t, "connected", func() bool { return l.Status().State == Ready })
	l.FetchFirst("30")
	var out []Fetched
	waitFor(t, "the song", func() bool {
		out = append(out, l.Outcomes()...)
		return len(out) > 0
	})
	if out[0].Err != nil || !strings.HasSuffix(out[0].Path, "30.flac") {
		t.Fatalf("outcome = %+v", out[0])
	}
	b, _ := os.ReadFile(out[0].Path)
	if string(b) != "fLaC-song-bytes" {
		t.Fatalf("file = %q", b)
	}
	if p, ok := l.File("30"); !ok || p != out[0].Path {
		t.Fatalf("File = %q, %v", p, ok)
	}
	if st, _ := l.FetchState("30"); st != FetchDone {
		t.Fatalf("state = %v", st)
	}
	l.Fetch("30") // kept: not fetched again
	time.Sleep(50 * time.Millisecond)
	if n := f.fetched.Load(); n != 1 {
		t.Fatalf("fetched %d times", n)
	}
	// A new Library finds the songs kept.
	l.Close()
	l2 := newLib(t, f, dir)
	if _, ok := l2.File("30"); !ok {
		t.Fatal("song not found after a relaunch")
	}
}

func TestTrimLetsGoOfOldSongs(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-48 * time.Hour)
	for i, name := range []string{"1.mp3", "2.mp3", "3.mp3"} {
		p := filepath.Join(dir, name)
		os.WriteFile(p, make([]byte, 100), 0o644)
		at := old.Add(time.Duration(i) * time.Hour)
		if name == "3.mp3" {
			at = time.Now()
		}
		os.Chtimes(p, at, at)
	}
	l := &Library{log: nil}
	f := &fetcher{l: l, dir: dir, limit: 200, files: map[string]string{"1": "1.mp3", "2": "2.mp3", "3": "3.mp3"}}
	f.trim()
	if _, err := os.Stat(filepath.Join(dir, "1.mp3")); err == nil {
		t.Fatal("oldest song kept")
	}
	if _, err := os.Stat(filepath.Join(dir, "2.mp3")); err != nil {
		t.Fatal("trimmed past the bound")
	}
	if _, ok := f.files["1"]; ok {
		t.Fatal("trimmed song still listed")
	}
}

func TestTranscodesWhatDoesntPlay(t *testing.T) {
	s := (&Client{}).Session("http://h:32400/", "tok")
	u := s.transcodeURL("30")
	if !strings.HasPrefix(u, "http://h:32400/music/:/transcode/universal/start.mp3?") || !strings.Contains(u, "path=%2Flibrary%2Fmetadata%2F30") {
		t.Fatalf("transcode URL = %q", u)
	}
}
