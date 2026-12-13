package plex

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Fetched is how fetching a song ended: its file, or why there is none.
type Fetched struct {
	Key  string
	Path string
	Err  error
}

// FetchState is where fetching a song stands.
type FetchState uint8

const (
	FetchNone FetchState = iota // not asked for
	FetchQueued
	FetchRunning
	FetchDone
	FetchFailed
)

const (
	// defaultCache bounds the songs kept on the card when Options doesn't.
	defaultCache = 2 << 30
	// keepRecent is how long a song played lately is kept whatever the
	// bound, so the queue's songs aren't let go of as they play.
	keepRecent = 6 * time.Hour
	// fetchFor bounds one song's fetching.
	fetchFor = 10 * time.Minute
	// transcodeKbps is the MP3 rate a song in a format the Brick can't play
	// is turned into by the server.
	transcodeKbps = 320
)

// fetcher fetches songs whole into dir, one at a time, in the order asked,
// and keeps them there, letting go of the ones played longest ago past its
// bound.
type fetcher struct {
	l     *Library
	dir   string
	limit int64
	ready chan struct{}
	wake  chan struct{}
	ctx   context.Context
	stop  context.CancelFunc
	done  chan struct{}

	mu       sync.Mutex
	files    map[string]string // key to file name, of the songs kept
	queue    []string
	running  string
	cancel   context.CancelFunc
	got, of  int64 // the running song's bytes so far, and in all (0: unknown)
	failed   map[string]bool
	outcomes []Fetched
}

func newFetcher(l *Library, dir string, limit int64) *fetcher {
	ctx, stop := context.WithCancel(context.Background())
	f := &fetcher{l: l, dir: dir, limit: cmp.Or(limit, defaultCache), ready: make(chan struct{}, 1),
		wake: make(chan struct{}, 1), ctx: ctx, stop: stop, done: make(chan struct{}),
		files: map[string]string{}, failed: map[string]bool{}}
	if des, err := os.ReadDir(dir); err == nil {
		for _, de := range des {
			name := de.Name()
			if strings.HasSuffix(name, ".part") {
				os.Remove(filepath.Join(dir, name))
				continue
			}
			if key, _, ok := strings.Cut(name, "."); ok && !de.IsDir() {
				f.files[key] = name
			}
		}
	}
	go f.run()
	return f
}

func (f *fetcher) close() {
	f.stop()
	<-f.done
}

// clear stops fetching and deletes every song kept.
func (f *fetcher) clear() {
	f.mu.Lock()
	f.queue = nil
	if f.cancel != nil {
		f.cancel()
	}
	f.files, f.failed = map[string]string{}, map[string]bool{}
	f.mu.Unlock()
	os.RemoveAll(f.dir)
}

func (f *fetcher) signal(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

// path is the file of key's song, if kept; it counts as played now.
func (f *fetcher) path(key string) (string, bool) {
	f.mu.Lock()
	name, ok := f.files[key]
	f.mu.Unlock()
	if !ok {
		return "", false
	}
	p := filepath.Join(f.dir, name)
	now := time.Now()
	if err := os.Chtimes(p, now, now); err != nil {
		f.mu.Lock()
		delete(f.files, key)
		f.mu.Unlock()
		return "", false
	}
	return p, true
}

// get queues keys' songs not kept, after those queued; first, when set, goes
// to the front and starts at once, stopping any other under way.
func (f *fetcher) get(keys []string, first string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, k := range keys {
		if _, ok := f.files[k]; ok || k == f.running || slices.Contains(f.queue, k) {
			continue
		}
		delete(f.failed, k)
		f.queue = append(f.queue, k)
	}
	if first != "" {
		if _, ok := f.files[first]; !ok && f.running != first {
			delete(f.failed, first)
			f.queue = slices.DeleteFunc(f.queue, func(k string) bool { return k == first })
			f.queue = slices.Insert(f.queue, 0, first)
			if f.running != "" && f.cancel != nil {
				// What plays now matters more than what plays later: the song
				// stopped goes back in the queue, after the one asked for.
				f.queue = slices.Insert(f.queue, 1, f.running)
				f.cancel()
			}
		}
	}
	f.signal(f.wake)
}

// state is where key's song stands, and while running how far it's got.
func (f *fetcher) state(key string) (FetchState, float32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case f.running == key:
		if f.of > 0 {
			return FetchRunning, float32(f.got) / float32(f.of)
		}
		return FetchRunning, 0
	case f.files[key] != "":
		return FetchDone, 1
	case f.failed[key]:
		return FetchFailed, 0
	case slices.Contains(f.queue, key):
		return FetchQueued, 0
	}
	return FetchNone, 0
}

func (f *fetcher) takeOutcomes() []Fetched {
	f.mu.Lock()
	defer f.mu.Unlock()
	o := f.outcomes
	f.outcomes = nil
	return o
}

