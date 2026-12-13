package plex

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// State is where signing in stands.
type State uint8

const (
	// SignedOut: no account. SignIn starts.
	SignedOut State = iota
	// SigningIn: a code waits to be entered at plex.tv/link.
	SigningIn
	// Connecting: signed in, finding the server and its address.
	Connecting
	// Ready: the server answers, or answered last time.
	Ready
	// NoServer: signed in, but the account has no server with music, or the
	// server can't be reached; Err says which. Retry tries again.
	NoServer
)

// Status is the sign-in as the screens show it.
type Status struct {
	State   State
	Pin     *Pin   // while SigningIn, once plex.tv has given a code
	AuthURL string // the Pin's page, for a QR code
	Account string // who signed in
	Server  string // the server's name
	Err     error  // the last failure: of getting a code, or of connecting
}

// account is what is kept between launches, in account.json.
type account struct {
	ClientID    string `json:"client_id"`
	Token       string `json:"token,omitempty"`
	Name        string `json:"name,omitempty"`
	ServerID    string `json:"server_id,omitempty"`
	ServerName  string `json:"server_name,omitempty"`
	ServerToken string `json:"server_token,omitempty"`
	Base        string `json:"base,omitempty"` // the address that answered last
}

const (
	// fresh is how long a list is shown before the server is asked again.
	fresh = 10 * time.Minute
	// retryAfter is how long a list whose asking failed waits before it is
	// asked again by itself.
	retryAfter = 30 * time.Second
	// searchPause is how long typing must stop before a search is sent.
	searchPause = 350 * time.Millisecond
	// keepEntries bounds the lists kept: past it, the ones used longest ago go.
	keepEntries = 96
	// askFor bounds one asking.
	askFor = 45 * time.Second
	// pinEvery is how often a code waiting is checked.
	pinEvery = 2 * time.Second
)

// entry is a list as last asked.
type entry struct {
	val    any
	have   bool
	err    error
	asking bool
	at     time.Time // when the last asking ended
	used   time.Time
}

// Library is the Plex account and its server's music as the screens ask
// for it: each call returns what is known at once and asks for what isn't,
// on goroutines of its own, and Ready has a frame drawn when an answer comes.
type Library struct {
	c     *Client
	dir   string
	log   *slog.Logger
	ready chan struct{}
	ctx   context.Context
	stop  context.CancelFunc
	wg    sync.WaitGroup

	mu       sync.Mutex
	acct     account
	state    State
	pin      *Pin
	err      error
	sess     *Session
	sections []Section
	lists    map[string]*entry
	version  uint64
	gen      uint64 // changes with the account or the server, so stale answers are dropped
	query    string // the search typed last
	queryAt  time.Time
	fetch    *fetcher
	// supported says whether a file of a path's kind plays here; nil: all.
	supported func(path string) bool
}

// Options are what a Library needs.
type Options struct {
	Client *Client // its ClientID is filled in from what is kept
	Dir    string  // where the account and the song cache are kept
	// CacheBytes bounds the songs kept on the card; 0 for 2 GB.
	CacheBytes int64
	// Supported says whether a file of a path's kind plays here; songs of
	// others are turned into MP3s by the server. nil: all play.
	Supported func(path string) bool
	Log       *slog.Logger
}

// New reads the account kept in dir and, signed in, connects to its server.
func New(o Options) *Library {
	log := o.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	ctx, stop := context.WithCancel(context.Background())
	l := &Library{c: o.Client, dir: o.Dir, log: log, ready: make(chan struct{}, 1), ctx: ctx, stop: stop,
		lists: map[string]*entry{}, supported: o.Supported}
	if b, err := os.ReadFile(filepath.Join(o.Dir, "account.json")); err == nil {
		if err := json.Unmarshal(b, &l.acct); err != nil {
			log.Warn("plex: can't read the account", "err", err)
		}
	}
	if l.acct.ClientID == "" {
		var b [12]byte
		rand.Read(b[:])
		l.acct.ClientID = "bside-" + hex.EncodeToString(b[:])
		l.saveLocked()
	}
	l.c.ClientID = l.acct.ClientID
	l.fetch = newFetcher(l, filepath.Join(o.Dir, "songs"), o.CacheBytes)
	if l.acct.Token != "" {
		l.state = Connecting
		if l.acct.Base != "" && l.acct.ServerToken != "" {
			// Play at once from where the server was last; a better address
			// is looked for meanwhile, as at home rather than away.
			l.state, l.sess = Ready, l.c.Session(l.acct.Base, l.acct.ServerToken)
		}
		l.connectLocked()
	}
	return l
}

