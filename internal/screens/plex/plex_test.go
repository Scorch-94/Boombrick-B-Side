package plex

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ujjwal313/boombrick/internal/fixture"
	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/plex"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui/anim"
	"github.com/ujjwal313/boombrick/internal/ui/uitest"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

func TestMain(m *testing.M) { uitest.Main(m) }

type fakeSrc struct {
	st       plex.Status
	albums   []plex.Album
	artists  []plex.Artist
	tracks   []plex.Track
	results  plex.Results
	signIns  int
	signOuts int
	retries  int
}

func (f *fakeSrc) Status() plex.Status { return f.st }
func (f *fakeSrc) SignIn() {
	f.signIns++
	f.st = plex.Status{State: plex.SigningIn, Pin: &plex.Pin{Code: "AB12", Expires: time.Unix(600, 0)}, AuthURL: "https://app.plex.tv/auth#?code=AB12"}
}
func (f *fakeSrc) CancelSignIn() { f.st = plex.Status{} }
func (f *fakeSrc) SignOut()      { f.signOuts++; f.st = plex.Status{} }
func (f *fakeSrc) Retry()        { f.retries++ }
func (f *fakeSrc) Albums() ([]plex.Album, bool, error) {
	return f.albums, true, nil
}
func (f *fakeSrc) Recent() ([]plex.Album, bool, error)       { return f.albums[:1], true, nil }
func (f *fakeSrc) Artists() ([]plex.Artist, bool, error)     { return f.artists, true, nil }
func (f *fakeSrc) Playlists() ([]plex.Playlist, bool, error) { return nil, true, nil }
func (f *fakeSrc) ArtistAlbums(string) ([]plex.Album, bool, error) {
	return f.albums, true, nil
}
func (f *fakeSrc) Tracks(string) ([]plex.Track, bool, error)         { return f.tracks, true, nil }
func (f *fakeSrc) PlaylistTracks(string) ([]plex.Track, bool, error) { return f.tracks, true, nil }
func (f *fakeSrc) Search(q string) (plex.Results, bool, error)       { return f.results, true, nil }
func (f *fakeSrc) Picture(path string, px int) string {
	if path == "" {
		return ""
	}
	return "https://plex.test" + path
}
func (f *fakeSrc) Version() uint64 { return 1 }

type fakeActs struct {
	played []plex.Track
	start  int
	queued []plex.Track
}

func (a *fakeActs) Play(ts []plex.Track, start int) { a.played, a.start = ts, start }
func (a *fakeActs) Enqueue(ts []plex.Track)         { a.queued = append(a.queued, ts...) }

type fakePlayer struct{ st player.State }

func (p *fakePlayer) State() player.State { return p.st }

type fakeNav struct {
	stack  []screens.Screen
	toasts []string
}

func (n *fakeNav) Push(s screens.Screen) { n.stack = append(n.stack, s) }
func (n *fakeNav) Pop()                  { n.stack = n.stack[:len(n.stack)-1] }
func (n *fakeNav) Toast(msg string)      { n.toasts = append(n.toasts, msg) }

func sample() *fakeSrc {
	return &fakeSrc{
		st: plex.Status{State: plex.Ready, Account: "Julia", Server: "Home"},
		albums: []plex.Album{
			{Key: "21", Title: "Arrival", Artist: "ABBA", Year: 1976, Songs: 10, Thumb: "/a/21"},
			{Key: "20", Title: "Night Drive Theory", Artist: "Lumen Coast", Year: 2023, Songs: 12, Thumb: "/a/20"},
		},
		artists: []plex.Artist{{Key: "10", Title: "ABBA", Thumb: "/r/10"}},
		tracks: []plex.Track{
			{Key: "30", Title: "When I Kissed the Teacher", Artist: "ABBA", Album: "Arrival", Duration: 3 * time.Minute, Thumb: "/a/21"},
			{Key: "31", Title: "Dancing Queen", Artist: "ABBA", Album: "Arrival", Duration: 231 * time.Second, Thumb: "/a/21"},
		},
	}
}

func newEnv(src *fakeSrc) (*Env, *fakeNav, *fakeActs, *fakePlayer) {
	nav, acts, p := &fakeNav{}, &fakeActs{}, &fakePlayer{}
	return &Env{Nav: nav, Src: src, Acts: acts, Player: p}, nav, acts, p
}

