package spotify

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Client is what the Library asks the helper. *Helper is one.
type Client interface {
	Status(ctx context.Context) (Status, error)
	Login(ctx context.Context) (Login, error)
	Logout(ctx context.Context) error
	Playlists(ctx context.Context) ([]Playlist, error)
	Tracks(ctx context.Context, uri string) ([]Track, error)
	Shows(ctx context.Context) ([]Show, error)
	Episodes(ctx context.Context, uri string) ([]Episode, error)
	Releases(ctx context.Context) ([]Release, error)
	Search(ctx context.Context, q string) (Results, error)
	Artist(ctx context.Context, uri string) (ArtistPage, error)
}

const (
	// fresh is how long a list is shown before the helper is asked again.
	fresh = 10 * time.Minute
	// retryAfter is how long a list whose asking failed waits before it is
	// asked again, unless Retry says to at once.
	retryAfter = 30 * time.Second
	// statusEvery is how often the status is asked while a screen shows it.
	statusEvery = time.Second
	// playlistsKey is the playlists' key in the cache; a playlist's tracks
	// are under its URI.
	playlistsKey = "playlists"
	// showsKey is the followed podcasts' key; a list of episodes is under
	// episodesKey and its URI.
	showsKey = "podcasts:shows"
	// releasesKey is the followed artists' latest releases' key.
	releasesKey = "music:releases"
	episodesKey = "podcasts:episodes:"
	// freshContinue is how long Continue listening is shown before it is
	// asked for again: places in episodes move as they're listened to.
	freshContinue = time.Minute
	// freshReleases is how long the latest releases are kept: a day's are
	// few, and finding them asks after every artist followed.
	freshReleases = 6 * time.Hour
	// Track lists are kept in memory while in use: the keepTracks asked for
	// last, and any asked for within idle. The rest are read from the store
	// again when next asked for.
	keepTracks = 4
	idle       = time.Minute
)

// Library is the Spotify library as the screens ask it: each call returns
// what is known at once and asks the helper for what isn't, on goroutines of
// its own. Lists are kept in the store's spotify_cache table, so they show at
// once after a restart, and are asked for again after ten minutes.
type Library struct {
	c     Client
	db    *sql.DB
	log   *slog.Logger
	now   func() time.Time
	after func(d time.Duration, f func()) (stop func() bool) // time.AfterFunc, or a test's clock
	ready chan struct{}
	ctx   context.Context
	stop  context.CancelFunc
	wg    sync.WaitGroup
	// saving is held over a save, and over forget's delete, so a list asked
	// for before a sign-out isn't kept after it.
	saving  sync.Mutex
	version atomic.Uint64 // bumped with each signal

	mu        sync.Mutex
	status    Status
	statusErr error
	statusAt  time.Time
	loginErr  error // why the last sign-in failed, until the next
	asking    bool  // a status request is under way
	lists     map[string]*list
	gen       int         // bumped by forget: lists of an older one are dropped
	trimming  *time.Timer // the next look for track lists no longer in use

	// Searches and artists' pages, in memory only (finds.go). want is the
	// search waiting for typing to pause, "" for none, and wantAt when it may
	// be sent; typing on replaces it and bumps typed, so a timer set for an
	// older one does nothing.
	finds  map[string]*find
	uses   uint64 // counts the calls for finds, to order them by use
	want   string
	wantAt time.Time
	typed  uint64
	timer  func() bool        // stops the timer that sends want; nil when none is set
	halt   context.CancelFunc // cancels the search sent last
	// searchHold is when Spotify's last refusal of a search ends; no search
	// is sent before it, whatever is typed, and Retry doesn't lift it.
	searchHold time.Time
}

// list is one list as known: what was had and when, and how asking for it
// last went.
type list struct {
	gen   int // the Library's gen when it was made
	body  any // []Playlist or []Track
	have  bool
	at    time.Time // when body was fetched
	err   error     // the last asking's failure, cleared by a success
	tried time.Time // when the last asking ended
	busy  bool      // the store or the helper is being asked
	read  bool      // the store's copy has been read
	used  time.Time // when it was last asked for
}