// Close stops what is under way.
func (l *Library) Close() {
	l.stop()
	l.fetch.close()
	l.wg.Wait()
}

// Ready has a value when an answer has come.
func (l *Library) Ready() <-chan struct{} { return l.ready }

// Version changes whenever something the screens show does.
func (l *Library) Version() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.version
}

func (l *Library) changedLocked() {
	l.version++
	select {
	case l.ready <- struct{}{}:
	default:
	}
}

func (l *Library) saveLocked() {
	b, _ := json.MarshalIndent(l.acct, "", "  ")
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		l.log.Warn("plex: can't keep the account", "err", err)
		return
	}
	tmp := filepath.Join(l.dir, "account.json.tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		l.log.Warn("plex: can't keep the account", "err", err)
		return
	}
	os.Rename(tmp, filepath.Join(l.dir, "account.json"))
}

// Status reports the sign-in.
func (l *Library) Status() Status {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := Status{State: l.state, Pin: l.pin, Account: l.acct.Name, Server: l.acct.ServerName, Err: l.err}
	if l.pin != nil {
		s.AuthURL = l.c.AuthURL(*l.pin)
	}
	return s
}

// SignedIn reports whether there is an account.
func (l *Library) SignedIn() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.acct.Token != ""
}

// SignIn gets a new code and waits for it to be entered, until it expires
// or another sign-in starts.
func (l *Library) SignIn() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.gen++
	gen := l.gen
	l.state, l.pin, l.err = SigningIn, nil, nil
	l.changedLocked()
	l.wg.Go(func() {
		ctx, cancel := context.WithTimeout(l.ctx, askFor)
		pin, err := l.c.NewPin(ctx)
		cancel()
		l.mu.Lock()
		if gen != l.gen {
			l.mu.Unlock()
			return
		}
		if err != nil {
			l.err = err
			l.changedLocked()
			l.mu.Unlock()
			return
		}
		l.pin = &pin
		l.changedLocked()
		l.mu.Unlock()
		l.waitPin(gen, pin)
	})
}

// waitPin checks pin every pinEvery until it has a token, it expires, or
// the sign-in is no longer the one under way.
func (l *Library) waitPin(gen uint64, pin Pin) {
	t := time.NewTicker(pinEvery)
	defer t.Stop()
	for {
		select {
		case <-l.ctx.Done():
			return
		case <-t.C:
		}
		if time.Now().After(pin.Expires) {
			return
		}
		ctx, cancel := context.WithTimeout(l.ctx, 15*time.Second)
		token, err := l.c.CheckPin(ctx, pin)
		var who Account
		if err == nil && token != "" {
			who, _ = l.c.User(ctx, token)
		}
		cancel()
		l.mu.Lock()
		if gen != l.gen {
			l.mu.Unlock()
			return
		}
		if err != nil || token == "" {
			l.mu.Unlock()
			continue
		}
		l.acct = account{ClientID: l.acct.ClientID, Token: token, Name: who.Name}
		l.saveLocked()
		l.pin, l.state, l.err = nil, Connecting, nil
		l.connectLocked()
		l.mu.Unlock()
		return
	}
}

// CancelSignIn stops a sign-in under way.
func (l *Library) CancelSignIn() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.state != SigningIn {
		return
	}
	l.gen++
	l.state, l.pin, l.err = SignedOut, nil, nil
	l.changedLocked()
}

// SignOut forgets the account, the lists and the songs kept.
func (l *Library) SignOut() {
	l.mu.Lock()
	l.gen++
	l.acct = account{ClientID: l.acct.ClientID}
	l.saveLocked()
	l.state, l.pin, l.err, l.sess, l.sections = SignedOut, nil, nil, nil, nil
	l.lists = map[string]*entry{}
	l.changedLocked()
	l.mu.Unlock()
	l.fetch.clear()
}

