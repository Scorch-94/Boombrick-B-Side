// Package devicesync lets B-Side for PC sync with this Brick over Wi-Fi
// while Settings → Sync with PC is open: it answers the PC's call on UDP
// port 47123 and serves the sync protocol (B-Side-PC's SYNC.md) over HTTP on
// port 47124. The PC does the merging; this only says what the Brick holds
// (its play history, listening time, playlists and songs) and adds what the
// PC sends. A PC pairs once with the code the screen shows; the token it
// gets is kept in the data folder's bside-sync.json. The Brick's id is the
// one B-Side for PC writes to bside-device.json when the card is in the PC,
// so a Brick synced both ways is one device.
package devicesync

import (
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	DiscoverPort = 47123
	Port         = 47124
)

// Config is what a Server needs.
type Config struct {
	DB      *sql.DB
	Music   string // the music folder (/mnt/SDCARD/Music)
	Books   string // the Audiobooks folder (/mnt/SDCARD/Audiobooks); "" leaves places out
	Data    string // B-Side's data folder
	Name    string // shown on the PC: "Brick"
	Kind    string // "brick"
	Changed func() // after a sync changed the history or playlists
}

// Status is what the Sync with PC screen shows.
type Status struct {
	Addr    string   // this Brick's address on the network, "" without Wi-Fi
	Code    string   // the pairing code
	Paired  []string // PCs paired
	Busy    bool     // a PC is syncing
	PC      string   // the PC syncing or last synced
	Last    string   // what the last sync did
	LastAt  time.Time
	Err     string
	Copying bool // the PC is copying songs

	// How the sync goes, as the PC tells it: the step, and how far through
	// it (Total 0: no count). Feed is what was synced, newest first.
	Stage       string
	Done, Total int
	Feed        []string
}

const feedMax = 60

type Server struct {
	cfg  Config
	http *http.Server
	udp  *net.UDPConn

	mu     sync.Mutex
	st     Status
	tokens map[string]string // token → PC name
	seen   time.Time         // the PC's last request
}

type idFile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

type syncFile struct {
	Tokens map[string]string `json:"tokens"`
}

// Start starts serving. Stop it when the screen closes.
func Start(cfg Config) (*Server, error) {
	s := &Server{cfg: cfg, tokens: map[string]string{}}
	if b, err := os.ReadFile(s.file("bside-sync.json")); err == nil {
		var f syncFile
		if json.Unmarshal(b, &f) == nil && f.Tokens != nil {
			s.tokens = f.Tokens
		}
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(10000))
	s.st.Code = fmt.Sprintf("%04d", n.Int64())
	s.st.Addr = ownAddr()
	s.st.Paired = s.pcs()
	l, err := net.Listen("tcp4", fmt.Sprintf(":%d", Port))
	if err != nil {
		return nil, fmt.Errorf("can't open the sync port: %w", err)
	}
	u, err := net.ListenUDP("udp4", &net.UDPAddr{Port: DiscoverPort})
	if err != nil {
		l.Close()
		return nil, fmt.Errorf("can't listen for the PC: %w", err)
	}
	s.udp = u
	s.http = &http.Server{Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
	go s.http.Serve(l)
	go s.answer()
	return s, nil
}

// Stop stops serving.
func (s *Server) Stop() {
	s.udp.Close()
	s.http.Close()
}

// Status is the screen's state now.
func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.st
	st.Feed = append([]string(nil), s.st.Feed...)
	if st.Busy && time.Since(s.seen) > 2*time.Minute {
		st.Busy, st.Stage = false, "" // the PC went away mid-sync
	}
	if st.Addr == "" {
		st.Addr = ownAddr()
		s.st.Addr = st.Addr
	}
	return st
}

// note adds a line to the feed. Call with s.mu held.
func (s *Server) note(line string) {
	s.st.Feed = append([]string{line}, s.st.Feed...)
	if len(s.st.Feed) > feedMax {
		s.st.Feed = s.st.Feed[:feedMax]
	}
}