// render draws s, and keeps the frame in $PLEX_SHOTS when it's set, to look at.
func render(t *testing.T, s screens.Screen, name string) *image.NRGBA {
	t.Helper()
	u, off := uitest.NewContext(t, theme.DeviceW, theme.DeviceH)
	uitest.WithCovers(u)
	u.Accent = theme.Derive(265, 0.12)
	u.Status = fixture.Status()
	u.Tabs.Shown = []int{widgets.TabHome, widgets.TabLibrary, widgets.TabRadio, widgets.TabPlex}
	now := time.Unix(0, 0)
	u.BeginFrame(now)
	s.Draw(u)
	u.BeginFrame(now.Add(anim.ArtFade))
	s.Draw(u)
	img := off.Image()
	if dir := os.Getenv("PLEX_SHOTS"); dir != "" {
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err == nil {
			png.Encode(f, img)
			f.Close()
		}
	}
	return img
}

func press(s screens.Screen, b input.Button) bool {
	return s.Handle(input.Event{Kind: input.Press, Button: b}, time.Unix(0, 0))
}

func TestSignedOutSignsIn(t *testing.T) {
	src := &fakeSrc{}
	e, nav, _, _ := newEnv(src)
	tab := NewTab(e)
	render(t, tab, "plex-signed-out")
	if !press(tab, input.A) || len(nav.stack) != 1 || src.signIns != 1 {
		t.Fatalf("A didn't start a sign-in: %d pages, %d sign-ins", len(nav.stack), src.signIns)
	}
	si := nav.stack[0]
	render(t, si, "plex-sign-in")
	// Once the code is entered the page closes by itself.
	src.st = plex.Status{State: plex.Connecting, Account: "Julia"}
	render(t, si, "plex-sign-in-done")
	if len(nav.stack) != 0 || len(nav.toasts) != 1 || nav.toasts[0] != "Signed in to Plex as Julia" {
		t.Fatalf("pages %d, toasts %q", len(nav.stack), nav.toasts)
	}
}

func TestTabBrowsesAndPlays(t *testing.T) {
	src := sample()
	e, nav, acts, p := newEnv(src)
	tab := NewTab(e)
	render(t, tab, "plex-albums")
	press(tab, input.Down)
	if !press(tab, input.A) || len(nav.stack) != 1 {
		t.Fatal("A didn't open the album")
	}
	pg := nav.stack[0]
	p.st = player.State{Queued: true, Track: player.Track{PlexKey: "31", Title: "Dancing Queen"}}
	render(t, pg, "plex-album")
	press(pg, input.Down)
	press(pg, input.A)
	if len(acts.played) != 2 || acts.start != 1 {
		t.Fatalf("played %d from %d", len(acts.played), acts.start)
	}
	press(pg, input.Y)
	if len(acts.queued) != 1 || acts.queued[0].Key != "31" {
		t.Fatalf("queued %+v", acts.queued)
	}
	nav.Pop()
	press(tab, input.R2)
	press(tab, input.R2)
	render(t, tab, "plex-artists")
	press(tab, input.A)
	if _, ok := nav.stack[0].(*ArtistPage); !ok {
		t.Fatalf("A on an artist opened %T", nav.stack[0])
	}
	render(t, nav.stack[0], "plex-artist")
	nav.Pop()
	press(tab, input.Select)
	render(t, nav.stack[0], "plex-account")
	press(nav.stack[0], input.A)
	if src.signOuts != 1 || len(nav.stack) != 0 {
		t.Fatal("A on the account page didn't sign out")
	}
}

func TestSearch(t *testing.T) {
	src := sample()
	src.results = plex.Results{Artists: src.artists, Albums: src.albums[:1], Tracks: src.tracks}
	e, _, acts, _ := newEnv(src)
	s := NewSearch(e)
	render(t, s, "plex-search-empty")
	for _, b := range []input.Button{input.A, input.A} { // types "a" twice
		press(s, b)
	}
	render(t, s, "plex-search")
	if !press(s, input.Y) {
		t.Fatal("Y didn't go to the results")
	}
	for range 2 {
		press(s, input.Down)
	}
	press(s, input.A) // the first song
	if len(acts.played) != 2 || acts.start != 0 {
		t.Fatalf("played %d from %d", len(acts.played), acts.start)
	}
}

func TestNoServer(t *testing.T) {
	src := &fakeSrc{st: plex.Status{State: plex.NoServer, Err: plex.ErrUnreachable}}
	e, _, _, _ := newEnv(src)
	tab := NewTab(e)
	render(t, tab, "plex-no-server")
	press(tab, input.X)
	if src.retries != 1 {
		t.Fatal("X didn't retry")
	}
}