// NewLibrary asks c, keeping lists in db.
func NewLibrary(c Client, db *sql.DB, log *slog.Logger) *Library {
	ctx, stop := context.WithCancel(context.Background())
	return &Library{c: c, db: db, log: log, now: time.Now, after: afterFunc, ready: make(chan struct{}, 1), ctx: ctx,
		stop: stop, lists: map[string]*list{}, finds: map[string]*find{}}
}

// Ready receives a value when an answer is in.
func (l *Library) Ready() <-chan struct{} { return l.ready }

// Version changes whenever an answer has come in that changes what the
// Library returns, so a screen asks again only when it has changed.
func (l *Library) Version() uint64 { return l.version.Load() }

// Close stops the asking under way, and the search waiting for typing to
// pause, and waits for them.
func (l *Library) Close() {
	l.mu.Lock()
	l.stop()
	l.wait("")
	l.mu.Unlock()
	l.wg.Wait()
	l.mu.Lock()
	if l.trimming != nil {
		l.trimming.Stop()
	}
	l.mu.Unlock()
}

func (l *Library) signal() {
	l.version.Add(1)
	select {
	case l.ready <- struct{}{}:
	default:
	}
}

// Status is the last status the helper gave, with the error asking it got
// if it couldn't be asked; it is asked again once it is a second old. The
// State is "" until the first answer.
func (l *Library) Status() (Status, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.asking && l.now().Sub(l.statusAt) >= statusEvery {
		l.asking = true
		l.wg.Go(l.askStatus)
	}
	return l.status, l.statusErr
}

func (l *Library) askStatus() {
	ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
	defer cancel()
	st, err := l.c.Status(ctx)
	l.mu.Lock()
	l.asking, l.statusAt = false, l.now()
	changed := err != l.statusErr || st.State != l.status.State || st.Name != l.status.Name || st.Premium != l.status.Premium ||
		st.Login != nil && (l.status.Login == nil || *st.Login != *l.status.Login)
	l.statusErr = err
	other := err == nil && st.User != "" && l.status.User != "" && st.User != l.status.User
	if err == nil {
		l.status = st
	}
	l.mu.Unlock()
	if other {
		l.forget() // signed in as someone else
	}
	if changed || other {
		l.signal()
	}
}

// Playlists are the user's playlists; have is false until they are known,
// and err the last asking's failure, even when what was had before shows.
func (l *Library) Playlists() (ps []Playlist, have bool, err error) {
	v, have, err := l.get(playlistsKey, func(ctx context.Context) (any, error) { return l.c.Playlists(ctx) })
	ps, _ = v.([]Playlist)
	return ps, have, err
}

// Tracks are a playlist's tracks, or Liked Songs' (LikedURI), as Playlists.
func (l *Library) Tracks(uri string) (ts []Track, have bool, err error) {
	v, have, err := l.get(uri, func(ctx context.Context) (any, error) { return l.c.Tracks(ctx, uri) })
	ts, _ = v.([]Track)
	return ts, have, err
}

// Shows are the podcasts the user follows, as Playlists.
func (l *Library) Shows() (ss []Show, have bool, err error) {
	v, have, err := l.get(showsKey, func(ctx context.Context) (any, error) { return l.c.Shows(ctx) })
	ss, _ = v.([]Show)
	return ss, have, err
}

// Episodes are a show's episodes, or ContinueURI's or YourEpisodesURI's,
// as Playlists.
func (l *Library) Episodes(uri string) (es []Episode, have bool, err error) {
	v, have, err := l.get(episodesKey+uri, func(ctx context.Context) (any, error) { return l.c.Episodes(ctx, uri) })
	es, _ = v.([]Episode)
	return es, have, err
}

// Stale has the episodes of uri asked for again the next time they are
// wanted: a place in one of them has moved. The screens hear of it, so they
// ask.
func (l *Library) Stale(uri string) {
	l.mu.Lock()
	if e := l.lists[episodesKey+uri]; e != nil {
		e.at = time.Time{}
	}
	l.mu.Unlock()
	l.signal()
}