func (s *Server) noteLocked(line string) {
	s.mu.Lock()
	s.note(line)
	s.mu.Unlock()
}

// songName is how the feed names a song file: its name without the
// extension, and its folder.
func songName(rel string) string {
	base := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
	if dir := path.Dir(rel); dir != "." {
		return base + " · " + path.Base(dir)
	}
	return base
}

func listName(n string) string { return strings.TrimSuffix(n, filepath.Ext(n)) }

func (s *Server) file(name string) string { return filepath.Join(s.cfg.Data, name) }

func (s *Server) pcs() []string {
	var out []string
	for _, n := range s.tokens {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// ownAddr is the address the Brick reaches the network from, or "".
func ownAddr() string {
	c, err := net.Dial("udp4", "192.0.2.1:9") // nothing is sent
	if err != nil {
		return ""
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).IP.String()
}

// id is this Brick's sync id, made the first time.
func (s *Server) id() (idFile, error) {
	var f idFile
	if b, err := os.ReadFile(s.file("bside-device.json")); err == nil && json.Unmarshal(b, &f) == nil && f.ID != "" {
		return f, nil
	}
	b := make([]byte, 8)
	rand.Read(b)
	f = idFile{ID: hex.EncodeToString(b), Name: s.cfg.Name, Kind: s.cfg.Kind}
	out, _ := json.MarshalIndent(f, "", "  ")
	return f, os.WriteFile(s.file("bside-device.json"), out, 0o644)
}

// answer replies to the PC's call with who this is.
func (s *Server) answer() {
	buf := make([]byte, 64)
	for {
		n, from, err := s.udp.ReadFromUDP(buf)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		if string(buf[:n]) != "BSIDE?" {
			continue
		}
		var f idFile
		if b, err := os.ReadFile(s.file("bside-device.json")); err == nil {
			json.Unmarshal(b, &f)
		}
		name := f.Name
		if name == "" {
			name = s.cfg.Name
		}
		out, _ := json.Marshal(map[string]any{"bside": 1, "id": f.ID, "name": name, "kind": s.cfg.Kind, "port": Port})
		s.udp.WriteToUDP(out, from)
	}
}

func (s *Server) routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /pair", s.pair)
	m.HandleFunc("GET /state", s.keyed(s.state))
	m.HandleFunc("POST /apply", s.keyed(s.apply))
	m.HandleFunc("GET /list", s.keyed(s.listGet))
	m.HandleFunc("PUT /list", s.keyed(s.listPut))
	m.HandleFunc("DELETE /list", s.keyed(s.listDel))
	m.HandleFunc("GET /file", s.keyed(s.fileGet))
	m.HandleFunc("DELETE /file", s.keyed(s.fileDel))
	m.HandleFunc("PUT /file", s.keyed(s.filePut))
	m.HandleFunc("GET /songs", s.keyed(s.songs))
	m.HandleFunc("POST /done", s.keyed(s.done))
	m.HandleFunc("POST /progress", s.keyed(s.progress))
	return m
}

func (s *Server) keyed(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		pc, ok := s.tokens[r.Header.Get("X-BSide-Token")]
		if ok {
			s.seen = time.Now()
			if !s.st.Busy && r.URL.Path == "/state" {
				s.st.Busy, s.st.PC, s.st.Err, s.st.Copying = true, pc, "", false
				s.st.Stage, s.st.Done, s.st.Total, s.st.Feed = "Comparing with "+pc, 0, 0, nil
			}
		}
		s.mu.Unlock()
		if !ok {
			http.Error(w, "pair first", http.StatusUnauthorized)
			return
		}
		h(w, r)
	}
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	s.mu.Lock()
	s.st.Err, s.st.Busy = err.Error(), false
	s.mu.Unlock()
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func (s *Server) pair(w http.ResponseWriter, r *http.Request) {
	var in struct{ Code, PC string }
	if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(in.Code)), []byte(s.st.Code)) != 1 {
		http.Error(w, "wrong code", http.StatusForbidden)
		return
	}
	f, err := s.id()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	b := make([]byte, 16)
	rand.Read(b)
	token := hex.EncodeToString(b)
	pc := strings.TrimSpace(in.PC)
	if pc == "" {
		pc = "PC"
	}
	for t, n := range s.tokens {
		if n == pc {
			delete(s.tokens, t) // paired again: the old token goes
		}
	}
	s.tokens[token] = pc
	out, _ := json.MarshalIndent(syncFile{Tokens: s.tokens}, "", "  ")
	if err := os.WriteFile(s.file("bside-sync.json"), out, 0o600); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.st.Paired = s.pcs()
	name := f.Name
	if name == "" {
		name = s.cfg.Name
	}
	json.NewEncoder(w).Encode(map[string]any{"token": token, "id": f.ID, "name": name, "kind": s.cfg.Kind, "port": Port})
}