// connectLocked finds the server and the address of it that answers, then
// its music libraries.
func (l *Library) connectLocked() {
	l.gen++
	gen, acct, hadSess := l.gen, l.acct, l.sess != nil
	l.wg.Go(func() {
		ctx, cancel := context.WithTimeout(l.ctx, askFor)
		defer cancel()
		sess, srv, sections, err := l.connect(ctx, acct)
		l.mu.Lock()
		defer l.mu.Unlock()
		if gen != l.gen {
			return
		}
		switch {
		case errors.Is(err, ErrSignedOut):
			l.acct = account{ClientID: l.acct.ClientID}
			l.saveLocked()
			l.state, l.sess, l.err = SignedOut, nil, err
		case err != nil && hadSess:
			// Offline, or plex.tv unreachable: carry on with the address
			// kept, which answers when it can.
			l.log.Info("plex: kept the last address", "err", err)
		case err != nil:
			l.state, l.err = NoServer, err
		default:
			l.acct.ServerID, l.acct.ServerName, l.acct.ServerToken, l.acct.Base = srv.ID, srv.Name, srv.Token, sess.Base
			l.saveLocked()
			if l.sess == nil || l.sess.Base != sess.Base || l.sess.Token != sess.Token {
				l.lists = map[string]*entry{} // pictures' addresses change with it
			}
			l.state, l.sess, l.sections, l.err = Ready, sess, sections, nil
			l.log.Info("plex: connected", "server", srv.Name, "libraries", len(sections))
		}
		l.changedLocked()
	})
}

func (l *Library) connect(ctx context.Context, acct account) (*Session, Server, []Section, error) {
	servers, err := l.c.Servers(ctx, acct.Token)
	if err != nil {
		return nil, Server{}, nil, err
	}
	// The server used last, if it is still there, then the others in turn:
	// the first that answers and has music.
	for i, s := range servers {
		if s.ID == acct.ServerID && i > 0 {
			copy(servers[1:i+1], servers[:i])
			servers[0] = s
		}
	}
	var last error = ErrNoServer
	for _, s := range servers {
		first := ""
		if s.ID == acct.ServerID {
			first = acct.Base
		}
		base, err := l.c.Connect(ctx, s, first)
		if err != nil {
			last = err
			continue
		}
		sess := l.c.Session(base, s.Token)
		sections, err := sess.Sections(ctx)
		if err != nil {
			last = err
			continue
		}
		if len(sections) == 0 {
			continue
		}
		return sess, s, sections, nil
	}
	return nil, Server{}, nil, last
}

// Retry asks again for what failed, and with no server, looks for it again.
func (l *Library) Retry() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, e := range l.lists {
		if !e.asking && e.err != nil {
			delete(l.lists, k)
		}
	}
	if l.acct.Token != "" && (l.state == NoServer || l.state == Ready) {
		if l.state == NoServer {
			l.state = Connecting
		}
		l.connectLocked()
	}
	l.changedLocked()
}

// session is the server as it stands, with its music libraries, which are
// read first when they aren't known yet, as when playing from the address
// kept while plex.tv was unreachable.
func (l *Library) session(ctx context.Context) (*Session, []Section, error) {
	l.mu.Lock()
	sess, sections := l.sess, l.sections
	l.mu.Unlock()
	if sess == nil {
		return nil, nil, ErrNoServer
	}
	if sections != nil {
		return sess, sections, nil
	}
	sections, err := sess.Sections(ctx)
	if err != nil {
		return nil, nil, err
	}
	l.mu.Lock()
	if l.sess == sess {
		l.sections = sections
	}
	l.mu.Unlock()
	return sess, sections, nil
}