// InProgress is Continue listening's episodes for Home: as kept, read from
// the store without starting the helper, as Saved is; once the helper is
// running, asked for again when due, as Episodes is.
func (l *Library) InProgress() ([]Episode, bool) {
	l.mu.Lock()
	running := l.status.State == Ready
	l.mu.Unlock()
	if running {
		es, have, _ := l.Episodes(ContinueURI)
		return es, have
	}
	key := episodesKey + ContinueURI
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(key)
	if !e.read && !e.busy {
		e.busy = true
		l.wg.Go(func() { l.fill(key, e, nil) })
	}
	es, _ := e.body.([]Episode)
	return es, e.have
}

// FollowedShows is the podcasts followed, for Home, without starting the
// helper: asked for while it runs, and read from the store until then.
func (l *Library) FollowedShows() ([]Show, bool) {
	l.mu.Lock()
	running := l.status.State == Ready
	l.mu.Unlock()
	if running {
		ss, have, _ := l.Shows()
		return ss, have
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(showsKey)
	if !e.read && !e.busy {
		e.busy = true
		l.wg.Go(func() { l.fill(showsKey, e, nil) })
	}
	ss, _ := e.body.([]Show)
	return ss, e.have
}

// Releases are the latest releases of the artists the user follows, as
// Playlists.
func (l *Library) Releases() (rs []Release, have bool, err error) {
	v, have, err := l.get(releasesKey, func(ctx context.Context) (any, error) { return l.c.Releases(ctx) })
	rs, _ = v.([]Release)
	return rs, have, err
}

// LatestReleases is the followed artists' latest releases, for Home, as
// FollowedShows: asked for while the helper runs, read from the store until
// then.
func (l *Library) LatestReleases() ([]Release, bool) {
	l.mu.Lock()
	running := l.status.State == Ready
	l.mu.Unlock()
	if running {
		rs, have, _ := l.Releases()
		return rs, have
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(releasesKey)
	if !e.read && !e.busy {
		e.busy = true
		l.wg.Go(func() { l.fill(releasesKey, e, nil) })
	}
	rs, _ := e.body.([]Release)
	return rs, e.have
}

// freshFor is how long key's list is shown before it is asked for again.
func freshFor(key string) time.Duration {
	if key == episodesKey+ContinueURI {
		return freshContinue
	}
	if key == releasesKey {
		return freshReleases
	}
	return fresh
}

// Saved is the playlists as last kept, without asking the helper, so Home
// can show them without starting it.
func (l *Library) Saved() ([]Playlist, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(playlistsKey)
	if !e.read && !e.busy {
		e.busy = true
		l.wg.Go(func() { l.fill(playlistsKey, e, nil) })
	}
	ps, _ := e.body.([]Playlist)
	return ps, e.have
}

// Retry asks again at once for what failed.
func (l *Library) Retry() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, e := range l.lists {
		if e.err != nil {
			e.tried = time.Time{}
		}
	}
	// A search or a page that failed reads as not failed until it is asked
	// again, so the screen says it is searching rather than why it failed.
	for _, e := range l.finds {
		e.tried, e.err = time.Time{}, nil
	}
	l.statusAt = time.Time{}
}

// Login starts a sign-in; its code comes in the Status.
func (l *Library) Login() {
	l.mu.Lock()
	l.loginErr = nil
	l.mu.Unlock()
	l.wg.Go(func() {
		ctx, cancel := context.WithTimeout(l.ctx, 20*time.Second)
		defer cancel()
		_, err := l.c.Login(ctx)
		l.mu.Lock()
		l.statusAt = time.Time{} // ask again at once
		l.loginErr = err
		l.mu.Unlock()
		l.signal()
	})
}

// LoginErr is why the last sign-in failed, until the next one starts. It is
// kept apart from the status's error: the helper answers the status after a
// sign-in fails, signed out, and that would hide why.
func (l *Library) LoginErr() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.loginErr
}