// The protocol's shapes, as B-Side for PC's side.go has them.
type play struct {
	Key      string `json:"key"`
	Count    int64  `json:"count"`
	Last     int64  `json:"last"`
	Title    string `json:"title,omitempty"`
	Artist   string `json:"artist,omitempty"`
	Album    string `json:"album,omitempty"`
	Duration int64  `json:"duration,omitempty"`
	Path     string `json:"path,omitempty"`
	Spotify  string `json:"spotify,omitempty"`
	Cover    string `json:"cover,omitempty"`
}

type state struct {
	Plays []play            `json:"plays"`
	Days  map[string]int64  `json:"days"`
	Lists map[string]string `json:"lists"`
	Songs []string          `json:"songs"`
	Books map[string]book   `json:"books,omitempty"`
}

type applyReq struct {
	Plays []play           `json:"plays"`
	Days  map[string]int64 `json:"days"`
	Books map[string]book  `json:"books,omitempty"`
}

// book is where the listener is in an audiobook: Book and Part are paths
// inside the Audiobooks folder with "/", keyed by Book in lower case. The
// newer place (Upd, Unix ms) wins.
type book struct {
	Book string `json:"book"`
	Part string `json:"part"`
	Ms   int64  `json:"ms"`
	Fin  bool   `json:"fin,omitempty"`
	Upd  int64  `json:"upd"`
}

// books is every audiobook place in the Audiobooks folder, by lower-case
// Book, with each row's own book path.
func (s *Server) books() (map[string]book, map[string]string) {
	out, own := map[string]book{}, map[string]string{}
	if s.cfg.Books == "" {
		return out, own
	}
	prefix := filepath.ToSlash(s.cfg.Books) + "/"
	rows, err := s.cfg.DB.Query(`SELECT book, part, position, finished, updated FROM audiobooks`)
	if err != nil {
		return out, own
	}
	defer rows.Close()
	for rows.Next() {
		var b book
		var bk, part string
		if rows.Scan(&bk, &part, &b.Ms, &b.Fin, &b.Upd) != nil || !strings.HasPrefix(bk, prefix) {
			continue
		}
		b.Book, b.Part = bk[len(prefix):], strings.TrimPrefix(part, prefix)
		k := strings.ToLower(b.Book)
		out[k], own[k] = b, bk
	}
	return out, own
}

// clock is a place's time into its part, as 1:02:03 or 2:03.
func clock(ms int64) string {
	t := ms / 1000
	if t >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", t/3600, t/60%60, t%60)
	}
	return fmt.Sprintf("%d:%02d", t/60, t%60)
}

// key is a plays row's key: its file inside the music folder, its Spotify
// track, or the row's own.
func (s *Server) key(song, p, spotify string) string {
	prefix := filepath.ToSlash(s.cfg.Music) + "/"
	switch {
	case p != "" && strings.HasPrefix(p, prefix):
		return "f:" + strings.ToLower(p[len(prefix):])
	case p == "" && spotify != "":
		return "s:" + spotify
	}
	return "b:" + song
}