// get returns key's list as known, asking for it with fetch when it isn't,
// is old, or failed a while ago.
func get[T any](l *Library, key string, fetch func(ctx context.Context, s *Session, sec []Section) (T, error)) (T, bool, error) {
	var zero T
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.state != Ready {
		return zero, false, l.err
	}
	now := time.Now()
	e, ok := l.lists[key]
	if !ok {
		e = &entry{}
		l.lists[key] = e
		l.trimLocked()
	}
	e.used = now
	stale := !e.have && e.err == nil || e.have && now.Sub(e.at) >= fresh || e.err != nil && now.Sub(e.at) >= retryAfter
	if stale && !e.asking {
		e.asking = true
		gen := l.gen
		l.wg.Go(func() {
			ctx, cancel := context.WithTimeout(l.ctx, askFor)
			defer cancel()
			var v T
			s, sec, err := l.session(ctx)
			if err == nil {
				v, err = fetch(ctx, s, sec)
			}
			l.mu.Lock()
			defer l.mu.Unlock()
			if gen != l.gen {
				return
			}
			e.asking, e.at = false, time.Now()
			if err != nil {
				if e.have {
					l.log.Info("plex: kept a list that couldn't be asked again", "list", key, "err", err)
				} else {
					e.err = err
				}
			} else {
				e.val, e.have, e.err = v, true, nil
			}
			l.changedLocked()
		})
	}
	if !e.have {
		return zero, false, e.err
	}
	return e.val.(T), true, nil
}

// trimLocked lets go of the lists used longest ago, past keepEntries.
func (l *Library) trimLocked() {
	for len(l.lists) > keepEntries {
		var oldest string
		var at time.Time
		for k, e := range l.lists {
			if !e.asking && (oldest == "" || e.used.Before(at)) {
				oldest, at = k, e.used
			}
		}
		if oldest == "" {
			return
		}
		delete(l.lists, oldest)
	}
}

// Albums lists every album, by artist.
func (l *Library) Albums() ([]Album, bool, error) {
	return get(l, "albums", func(ctx context.Context, s *Session, sec []Section) ([]Album, error) { return s.Albums(ctx, sec) })
}

// Recent lists the albums added last.
func (l *Library) Recent() ([]Album, bool, error) {
	return get(l, "recent", func(ctx context.Context, s *Session, sec []Section) ([]Album, error) { return s.Recent(ctx, sec) })
}

// Artists lists the album artists.
func (l *Library) Artists() ([]Artist, bool, error) {
	return get(l, "artists", func(ctx context.Context, s *Session, sec []Section) ([]Artist, error) { return s.Artists(ctx, sec) })
}

// Playlists lists the music playlists.
func (l *Library) Playlists() ([]Playlist, bool, error) {
	return get(l, "playlists", func(ctx context.Context, s *Session, _ []Section) ([]Playlist, error) { return s.Playlists(ctx) })
}

// ArtistAlbums lists an artist's albums.
func (l *Library) ArtistAlbums(key string) ([]Album, bool, error) {
	return get(l, "artist:"+key, func(ctx context.Context, s *Session, _ []Section) ([]Album, error) { return s.ArtistAlbums(ctx, key) })
}

// Tracks lists an album's songs.
func (l *Library) Tracks(albumKey string) ([]Track, bool, error) {
	return get(l, "album:"+albumKey, func(ctx context.Context, s *Session, _ []Section) ([]Track, error) { return s.Tracks(ctx, albumKey) })
}

// PlaylistTracks lists a playlist's songs.
func (l *Library) PlaylistTracks(key string) ([]Track, bool, error) {
	return get(l, "playlist:"+key, func(ctx context.Context, s *Session, _ []Section) ([]Track, error) { return s.PlaylistTracks(ctx, key) })
}

// Search returns what q finds, sent once typing has paused.
func (l *Library) Search(q string) (Results, bool, error) {
	l.mu.Lock()
	if q != l.query {
		l.query, l.queryAt = q, time.Now()
		l.wg.Go(func() {
			select {
			case <-l.ctx.Done():
			case <-time.After(searchPause):
				l.mu.Lock()
				l.changedLocked() // has the screen ask again, now the pause has passed
				l.mu.Unlock()
			}
		})
	}
	waited := time.Since(l.queryAt) >= searchPause
	_, known := l.lists["search:"+q]
	l.mu.Unlock()
	if q == "" || !waited && !known {
		return Results{}, false, nil
	}
	return get(l, "search:"+q, func(ctx context.Context, s *Session, sec []Section) (Results, error) { return s.Search(ctx, q, sec) })
}

// Picture is the address of the server's picture at path, px square, or ""
// with none or no server.
func (l *Library) Picture(path string, px int) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.sess == nil {
		return ""
	}
	return l.sess.PictureURL(path, px)
}