// Logout signs out, and forgets the lists.
func (l *Library) Logout() {
	l.wg.Go(func() {
		ctx, cancel := context.WithTimeout(l.ctx, 10*time.Second)
		defer cancel()
		if err := l.c.Logout(ctx); err != nil {
			l.log.Warn("spotify sign out", "err", err)
		}
		l.forget()
		l.mu.Lock()
		l.statusAt = time.Time{}
		l.mu.Unlock()
		l.signal()
	})
}

// forget drops the lists, kept and in the store, and those being asked for.
func (l *Library) forget() {
	l.saving.Lock()
	defer l.saving.Unlock()
	l.mu.Lock()
	l.lists = map[string]*list{}
	l.searchHold = time.Time{}
	// The search waiting goes too: its timer may be set to wait out the hold.
	l.wait("")
	l.finds = map[string]*find{} // another account may find other songs, where it is
	l.gen++
	l.mu.Unlock()
	if _, err := l.db.Exec(`DELETE FROM spotify_cache`); err != nil {
		l.log.Warn("forget spotify lists", "err", err)
	}
}

func (l *Library) entry(key string) *list {
	e := l.lists[key]
	if e == nil {
		e = &list{gen: l.gen}
		l.lists[key] = e
	}
	return e
}

// get returns the list under key as known, and asks for it when it is due:
// first from the store, then from the helper with fetch when the store has
// none or it is old.
func (l *Library) get(key string, fetch func(context.Context) (any, error)) (any, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(key)
	now := l.now()
	e.used = now
	due := !e.read || !e.have || now.Sub(e.at) >= freshFor(key)
	if e.err != nil && now.Sub(e.tried) < retryAfter {
		due = false
	}
	if due && !e.busy {
		e.busy = true
		l.wg.Go(func() { l.fill(key, e, fetch) })
	}
	return e.body, e.have, e.err
}

// fill reads e from the store the first time, then asks the helper with
// fetch unless the store's copy is fresh or there is no fetch. An answer
// that comes after a forget is dropped: it is the old account's.
func (l *Library) fill(key string, e *list, fetch func(context.Context) (any, error)) {
	l.mu.Lock()
	read := e.read
	l.mu.Unlock()
	if !read {
		body, at, ok := l.load(key)
		l.mu.Lock()
		e.read = true
		if ok && !e.have {
			e.body, e.have, e.at = body, true, at
		}
		done := fetch == nil || e.have && l.now().Sub(e.at) < freshFor(key)
		if done {
			e.busy = false
		}
		if ok {
			l.trim()
		}
		l.mu.Unlock()
		if ok {
			l.signal()
		}
		if done {
			return
		}
	}
	ctx, cancel := context.WithTimeout(l.ctx, time.Minute)
	defer cancel()
	v, err := fetch(ctx)
	if err == nil {
		l.save(key, v, e.gen)
	}
	l.mu.Lock()
	if e.gen != l.gen {
		l.mu.Unlock()
		return
	}
	e.busy, e.tried = false, l.now()
	if err != nil {
		e.err = err
	} else {
		e.body, e.have, e.at, e.err = v, true, l.now(), nil
		l.trim()
	}
	l.mu.Unlock()
	if l.ctx.Err() == nil {
		l.signal()
	}
}

// trim drops the track lists no longer in use, as a list comes in, and while
// some are kept only for having been asked for lately, looks again once they
// may not be. Called with mu held.
func (l *Library) trim() {
	type held struct {
		key string
		e   *list
	}
	var ts []held
	for k, e := range l.lists {
		if k != playlistsKey && k != showsKey && k != releasesKey && e.have && !e.busy {
			ts = append(ts, held{k, e})
		}
	}
	if len(ts) <= keepTracks {
		return
	}
	slices.SortFunc(ts, func(a, b held) int { return b.e.used.Compare(a.e.used) })
	now, later := l.now(), false
	for _, h := range ts[keepTracks:] {
		if now.Sub(h.e.used) >= idle {
			delete(l.lists, h.key)
		} else {
			later = true
		}
	}
	if later && l.trimming == nil && l.ctx.Err() == nil {
		l.trimming = time.AfterFunc(idle, func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.trimming = nil
			l.trim()
		})
	}
}