var musicExt = map[string]bool{".mp3": true, ".flac": true, ".opus": true, ".ogg": true, ".m4a": true, ".aac": true, ".wav": true}
var listExt = map[string]bool{".m3u": true, ".m3u8": true, ".csv": true}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	st := state{Days: map[string]int64{}, Lists: map[string]string{}, Plays: []play{}, Songs: []string{}}
	rows, err := s.cfg.DB.Query(`SELECT song, path, spotify, count, last FROM plays`)
	if err != nil {
		s.fail(w, err)
		return
	}
	for rows.Next() {
		var song, p, sp string
		var c, last int64
		if rows.Scan(&song, &p, &sp, &c, &last) == nil {
			st.Plays = append(st.Plays, play{Key: s.key(song, p, sp), Count: c, Last: last})
		}
	}
	rows.Close()
	rows, err = s.cfg.DB.Query(`SELECT day, ms FROM listening`)
	if err != nil {
		s.fail(w, err)
		return
	}
	for rows.Next() {
		var d string
		var ms int64
		if rows.Scan(&d, &ms) == nil {
			st.Days[d] = ms
		}
	}
	rows.Close()
	st.Books, _ = s.books()
	entries, _ := os.ReadDir(filepath.Join(s.cfg.Music, "Playlists"))
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || strings.HasPrefix(n, ".") || !listExt[strings.ToLower(filepath.Ext(n))] {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(s.cfg.Music, "Playlists", n)); err == nil {
			h := sha1.Sum(b)
			st.Lists[n] = hex.EncodeToString(h[:])
		}
	}
	st.Songs = s.songList()
	json.NewEncoder(w).Encode(st)
}