func (f *fetcher) run() {
	defer close(f.done)
	for {
		f.mu.Lock()
		if len(f.queue) == 0 {
			f.mu.Unlock()
			select {
			case <-f.ctx.Done():
				return
			case <-f.wake:
			}
			continue
		}
		key := f.queue[0]
		f.queue = f.queue[1:]
		ctx, cancel := context.WithTimeout(f.ctx, fetchFor)
		f.running, f.cancel, f.got, f.of = key, cancel, 0, 0
		f.mu.Unlock()

		name, err := f.fetch(ctx, key)
		cancel()
		f.mu.Lock()
		f.running, f.cancel = "", nil
		switch {
		case f.ctx.Err() != nil:
			f.mu.Unlock()
			return
		case errors.Is(err, context.Canceled):
			// Stopped for another, or by clear: it was queued again if wanted.
		case err != nil:
			f.failed[key] = true
			f.outcomes = append(f.outcomes, Fetched{Key: key, Err: err})
			f.l.log.Warn("plex: couldn't fetch a song", "key", key, "err", err)
		default:
			f.files[key] = name
			f.outcomes = append(f.outcomes, Fetched{Key: key, Path: filepath.Join(f.dir, name)})
		}
		f.mu.Unlock()
		if err == nil {
			f.trim()
		}
		f.signal(f.ready)
		f.l.mu.Lock()
		f.l.changedLocked()
		f.l.mu.Unlock()
	}
}

// fetch fetches key's song into the cache and returns its file's name.
func (f *fetcher) fetch(ctx context.Context, key string) (string, error) {
	s, _, err := f.l.session(ctx)
	if err != nil {
		return "", err
	}
	c, err := s.get(ctx, "/library/metadata/"+url.PathEscape(key), nil)
	if err != nil {
		return "", err
	}
	var t Track
	var file string
	for _, m := range c.MediaContainer.Metadata {
		if m.Type == "track" {
			t = trackOf(m)
			for _, md := range m.Media {
				for _, p := range md.Part {
					if p.Key == t.Part {
						file = p.File
					}
				}
			}
			break
		}
	}
	if t.Part == "" {
		return "", fmt.Errorf("plex: song %s has no file", key)
	}
	ext := strings.ToLower(filepath.Ext(file))
	if ext == "" {
		ext = "." + strings.ToLower(t.Container)
	}
	u := s.FileURL(t)
	if f.l.supported != nil && !f.l.supported("x"+ext) {
		ext, u = ".mp3", s.transcodeURL(key)
	}
	if err := os.MkdirAll(f.dir, 0o755); err != nil {
		return "", err
	}
	name := key + ext
	tmp := filepath.Join(f.dir, name+".part")
	if err := f.download(ctx, s, u, tmp); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, filepath.Join(f.dir, name)); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return name, nil
}

func (f *fetcher) download(ctx context.Context, s *Session, u, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	s.c.header(req.Header, s.Token)
	req.Header.Del("Accept")
	resp, err := s.c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return &statusError{Code: resp.StatusCode, URL: "song " + filepath.Base(path)}
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	f.mu.Lock()
	f.of = max(resp.ContentLength, 0)
	f.mu.Unlock()
	buf := make([]byte, 256<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				out.Close()
				return err
			}
			f.mu.Lock()
			f.got += int64(n)
			f.mu.Unlock()
			f.signal(f.ready)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
	return out.Close()
}

// trim deletes the songs played longest ago until those kept fit the bound,
// sparing the ones played lately.
func (f *fetcher) trim() {
	des, err := os.ReadDir(f.dir)
	if err != nil {
		return
	}
	type kept struct {
		name string
		size int64
		at   time.Time
	}
	var all []kept
	var total int64
	for _, de := range des {
		if de.IsDir() || strings.HasSuffix(de.Name(), ".part") {
			continue
		}
		fi, err := de.Info()
		if err != nil {
			continue
		}
		all = append(all, kept{de.Name(), fi.Size(), fi.ModTime()})
		total += fi.Size()
	}
	if total <= f.limit {
		return
	}
	slices.SortFunc(all, func(a, b kept) int { return a.at.Compare(b.at) })
	for _, k := range all {
		if total <= f.limit || time.Since(k.at) < keepRecent {
			return
		}
		if os.Remove(filepath.Join(f.dir, k.name)) == nil {
			total -= k.size
			key, _, _ := strings.Cut(k.name, ".")
			f.mu.Lock()
			delete(f.files, key)
			f.mu.Unlock()
		}
	}
}

// transcodeURL is where the server turns key's song into an MP3.
func (s *Session) transcodeURL(key string) string {
	q := url.Values{
		"path":            {"/library/metadata/" + key},
		"mediaIndex":      {"0"},
		"partIndex":       {"0"},
		"protocol":        {"http"},
		"directPlay":      {"0"},
		"directStream":    {"0"},
		"musicBitrate":    {fmt.Sprint(transcodeKbps)},
		"maxAudioBitrate": {fmt.Sprint(transcodeKbps)},
		"X-Plex-Token":    {s.Token},
	}
	return s.Base + "/music/:/transcode/universal/start.mp3?" + q.Encode()
}

// Fetch queues keys' songs to fetch, after those queued.
func (l *Library) Fetch(keys ...string) { l.fetch.get(keys, "") }

// FetchFirst fetches key's song before any other, at once.
func (l *Library) FetchFirst(key string) { l.fetch.get(nil, key) }

// File is the file of key's song when it has been fetched.
func (l *Library) File(key string) (string, bool) { return l.fetch.path(key) }

// FetchState is where fetching key's song stands.
func (l *Library) FetchState(key string) (FetchState, float32) { return l.fetch.state(key) }

// Fetched has a value when a song has been fetched or failed, or fetching
// one has moved on.
func (l *Library) Fetched() <-chan struct{} { return l.fetch.ready }

// Outcomes are the songs fetched or failed since last asked.
func (l *Library) Outcomes() []Fetched { return l.fetch.takeOutcomes() }