// load reads key's list from the store.
func (l *Library) load(key string) (any, time.Time, bool) {
	var body string
	var at int64
	err := l.db.QueryRow(`SELECT body, fetched FROM spotify_cache WHERE key = ?`, key).Scan(&body, &at)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			l.log.Warn("read spotify list", "key", key, "err", err)
		}
		return nil, time.Time{}, false
	}
	var v any
	switch {
	case key == playlistsKey:
		var ps []Playlist
		err = json.Unmarshal([]byte(body), &ps)
		v = ps
	case key == showsKey:
		var ss []Show
		err = json.Unmarshal([]byte(body), &ss)
		v = ss
	case key == releasesKey:
		var rs []Release
		err = json.Unmarshal([]byte(body), &rs)
		v = rs
	case strings.HasPrefix(key, episodesKey):
		var es []Episode
		err = json.Unmarshal([]byte(body), &es)
		v = es
	default:
		var ts []Track
		err = json.Unmarshal([]byte(body), &ts)
		v = ts
	}
	if err != nil {
		l.log.Warn("read spotify list", "key", key, "err", err)
		return nil, time.Time{}, false
	}
	return v, time.UnixMilli(at), true
}

// save keeps key's list, asked for in generation gen, in the store, unless
// the lists have been forgotten since.
func (l *Library) save(key string, v any, gen int) {
	body, err := json.Marshal(v)
	if err != nil {
		l.log.Warn("keep spotify list", "key", key, "err", err)
		return
	}
	l.saving.Lock()
	defer l.saving.Unlock()
	l.mu.Lock()
	stale := gen != l.gen
	l.mu.Unlock()
	if stale {
		return
	}
	_, err = l.db.Exec(`INSERT INTO spotify_cache (key, body, fetched) VALUES (?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET body = excluded.body, fetched = excluded.fetched`,
		key, string(body), l.now().UnixMilli())
	if err != nil {
		l.log.Warn("keep spotify list", "key", key, "err", err)
	}
}

// Placed records where the user is in episode id, as the player keeps it,
// in every list held: the show's, Your Episodes, and Continue listening,
// which it moves to the top of, or leaves once finished. Each list shows
// the place at once, before Spotify has heard of it or when it can't be
// told, so Home, the Podcasts tab and a show's page all pick the episode
// up from the same place.
func (l *Library) Placed(id string, ms int64, finished bool, at time.Time) {
	type kept struct {
		key  string
		body []Episode
		gen  int
	}
	var saves []kept
	var seen *Episode // the episode as a list had it, for Continue listening
	inContinue := false
	l.mu.Lock()
	for key, e := range l.lists {
		es, ok := e.body.([]Episode)
		if !ok || !strings.HasPrefix(key, episodesKey) {
			continue
		}
		i := slices.IndexFunc(es, func(ep Episode) bool { return ep.ID == id })
		if i < 0 {
			continue
		}
		out := slices.Clone(es) // readers may hold the old slice
		out[i].Position, out[i].Finished, out[i].PlayedAt = ms, finished, at.Unix()
		ep := out[i]
		seen = &ep
		if key == episodesKey+ContinueURI {
			inContinue = true
			out = slices.Delete(out, i, i+1)
			if !finished {
				out = slices.Insert(out, 0, ep)
			}
		}
		e.body = out
		saves = append(saves, kept{key, out, e.gen})
	}
	// Started from a show's page: Continue listening gains it.
	if c := l.lists[episodesKey+ContinueURI]; c != nil && seen != nil && !inContinue && !finished && ms > 0 {
		if es, ok := c.body.([]Episode); ok {
			c.body = slices.Insert(slices.Clone(es), 0, *seen)
			saves = append(saves, kept{episodesKey + ContinueURI, c.body.([]Episode), c.gen})
		}
	}
	l.mu.Unlock()
	if len(saves) == 0 {
		return
	}
	l.wg.Go(func() {
		for _, s := range saves {
			l.save(s.key, s.body, s.gen)
		}
	})
	l.signal()
}
