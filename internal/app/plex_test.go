package app

import (
	"slices"
	"testing"

	"github.com/ujjwal313/boombrick/internal/media"
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/plex"
)

// fakePlex is a Plex library with songs fetched and asked for.
type fakePlex struct {
	Plex  // the screens' calls, unused here
	files map[string]string
	first []string
	ahead []string
	state map[string]plex.FetchState
}

func (f *fakePlex) Fetch(keys ...string)           { f.ahead = append(f.ahead, keys...) }
func (f *fakePlex) FetchFirst(key string)          { f.first = append(f.first, key) }
func (f *fakePlex) File(key string) (string, bool) { p, ok := f.files[key]; return p, ok }
func (f *fakePlex) Picture(path string, px int) string {
	return "https://plex.test" + path
}
func (f *fakePlex) FetchState(key string) (plex.FetchState, float32) { return f.state[key], 0.5 }

type fakePlexPlayer struct {
	tracks []player.Track
	start  int
}

func (p *fakePlexPlayer) SetShuffle(bool)                       {}
func (p *fakePlexPlayer) Play(tracks []player.Track, start int) { p.tracks, p.start = tracks, start }
func (p *fakePlexPlayer) Enqueue(tracks []player.Track)         { p.tracks = append(p.tracks, tracks...) }

func TestPlexPlayFetchesTheSongStartingFirst(t *testing.T) {
	px := &fakePlex{files: map[string]string{"2": "/cache/2.flac"}}
	p := &fakePlexPlayer{}
	ts := []plex.Track{{Key: "1", Title: "One", Thumb: "/t"}, {Key: "2", Title: "Two"}, {Key: "3"}, {Key: "4"}, {Key: "5"}}
	plexActions{px: px, p: p}.Play(ts, 1)
	if p.start != 1 || len(p.tracks) != 5 {
		t.Fatalf("played %d from %d", len(p.tracks), p.start)
	}
	if p.tracks[1].Path != "/cache/2.flac" || p.tracks[1].Pending() || !p.tracks[0].Pending() || p.tracks[0].PlexKey != "1" {
		t.Fatalf("tracks %+v", p.tracks)
	}
	if p.tracks[0].Cover != "https://plex.test/t" {
		t.Fatalf("cover %q", p.tracks[0].Cover)
	}
	if len(px.first) != 0 || !slices.Equal(px.ahead, []string{"3", "4"}) {
		t.Fatalf("first %q, ahead %q", px.first, px.ahead)
	}
	plexActions{px: px, p: p}.Play(ts, 0)
	if !slices.Equal(px.first, []string{"1"}) {
		t.Fatalf("first %q", px.first)
	}
}

func TestDownloadStateTellsPlexFromYouTube(t *testing.T) {
	px := &fakePlex{state: map[string]plex.FetchState{"7": plex.FetchRunning, "8": plex.FetchFailed}}
	a := &App{opts: Options{Plex: px}}
	if st, p := a.downloadState(player.Track{PlexKey: "7"}.WaitKey()); st != media.Downloading || p != 0.5 {
		t.Fatalf("running: %v %v", st, p)
	}
	if st, _ := a.downloadState("plex:8"); st != media.Failed {
		t.Fatalf("failed: %v", st)
	}
	if st, _ := a.downloadState("someVideo"); st != media.Queued {
		t.Fatalf("a YouTube song without downloads: %v", st)
	}
}