// songList is the song files in the music folder, paths inside it with "/",
// leaving out Playlists and hidden folders.
func (s *Server) songList() []string {
	out := []string{}
	filepath.WalkDir(s.cfg.Music, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(s.cfg.Music, p)
		if e.IsDir() {
			if p != s.cfg.Music && (strings.HasPrefix(e.Name(), ".") || strings.EqualFold(rel, "Playlists")) {
				return fs.SkipDir
			}
			return nil
		}
		if musicExt[strings.ToLower(filepath.Ext(p))] && !strings.HasPrefix(e.Name(), ".") {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

// songs is the PC asking what songs the Brick has and how much room is left,
// to make it match the PC: {songs, free}.
func (s *Server) songs(w http.ResponseWriter, r *http.Request) {
	free := int64(-1)
	var fs syscall.Statfs_t
	if syscall.Statfs(s.cfg.Music, &fs) == nil {
		free = int64(fs.Bavail) * int64(fs.Bsize)
	}
	json.NewEncoder(w).Encode(map[string]any{"songs": s.songList(), "free": free})
}

// putExt is what the PC may copy into the music folder: songs, their lyrics,
// and folder pictures.
var putExt = map[string]bool{".lrc": true, ".jpg": true, ".jpeg": true, ".png": true, ".webp": true}

// filePut is the PC copying one of its songs (or its lyrics or folder
// picture) here, to make the Brick match it. Written beside under a hidden
// name first, so a broken copy never shows as a song.
func (s *Server) filePut(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("p")
	ext := strings.ToLower(path.Ext(rel))
	if !safe(rel) || !(musicExt[ext] || putExt[ext]) || strings.HasPrefix(strings.ToLower(rel), "playlists/") {
		http.Error(w, "bad path", http.StatusBadRequest)
		return
	}
	p := filepath.Join(s.cfg.Music, filepath.FromSlash(rel))
	tmp := filepath.Join(filepath.Dir(p), ".bside-in-"+filepath.Base(p))
	err := func() error {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		f, err := os.Create(tmp)
		if err != nil {
			return err
		}
		if _, err := io.Copy(f, r.Body); err != nil {
			f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		return os.Rename(tmp, p)
	}()
	if err != nil {
		os.Remove(tmp)
		http.Error(w, err.Error(), http.StatusInternalServerError) // the PC counts it; the sync goes on
		return
	}
	if musicExt[ext] {
		s.noteLocked("From the PC: " + songName(rel))
	}
	w.Write([]byte(`{"ok":true}`))
}

func (s *Server) apply(w http.ResponseWriter, r *http.Request) {
	var in applyReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<20)).Decode(&in); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	// Rows by key, as state gave them.
	rows, err := s.cfg.DB.Query(`SELECT song, path, spotify FROM plays`)
	if err != nil {
		s.fail(w, err)
		return
	}
	songOf := map[string]string{}
	for rows.Next() {
		var song, p, sp string
		if rows.Scan(&song, &p, &sp) == nil {
			songOf[s.key(song, p, sp)] = song
		}
	}
	rows.Close()
	have, own := s.books() // read before the transaction holds the database
	tx, err := s.cfg.DB.Begin()
	if err != nil {
		s.fail(w, err)
		return
	}
	defer tx.Rollback()
	music := filepath.ToSlash(s.cfg.Music) + "/"
	var plays int64 // added
	for _, p := range in.Plays {
		if song, ok := songOf[p.Key]; ok {
			if _, err := tx.Exec(`UPDATE plays SET count = count + ?, last = MAX(last, ?) WHERE song = ?`, p.Count, p.Last, song); err != nil {
				s.fail(w, err)
				return
			}
			plays += max(p.Count, 0)
			continue
		}
		if p.Count <= 0 {
			continue
		}
		var song, fp, sp string
		switch {
		case p.Spotify != "":
			song, sp = "spotify:"+p.Spotify, p.Spotify
		case p.Path != "" && safe(p.Path):
			if _, err := os.Stat(filepath.Join(s.cfg.Music, filepath.FromSlash(p.Path))); err != nil {
				continue // not on the card
			}
			song = music + p.Path
			fp = song
		default:
			continue
		}
		if _, err := tx.Exec(`INSERT INTO plays (song, path, spotify, title, artist, album, cover, duration, count, last)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (song) DO UPDATE SET count = count + excluded.count, last = MAX(last, excluded.last)`,
			song, fp, sp, p.Title, p.Artist, p.Album, p.Cover, p.Duration, p.Count, p.Last); err != nil {
			s.fail(w, err)
			return
		}
		plays += p.Count
	}
	for d, ms := range in.Days {
		if _, err := tx.Exec(`INSERT INTO listening (day, ms) VALUES (?, ?) ON CONFLICT (day) DO UPDATE SET ms = ms + excluded.ms`, d, ms); err != nil {
			s.fail(w, err)
			return
		}
	}
	var bookLines []string
	for k, b := range in.Books {
		if s.cfg.Books == "" || !safe(b.Book) || !safe(b.Part) || b.Upd <= have[k].Upd {
			continue
		}
		bk, ok := own[k]
		if !ok {
			bk = filepath.Join(s.cfg.Books, filepath.FromSlash(b.Book))
			if _, err := os.Stat(bk); err != nil {
				continue // not on this Brick
			}
		}
		if _, err := tx.Exec(`INSERT INTO audiobooks (book, part, position, finished, updated) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (book) DO UPDATE SET part = excluded.part, position = excluded.position,
			finished = excluded.finished, updated = excluded.updated`,
			bk, filepath.Join(s.cfg.Books, filepath.FromSlash(b.Part)), b.Ms, b.Fin, b.Upd); err != nil {
			s.fail(w, err)
			return
		}
		name := strings.TrimSuffix(filepath.Base(bk), filepath.Ext(bk))
		if b.Fin {
			bookLines = append(bookLines, "Audiobook finished on the PC: "+name)
		} else {
			bookLines = append(bookLines, "Audiobook place from the PC: "+name+" · "+clock(b.Ms)+" into "+strings.TrimSuffix(path.Base(b.Part), path.Ext(b.Part)))
		}
	}
	if err := tx.Commit(); err != nil {
		s.fail(w, err)
		return
	}
	var ms int64
	for _, x := range in.Days {
		ms += x
	}
	s.mu.Lock()
	if plays > 0 {
		s.note(plural(plays, "play", "plays") + " from the PC")
	}
	if ms >= 60000 {
		s.note(plural(ms/60000, "minute", "minutes") + " listened on the PC")
	}
	sort.Strings(bookLines)
	for _, l := range bookLines {
		s.note(l)
	}
	s.mu.Unlock()
	w.Write([]byte(`{"ok":true}`))
}

// safe reports whether rel is a plain path inside the folder it's taken in.
func safe(rel string) bool {
	return rel != "" && rel != "." && !strings.Contains(rel, "\\") && !path.IsAbs(rel) &&
		path.Clean(rel) == rel && rel != ".." && !strings.HasPrefix(rel, "../")
}

func (s *Server) listPath(r *http.Request) (string, bool) {
	n := r.URL.Query().Get("name")
	if n == "" || n != filepath.Base(n) || strings.HasPrefix(n, ".") || strings.ContainsAny(n, `/\`) || !listExt[strings.ToLower(filepath.Ext(n))] {
		return "", false
	}
	return filepath.Join(s.cfg.Music, "Playlists", n), true
}

func (s *Server) listGet(w http.ResponseWriter, r *http.Request) {
	p, ok := s.listPath(r)
	if !ok {
		http.Error(w, "bad name", http.StatusBadRequest)
		return
	}
	s.noteLocked("Playlist to the PC: " + listName(filepath.Base(p)))
	http.ServeFile(w, r, p)
}

func (s *Server) listPut(w http.ResponseWriter, r *http.Request) {
	p, ok := s.listPath(r)
	if !ok {
		http.Error(w, "bad name", http.StatusBadRequest)
		return
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err == nil {
		err = os.MkdirAll(filepath.Dir(p), 0o755)
	}
	if err == nil {
		err = os.WriteFile(p+".tmp", b, 0o644)
	}
	if err == nil {
		os.Remove(p)
		err = os.Rename(p+".tmp", p)
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	s.noteLocked("Playlist from the PC: " + listName(filepath.Base(p)))
	w.Write([]byte(`{"ok":true}`))
}

func (s *Server) listDel(w http.ResponseWriter, r *http.Request) {
	p, ok := s.listPath(r)
	if !ok {
		http.Error(w, "bad name", http.StatusBadRequest)
		return
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		s.fail(w, err)
		return
	}
	s.noteLocked("Playlist deleted, as on the PC: " + listName(filepath.Base(p)))
	w.Write([]byte(`{"ok":true}`))
}

func (s *Server) fileGet(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("p")
	if !safe(rel) {
		http.Error(w, "bad path", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.st.Copying = true
	if musicExt[strings.ToLower(path.Ext(rel))] {
		s.note("To the PC: " + songName(rel))
	}
	s.mu.Unlock()
	http.ServeFile(w, r, filepath.Join(s.cfg.Music, filepath.FromSlash(rel)))
}

// fileDel deletes a song the PC deleted, after the person said so there:
// its .lrc goes too, and its folder when that's left with only pictures.
func (s *Server) fileDel(w http.ResponseWriter, r *http.Request) {
	rel := r.URL.Query().Get("p")
	if !safe(rel) || !musicExt[strings.ToLower(path.Ext(rel))] {
		http.Error(w, "bad path", http.StatusBadRequest)
		return
	}
	p := filepath.Join(s.cfg.Music, filepath.FromSlash(rel))
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		s.fail(w, err)
		return
	}
	os.Remove(strings.TrimSuffix(p, filepath.Ext(p)) + ".lrc")
	prune(filepath.Dir(p), s.cfg.Music)
	s.noteLocked("Deleted, as on the PC: " + songName(rel))
	if s.cfg.Changed != nil {
		s.cfg.Changed() // the library looks again
	}
	w.Write([]byte(`{"ok":true}`))
}

// prune removes dir, and the folders above it inside top, while they hold
// only pictures and the like.
func prune(dir, top string) {
	for dir != top && strings.HasPrefix(dir, top+string(filepath.Separator)) {
		es, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range es {
			switch strings.ToLower(filepath.Ext(e.Name())) {
			case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".nfo", ".cue", ".txt", ".log", ".lrc":
				if !e.IsDir() {
					continue
				}
			}
			return
		}
		for _, e := range es {
			os.Remove(filepath.Join(dir, e.Name()))
		}
		if os.Remove(dir) != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

// report is B-Side for PC's syncReport.
type report struct {
	PlaysToPC     int64    `json:"playsToPC"`
	PlaysToDevice int64    `json:"playsToDevice"`
	MinToPC       int64    `json:"minToPC"`
	MinToDevice   int64    `json:"minToDevice"`
	ListsToPC     []string `json:"listsToPC"`
	ListsToDevice []string `json:"listsToDevice"`
	ListsDeleted  []string `json:"listsDeleted"`
	ListsTwice    []string `json:"listsTwice"`
	SongsToPC     int      `json:"songsToPC"`
	SongsFailed   int      `json:"songsFailed"`
	SongsDup      int      `json:"songsDup"`
	SongsGone     int      `json:"songsGone"`
	SongsToDevice int      `json:"songsToDevice"`
	BooksToPC     []string `json:"booksToPC"`
	BooksToDevice []string `json:"booksToDevice"`
}

func (s *Server) done(w http.ResponseWriter, r *http.Request) {
	var rep report
	json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&rep)
	s.mu.Lock()
	s.st.Busy, s.st.Copying, s.st.Last, s.st.LastAt = false, false, rep.String(), time.Now()
	s.st.Stage, s.st.Done, s.st.Total = "", 0, 0
	s.mu.Unlock()
	if s.cfg.Changed != nil {
		s.cfg.Changed()
	}
	w.Write([]byte(`{"ok":true}`))
}

// progress is the PC telling how the sync goes: {stage, done, total}.
func (s *Server) progress(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Stage       string
		Done, Total int
	}
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in)
	s.mu.Lock()
	if !s.st.Busy && s.st.Stage == "" && in.Stage != "" {
		s.st.Feed, s.st.Err = nil, "" // a new job outside a sync (making the Brick match the PC)
	}
	s.st.Stage, s.st.Done, s.st.Total = in.Stage, in.Done, in.Total
	s.mu.Unlock()
	w.Write([]byte(`{"ok":true}`))
}

func plural(x int64, one, many string) string {
	if x == 1 {
		return "1 " + one
	}
	return fmt.Sprint(x) + " " + many
}

func (r report) String() string {
	n := func(x int64, one, many string) string {
		if x == 1 {
			return "1 " + one
		}
		return fmt.Sprint(x) + " " + many
	}
	var parts []string
	if r.PlaysToDevice > 0 {
		parts = append(parts, n(r.PlaysToDevice, "play", "plays")+" from the PC")
	}
	if r.PlaysToPC > 0 {
		parts = append(parts, n(r.PlaysToPC, "play", "plays")+" to the PC")
	}
	if r.MinToDevice > 0 {
		parts = append(parts, n(r.MinToDevice, "minute", "minutes")+" listened from the PC")
	}
	if l := len(r.ListsToDevice); l > 0 {
		parts = append(parts, n(int64(l), "playlist", "playlists")+" from the PC")
	}
	if l := len(r.ListsToPC); l > 0 {
		parts = append(parts, n(int64(l), "playlist", "playlists")+" to the PC")
	}
	if r.SongsToPC > 0 {
		parts = append(parts, n(int64(r.SongsToPC), "new song", "new songs")+" copied to the PC")
	}
	if r.SongsToDevice > 0 {
		parts = append(parts, n(int64(r.SongsToDevice), "song", "songs")+" copied from the PC")
	}
	if r.SongsGone > 0 {
		parts = append(parts, n(int64(r.SongsGone), "song", "songs")+" deleted, as on the PC")
	}
	if l := len(r.BooksToDevice); l > 0 {
		parts = append(parts, n(int64(l), "audiobook place", "audiobook places")+" from the PC")
	}
	if l := len(r.BooksToPC); l > 0 {
		parts = append(parts, n(int64(l), "audiobook place", "audiobook places")+" to the PC")
	}
	if len(parts) == 0 {
		return "Nothing new to sync"
	}
	return strings.Join(parts, " · ")
}
