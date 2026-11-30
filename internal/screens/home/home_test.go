package home

import (
	"fmt"
	"github.com/ujjwal313/boombrick/internal/ui"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ujjwal313/boombrick/internal/fixture"
	"github.com/ujjwal313/boombrick/internal/library"
	"github.com/ujjwal313/boombrick/internal/media"
	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/radio"
	"github.com/ujjwal313/boombrick/internal/resume"
	"github.com/ujjwal313/boombrick/internal/spotify"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui/anim"
	"github.com/ujjwal313/boombrick/internal/ui/uitest"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

func TestMain(m *testing.M) { uitest.Main(m) }

// Each of Home's hint sets fits the bar.
func TestHintsFit(t *testing.T) {
	u, _ := uitest.NewContext(t, 64, 64)
	check := func(name string, h *Home) {
		t.Helper()
		if w := widgets.HintsWidth(u, h.hints()); w > widgets.MaxHintsWidth {
			t.Errorf("%s hints are %.1f wide, more than %.1f", name, w, widgets.MaxHintsWidth)
		}
	}
	h := New(fixture.Home())
	for _, row := range []int{0, 2} {
		h.row = row
		check(fmt.Sprintf("row %d", row), h)
	}
	rows := []fixture.Row{{Title: "Recently added", Items: []fixture.Item{{Title: "A", Play: func() {}, Queue: func() {}}}}}
	check("playable", func() *Home { h := New(nil); h.SetRows(rows); return h }())
	check("unset", New(nil))
	empty := New(nil)
	empty.SetRows(nil)
	check("empty", empty)
}

func TestHintsFollowTheFocusedItem(t *testing.T) {
	keys := func(h *Home) string {
		var s []string
		for _, hint := range h.hints() {
			s = append(s, hint.Key)
		}
		return strings.Join(s, " ")
	}
	h := New(nil)
	if got := keys(h); got != "L1/R1" {
		t.Fatalf("unset hints %q", got)
	}
	h.SetRows(nil)
	if got := keys(h); got != "Y L1/R1" {
		t.Fatalf("empty hints %q", got)
	}
	h.SetRows([]fixture.Row{{Title: "R", Items: []fixture.Item{{Title: "A", Play: func() {}}}}})
	if got := keys(h); got != "A L1/R1" {
		t.Fatalf("no Queue func: hints %q", got)
	}
	h.SetRows([]fixture.Row{{Title: "R", Items: []fixture.Item{{Title: "A", Play: func() {}, Queue: func() {}}}}})
	if got := keys(h); got != "A Y L1/R1" {
		t.Fatalf("playable hints %q", got)
	}
}

// A rescan that empties the library and then refills it doesn't leave the old
// scroll behind.
func TestSetRowsResetsScroll(t *testing.T) {
	h := New(fixture.Home())
	render(t, h, t0)
	h.Handle(press(input.Down), t0)
	h.Handle(press(input.Down), t0)
	render(t, h, t0.Add(anim.Focus))
	if h.scroll.Target() == 0 {
		t.Fatal("scroll should have moved down")
	}
	h.SetRows(nil)
	if got := h.scroll.Target(); got != 0 {
		t.Fatalf("scroll target %v after emptying, want 0", got)
	}
	h.SetRows(fixture.Home()[:2])
	h.Handle(press(input.Down), t0)
	now := t0.Add(2 * anim.Focus)
	render(t, h, now)
	if got := h.scroll.Target(); got != h.tops[1] || h.tops[1] == 0 {
		t.Fatalf("scroll target %v after refilling, want the second row's heading %v", got, h.tops[1])
	}
}

// A reload that adds or reorders rows leaves focus on the same album, in view.
func TestSetRowsKeepsFocusOnTheSameItem(t *testing.T) {
	item := func(title string) fixture.Item { return fixture.Item{Title: title, Subtitle: "Artist"} }
	items := func(titles ...string) []fixture.Item {
		var its []fixture.Item
		for _, s := range titles {
			its = append(its, item(s))
		}
		return its
	}
	recent := fixture.Row{Title: "Recently added", Items: items("One", "Two", "Three")}
	h := New(nil)
	h.SetRows([]fixture.Row{recent})
	h.Handle(press(input.Right), t0)
	h.Handle(press(input.Right), t0) // Three
	cont := fixture.Row{Title: "Continue listening", Items: items("Two")}
	recent.Items = items("New", "One", "Two", "Three")
	h.SetRows([]fixture.Row{cont, recent})
	if h.row != 1 || h.col != 3 {
		t.Fatalf("focus moved to row %d col %d, want row 1 col 3 (Recently added, Three)", h.row, h.col)
	}
	inView(t, h)
	h.SetRows([]fixture.Row{{Title: "Recently added", Items: items("X", "Y")}})
	if h.row != 0 || h.col != 1 {
		t.Fatalf("focus at row %d col %d, want it clamped to 0, 1", h.row, h.col)
	}
	inView(t, h)

	// Scrolled to the end of a long row, then the album focused moves to the
	// front of it: the row scrolls back.
	h.SetRows([]fixture.Row{{Title: "Recently added", Items: items("A", "B", "C", "D", "E", "F", "G", "H")}})
	for range 7 {
		h.Handle(press(input.Right), t0)
	}
	if h.offsets[0].Target() <= 0 {
		t.Fatal("the row should have scrolled to its last item")
	}
	h.SetRows([]fixture.Row{
		{Title: "Recently added", Items: items("H", "Z")},
		{Title: "Continue listening", Items: items("A", "B", "C", "D", "E", "F", "G")},
	})
	if h.row != 0 || h.col != 0 {
		t.Fatalf("focus at row %d col %d, want 0, 0 (H)", h.row, h.col)
	}
	inView(t, h)
	if got := h.offsets[0].Target(); got != 0 {
		t.Fatalf("the row fits, but its offset is %v", got)
	}

	// The album focused moves along the row, past its right-hand end.
	h = New(nil)
	h.SetRows([]fixture.Row{{Title: "Recently added", Items: items("A", "B", "C", "D", "E", "F", "G", "H")}})
	h.Handle(press(input.Right), t0)
	h.Handle(press(input.Right), t0) // C
	h.SetRows([]fixture.Row{{Title: "Recently added", Items: items("X", "Y", "Z", "W", "V", "A", "B", "C")}})
	if h.row != 0 || h.col != 7 {
		t.Fatalf("focus at row %d col %d, want 0, 7 (C)", h.row, h.col)
	}
	inView(t, h)
}

// A row kept by title is clamped to how far it can now scroll, though focus
// is elsewhere.
func TestSetRowsClampsOtherRowsOffsets(t *testing.T) {
	item := func(title string) fixture.Item { return fixture.Item{Title: title, Subtitle: "Artist"} }
	long := fixture.Row{Title: "Recently added"}
	for _, s := range []string{"A", "B", "C", "D", "E", "F", "G", "H"} {
		long.Items = append(long.Items, item(s))
	}
	cont := fixture.Row{Title: "Continue listening", Items: []fixture.Item{item("X")}}
	h := New(nil)
	h.SetRows([]fixture.Row{cont, long})
	h.Handle(press(input.Down), t0)
	for range 7 {
		h.Handle(press(input.Right), t0)
	}
	h.Handle(press(input.Up), t0)
	long.Items = long.Items[:2]
	h.SetRows([]fixture.Row{cont, long})
	if got := h.offsets[1].Target(); got != 0 {
		t.Fatalf("Recently added now fits but stays scrolled to %v", got)
	}
}

// inView fails unless the focused item lies between the side paddings.
func inView(t *testing.T, h *Home) {
	t.Helper()
	size, gap := itemSize(h.rows[h.row])
	x := side + float64(h.col)*(size+gap) - h.offsets[h.row].Target()
	if x < side-1e-6 || x+size > theme.ScreenW-side+1e-6 {
		t.Fatalf("the focused item (row %d col %d) is at x %.1f to %.1f, out of view", h.row, h.col, x, x+size)
	}
}

var t0 = time.Unix(1000, 0)

func press(b input.Button) input.Event { return input.Event{Button: b, Kind: input.Press} }

func render(t *testing.T, h *Home, now time.Time) *image.NRGBA {
	t.Helper()
	u, off := uitest.NewContext(t, theme.DeviceW, theme.DeviceH)
	u.Accent = theme.Derive(fixture.PlayingHue, fixture.PlayingChroma)
	u.Status = fixture.Status()
	u.Now = now
	h.Draw(u)
	return off.Image()
}

// Frame 01a: focus on the first Continue listening card.
func TestFirstCardFocused(t *testing.T) {
	uitest.Golden(t, "home-01a", render(t, New(fixture.Home()), t0))
}

// Frame 01b: D-pad right moves the ring and scale to the next card in 120 ms.
func TestFocusMovesRight(t *testing.T) {
	h := New(fixture.Home())
	render(t, h, t0)
	if !h.Handle(press(input.Right), t0) {
		t.Fatal("Right should move focus")
	}
	if !h.Animating(t0.Add(anim.Focus / 2)) {
		t.Fatal("focus should be animating halfway through")
	}
	end := t0.Add(anim.Focus)
	if h.Animating(end) {
		t.Fatal("focus animation should end after anim.Focus")
	}
	uitest.Golden(t, "home-01b", render(t, h, end))
}

// Frame 01c: after moving down twice the focused row sits under the tabs.
func TestFocusedRowScrollsUnderTabs(t *testing.T) {
	h := New(fixture.Home())
	render(t, h, t0)
	for _, b := range []input.Button{input.Right, input.Down, input.Down} {
		h.Handle(press(b), t0)
	}
	if h.row != 2 || h.col != 1 {
		t.Fatalf("focus = row %d col %d, want 2, 1", h.row, h.col)
	}
	if got := h.scroll.Target(); got <= 0 || got > h.tops[2] {
		t.Fatalf("scroll target = %v, want (0, %v]", got, h.tops[2])
	}
	uitest.Golden(t, "home-01c", render(t, h, t0.Add(anim.Focus)))
}

// The last row snaps under the tabs like the others, so its focused tile,
// scaled and ringed, is never clipped by the hint bar.
func TestLastRowScrollsUnderTabs(t *testing.T) {
	h := New(fixture.Home())
	render(t, h, t0)
	last := len(h.rows) - 1
	for i := 0; i < last; i++ {
		h.Handle(press(input.Down), t0)
	}
	if got, want := h.scroll.Target(), h.tops[last]; got != want {
		t.Fatalf("scroll target = %v, want %v (heading under the tabs)", got, want)
	}
}

func TestFocusStaysInBounds(t *testing.T) {
	h := New(fixture.Home())
	if h.Handle(press(input.Left), t0) || h.Handle(press(input.Up), t0) {
		t.Fatal("moving off the first card should do nothing")
	}
	for i := 0; i < 5; i++ {
		h.Handle(press(input.Right), t0)
	}
	if h.col != 3 {
		t.Fatalf("col = %d, want 3 (four cards)", h.col)
	}
	h.Handle(press(input.Down), t0)  // Downloads has five tiles
	h.Handle(press(input.Right), t0) // to the fifth
	h.Handle(press(input.Down), t0)  // Spotify playlists has four cards
	if h.row != 2 || h.col != 3 {
		t.Fatalf("focus = %d,%d, want 2,3 (column clamped)", h.row, h.col)
	}
}

// A frame drawn again allocates nothing: no closure per item, no focus
// strength for items that never had focus, no hint bar.
func TestDrawingAgainAllocatesNothing(t *testing.T) {
	u, _ := uitest.NewContext(t, theme.DeviceW, theme.DeviceH)
	u.Accent = theme.Derive(fixture.PlayingHue, fixture.PlayingChroma)
	u.Status = fixture.Status()
	u.Now = t0
	h := New(fixture.Home())
	h.Draw(u)
	if n := testing.AllocsPerRun(10, func() { h.Draw(u) }); n != 0 {
		t.Fatalf("a frame allocates %v times", n)
	}
}

// Only the focused item and the one focus left, still fading out, keep a
// focus strength.
func TestFadedFocusIsForgotten(t *testing.T) {
	h := New(fixture.Home())
	at := t0
	for range 3 {
		h.Handle(press(input.Right), at)
		at = at.Add(anim.Focus)
	}
	if len(h.focus) != 2 {
		t.Fatalf("%d items keep a focus strength", len(h.focus))
	}
}

// covers records the albums whose covers are asked for, and has none.
type covers map[string]bool

func (c covers) Cover(cv media.Cover, _ int) (*image.NRGBA, bool) {
	c[cv.Album] = true
	return nil, false
}

func (c covers) Backdrop(media.Cover) (*image.NRGBA, bool) { return nil, true }

// Items out of view, off the side of their row or in a row scrolled away,
// aren't drawn.
func TestItemsOutOfViewArentDrawn(t *testing.T) {
	var rows []fixture.Row
	for r := range 6 {
		var items []fixture.Item
		for i := range maxRecent {
			name := fmt.Sprintf("%d-%d", r, i)
			items = append(items, fixture.Item{Title: name, Art: widgets.ArtSpec{Cover: media.Cover{Album: name}}})
		}
		rows = append(rows, fixture.Row{Title: fmt.Sprint(r), Cards: true, Items: items})
	}
	u, _ := uitest.NewContext(t, theme.DeviceW, theme.DeviceH)
	asked := covers{}
	u.Covers = asked
	u.Now = t0
	New(rows).Draw(u)
	for _, album := range []string{"0-0", "0-3", "1-0"} {
		if !asked[album] {
			t.Errorf("%s, in view, wasn't drawn", album)
		}
	}
	for _, album := range []string{"0-5", "0-11", "5-0"} {
		if asked[album] {
			t.Errorf("%s, out of view, was drawn", album)
		}
	}
}

// A row scrolls sideways just enough to bring the focused card between the
// side paddings; the first cards don't move it.
func TestRowScrollsSideways(t *testing.T) {
	h := New(fixture.Home())
	h.Handle(press(input.Right), t0)
	h.Handle(press(input.Right), t0)
	if got := h.offsets[0].Target(); got != 0 {
		t.Fatalf("offset on the third card = %v, want 0", got)
	}
	h.Handle(press(input.Right), t0)
	want := float64(3*(cardSize+cardGap)+cardSize) - (theme.ScreenW - 2*side)
	if got := h.offsets[0].Target(); math.Abs(got-want) > 1e-6 {
		t.Fatalf("offset on the fourth card = %v, want %v", got, want)
	}
	if !h.Animating(t0.Add(anim.Focus / 2)) {
		t.Fatal("the row should be scrolling halfway through")
	}
	if h.Animating(t0.Add(anim.Focus)) {
		t.Fatal("the row should stop scrolling after anim.Focus")
	}
	for i := 0; i < 3; i++ {
		h.Handle(press(input.Left), t0)
	}
	if got := h.offsets[0].Target(); got != 0 {
		t.Fatalf("offset back on the first card = %v, want 0", got)
	}
}

// Rows keep their sideways position when focus leaves and comes back.
func TestRowsRememberTheirOffset(t *testing.T) {
	h := New(fixture.Home())
	for i := 0; i < 3; i++ {
		h.Handle(press(input.Right), t0)
	}
	want := h.offsets[0].Target()
	if want <= 0 {
		t.Fatalf("offset on the fourth card = %v, want > 0", want)
	}
	for _, b := range []input.Button{input.Left, input.Left, input.Down, input.Up} {
		h.Handle(press(b), t0)
	}
	if h.row != 0 || h.col != 1 {
		t.Fatalf("focus = %d,%d, want 0,1", h.row, h.col)
	}
	if got := h.offsets[0].Target(); got != want {
		t.Fatalf("offset after leaving and returning = %v, want %v", got, want)
	}
}

// The fourth Continue listening card, scrolled into view.
func TestScrolledRowGolden(t *testing.T) {
	h := New(fixture.Home())
	render(t, h, t0)
	for i := 0; i < 3; i++ {
		h.Handle(press(input.Right), t0)
	}
	uitest.Golden(t, "home-scrolled", render(t, h, t0.Add(anim.Focus)))
}

func TestAPlaysTheFocusedItem(t *testing.T) {
	played := 0
	rows := fixture.Home()
	rows[0].Items[0].Play = func() { played++ }
	rows[0].Items[0].Queue = func() {}
	h := New(rows)
	if !h.Handle(press(input.A), t0) || played != 1 {
		t.Fatalf("A on a playable item: played %d", played)
	}
	h.Handle(press(input.Right), t0)
	if h.Handle(press(input.A), t0) {
		t.Fatal("A on sample content should do nothing")
	}
	if got := h.hints(); len(got) != 5 {
		t.Fatalf("sample item hints = %v", got)
	}
	h.Handle(press(input.Left), t0)
	if got := h.hints(); len(got) != 3 || got[0].Label != "Play" || got[1].Label != "Add to queue" {
		t.Fatalf("playable item hints = %v, want A Play, Y Add to queue and L1/R1 Tabs", got)
	}
}

func TestAlbumRow(t *testing.T) {
	if _, ok := AlbumRow(nil, nil, nil); ok {
		t.Fatal("no albums should give no row")
	}
	albums := []*library.Album{{Artist: "Odalys", Title: "Copper Season"}, {Artist: "Kenji Arata", Title: "Afterhours"}}
	var got, queued []string
	row, ok := AlbumRow(albums, func(a *library.Album) { got = append(got, a.Title) },
		func(a *library.Album) { queued = append(queued, a.Title) })
	if !ok || row.Title != "Recently added" || row.Meta != "2 albums" || len(row.Items) != 2 {
		t.Fatalf("row = %+v", row)
	}
	row.Items[1].Play()
	if len(got) != 1 || got[0] != "Afterhours" {
		t.Fatalf("Play started %v", got)
	}
	row.Items[0].Queue()
	if len(queued) != 1 || queued[0] != "Copper Season" {
		t.Fatalf("Queue added %v", queued)
	}
	one, _ := AlbumRow(albums[:1], nil, nil)
	if one.Meta != "1 album" {
		t.Fatalf("meta for one album = %q", one.Meta)
	}
}

func TestSetRowsKeepsFocusInBounds(t *testing.T) {
	h := New(fixture.Home())
	render(t, h, t0)
	for i := 0; i < 3; i++ {
		h.Handle(press(input.Down), t0)
	}
	h.SetRows(fixture.Home()[:2])
	if h.row != 1 {
		t.Fatalf("row = %d after dropping two rows, want 1", h.row)
	}
	render(t, h, t0.Add(anim.Focus))
	if got := h.scroll.Target(); got != h.tops[1] {
		t.Fatalf("scroll target %v, want the focused row's heading %v", got, h.tops[1])
	}
}

func TestReleaseDoesNothing(t *testing.T) {
	h := New(fixture.Home())
	if h.Handle(input.Event{Button: input.Right, Kind: input.Release}, t0) {
		t.Fatal("a release should not move focus")
	}
}

// Podcast episodes started on Spotify join Continue listening, by when
// each was last played: those played through, not started, or not hosted
// by Spotify don't.
func TestContinueRowEpisodes(t *testing.T) {
	ix := library.NewIndex([]library.Album{
		{Artist: "Odalys", Title: "Copper Season", Tracks: []library.Track{{Path: "/a/1"}, {Path: "/a/2"}}},
	})
	t0 := time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC)
	progress := []resume.Progress{{Artist: "Odalys", Album: "Copper Season", Path: "/a/2", Fraction: 0.7, Updated: t0}}
	ep := func(id string, at time.Duration, pos int64) spotify.Episode {
		return spotify.Episode{ID: id, Title: "Ep " + id, Show: "Night Owls", Cover: "https://i.scdn.co/image/" + id,
			Duration: 60_000, Position: pos, PlayedAt: t0.Add(at).Unix()}
	}
	newer, older := ep("new", time.Hour, 15_000), ep("old", -time.Hour, 30_000)
	done := ep("done", 2*time.Hour, 30_000)
	done.Finished = true
	ext := ep("ext", 3*time.Hour, 30_000)
	ext.External = true
	var played, queued []string
	row, ok := ContinueRow(progress, ix, func(*library.Album, int, int64) {}, nil, Episodes{
		List:  []spotify.Episode{older, done, ext, ep("unstarted", 4*time.Hour, 0), newer},
		Play:  func(e spotify.Episode) { played = append(played, e.ID) },
		Queue: func(e spotify.Episode) { queued = append(queued, e.ID) },
	})
	if !ok || len(row.Items) != 3 || row.Meta != "3 in progress" {
		t.Fatalf("row %+v", row)
	}
	var titles []string
	for _, it := range row.Items {
		titles = append(titles, it.Title)
	}
	if !slices.Equal(titles, []string{"Ep new", "Copper Season", "Ep old"}) {
		t.Fatalf("order %v, want the latest played first", titles)
	}
	if it := row.Items[0]; it.Subtitle != "Night Owls" || it.Source != media.Spotify || it.Progress != 0.25 ||
		it.Art.Cover.URL == "" {
		t.Fatalf("episode card %+v", it)
	}
	row.Items[0].Play()
	row.Items[2].Queue()
	if !slices.Equal(played, []string{"new"}) || !slices.Equal(queued, []string{"old"}) {
		t.Fatalf("played %v, queued %v", played, queued)
	}
	rows := append([]fixture.Row{row}, fixture.Home()[1:]...)
	uitest.Golden(t, "home-continue-episodes", render(t, New(rows), time.Unix(1000, 0)))
}

func TestContinueRow(t *testing.T) {
	ix := library.NewIndex([]library.Album{
		{Artist: "Odalys", Title: "Copper Season", Tracks: []library.Track{{Path: "/a/1"}, {Path: "/a/2"}}},
	})
	progress := []resume.Progress{
		{Artist: "Gone", Album: "Deleted", Path: "/g/1", Fraction: 0.5}, // no longer in the library
		{Artist: "Odalys", Album: "Copper Season", Path: "/a/2", Frame: 4800, Fraction: 0.7},
	}
	var gotAlbum *library.Album
	var gotTrack int
	var gotFrame int64
	row, ok := ContinueRow(progress, ix, func(a *library.Album, track int, frame int64) {
		gotAlbum, gotTrack, gotFrame = a, track, frame
	}, nil, Episodes{})
	if !ok || row.Title != "Continue listening" || row.Meta != "1 in progress" || len(row.Items) != 1 || !row.Continue {
		t.Fatalf("row = %+v", row)
	}
	if it := row.Items[0]; it.Progress != 0.7 || it.Title != "Copper Season" {
		t.Fatalf("item = %+v", it)
	}
	row.Items[0].Play()
	if gotAlbum != ix.Recent[0] || gotTrack != 1 || gotFrame != 4800 {
		t.Fatalf("Play resumed %v track %d at %d", gotAlbum, gotTrack, gotFrame)
	}
	if _, ok := ContinueRow(nil, ix, nil, nil, Episodes{}); ok {
		t.Fatal("nothing in progress gives no row")
	}
}

// An album renamed since it was played, as when a rescan takes "(Disc 1)" off
// its name, is found by its file, and shows once however many names it was
// played under: as most recently played.
func TestContinueRowFindsARenamedAlbum(t *testing.T) {
	ix := library.NewIndex([]library.Album{
		{Artist: "Odalys", Title: "Copper Season", Tracks: []library.Track{{Path: "/a/1"}, {Path: "/a/2"}}},
	})
	progress := []resume.Progress{
		{Artist: "Odalys", Album: "Copper Season (Disc 1)", Path: "/a/2", Frame: 4800, Fraction: 0.7},
		{Artist: "Odalys", Album: "Copper Season", Path: "/a/1", Fraction: 0.2},
	}
	var gotTrack int
	row, ok := ContinueRow(progress, ix, func(a *library.Album, track int, frame int64) { gotTrack = track }, nil, Episodes{})
	if !ok || len(row.Items) != 1 || row.Items[0].Progress != 0.7 || row.Items[0].Title != "Copper Season" {
		t.Fatalf("row = %+v", row)
	}
	if row.Items[0].Play(); gotTrack != 1 {
		t.Fatalf("Play resumed track %d, want 1", gotTrack)
	}
}

func TestYQueuesTheFocusedItem(t *testing.T) {
	queued := 0
	rows := fixture.Home()
	rows[0].Items[0].Queue = func() { queued++ }
	h := New(rows)
	if !h.Handle(press(input.Y), t0) || queued != 1 {
		t.Fatal("Y should queue the focused item")
	}
}

// While the first scan runs with nothing indexed, Home says the music is
// being read, with only the tab hint, until rows arrive.
func TestHomeWhileReading(t *testing.T) {
	h := New(nil)
	scans := 0
	h.SetEmpty("/mnt/SDCARD/Music", func() { scans++ })
	h.SetReading()
	uitest.Golden(t, "home-reading", render(t, h, t0))
	if got := h.hints(); len(got) != 1 || got[0].Key != "L1/R1" {
		t.Fatalf("hints while reading = %v, want only L1/R1 Tabs", got)
	}
	if h.Handle(press(input.Y), t0) || scans != 0 {
		t.Fatal("Y while reading should not rescan")
	}
	h.SetRows(nil)
	if got := h.hints(); len(got) != 2 || got[0].Key != "Y" {
		t.Fatalf("hints once the library is known to be empty = %v", got)
	}
}

func TestHomeBeforeLoadAndEmpty(t *testing.T) {
	h := New(nil)
	if h.Handle(press(input.Down), t0) || h.Handle(press(input.Y), t0) {
		t.Fatal("before rows are set, Home ignores input")
	}
	render(t, h, t0) // chrome only; must not panic
	scans := 0
	h.SetEmpty("/mnt/SDCARD/Music", func() { scans++ })
	h.SetRows([]fixture.Row{{Title: "Recently added"}}) // a row with no items is dropped
	uitest.Golden(t, "home-empty", render(t, h, t0))
	if !h.Handle(press(input.Y), t0) || scans != 1 {
		t.Fatal("Y on the empty Home rescans")
	}
}

// Spotify playlists starts with Liked Songs; each card opens its page.
func TestSpotifyRow(t *testing.T) {
	if _, ok := SpotifyRow(nil, nil, nil); ok {
		t.Fatal("a row with no playlists kept")
	}
	pls := []spotify.Playlist{
		{URI: "spotify:playlist:37i9dQZF1DX76Wlfdnj7AP", Name: "This Is Eminem", Owner: "Spotify", Count: 50},
		{URI: "spotify:playlist:5ABHKGoOzxkaa28ttQV9sE", Name: "Road trip", Owner: "Ujjwal", Count: 1},
	}
	var opened, imported []string
	row, ok := SpotifyRow(pls, func(p spotify.Playlist) { opened = append(opened, p.Name) },
		func(p spotify.Playlist) { imported = append(imported, p.URI) })
	if !ok || row.Meta != "2 playlists" || !row.Spotify || len(row.Items) != 3 {
		t.Fatalf("row %+v", row)
	}
	if it := row.Items[0]; it.Title != "Liked Songs" || it.Art.Glyph != "♥" {
		t.Fatalf("first card %+v", it)
	}
	if row.Items[1].Subtitle != "50 songs" || row.Items[2].Subtitle != "1 song" {
		t.Fatalf("subtitles %q, %q", row.Items[1].Subtitle, row.Items[2].Subtitle)
	}
	for _, it := range row.Items {
		it.Play()
	}
	if strings.Join(opened, ",") != "Liked Songs,This Is Eminem,Road trip" {
		t.Fatalf("opened %v", opened)
	}
	h := New([]fixture.Row{row})
	if got := h.hints(); got[0].Label != "Open" || got[1].Key != "X" {
		t.Fatalf("hints %v", got)
	}
	h.Handle(input.Event{Button: input.X, Kind: input.Press}, time.Time{})
	if strings.Join(imported, ",") != spotify.LikedURI {
		t.Fatalf("X imported %v", imported)
	}
}

func TestRadioRow(t *testing.T) {
	if _, ok := RadioRow(nil, nil); ok {
		t.Fatal("a row with no stations kept")
	}
	saved := []radio.Station{
		{ID: "a", Name: "Vividh Bharati", URL: "http://x/a", Country: "India"},
		{ID: "b", Name: "Radio Swiss Jazz", URL: "http://x/b", Country: "Switzerland"},
	}
	var played []int
	row, ok := RadioRow(saved, func(i int) { played = append(played, i) })
	if !ok || row.Title != "Radio" || row.Meta != "2 stations" || !row.Cards || len(row.Items) != 2 {
		t.Fatalf("row %+v", row)
	}
	if it := row.Items[1]; it.Title != "Radio Swiss Jazz" || it.Subtitle != "Switzerland" || it.Import != nil || it.Queue != nil {
		t.Fatalf("second card %+v", it)
	}
	for _, it := range row.Items {
		it.Play()
	}
	if len(played) != 2 || played[0] != 0 || played[1] != 1 {
		t.Fatalf("played %v", played)
	}
	if one, _ := RadioRow(saved[:1], func(int) {}); one.Meta != "1 station" {
		t.Fatalf("meta %q", one.Meta)
	}
	h := New([]fixture.Row{row})
	got := h.hints()
	if len(got) != 2 || got[0].Key != "A" || got[0].Label != "Play" || got[1].Key != "L1/R1" || got[1].Label != "Tabs" {
		t.Fatalf("hints %v", got)
	}
}

func TestRadioRowGolden(t *testing.T) {
	saved := []radio.Station{
		{ID: "a", Name: "Vividh Bharati", URL: "http://x/a", Country: "India"},
		{ID: "b", Name: "Radio Swiss Jazz", URL: "http://x/b", Country: "Switzerland"},
		{ID: "c", Name: "NTS 1", URL: "http://x/c", Country: "United Kingdom"},
	}
	row, _ := RadioRow(saved, func(int) {})
	rows := fixture.Home()
	rows = append([]fixture.Row{rows[0]}, row)
	h := New(rows)
	render(t, h, t0)
	h.Handle(press(input.Down), t0)
	uitest.Golden(t, "home-radio-row", render(t, h, t0.Add(anim.Focus)))
}

// Random albums picks six, keeps them while the app runs, even as the
// library comes in again, replaces one that's gone, and picks others with
// another seed, as the next launch has.
func TestRandomAlbums(t *testing.T) {
	var albums []library.Album
	for i := range 20 {
		albums = append(albums, library.Album{Artist: fmt.Sprintf("Artist %d", i), Title: fmt.Sprintf("Album %02d", i),
			Tracks: []library.Track{{Path: fmt.Sprintf("/m/%d/1.flac", i)}}})
	}
	ix := library.NewIndex(albums)
	p := NewRandomPicks(1)
	first := p.From(ix)
	if len(first) != maxRandom {
		t.Fatalf("%d picks", len(first))
	}
	titles := func(as []*library.Album) []string {
		var out []string
		for _, a := range as {
			out = append(out, a.Title)
		}
		return out
	}
	if again := p.From(library.NewIndex(albums)); !slices.Equal(titles(again), titles(first)) {
		t.Fatalf("picks changed as the library came in again: %v, then %v", titles(first), titles(again))
	}
	var fewer []library.Album
	for _, a := range albums {
		if a.Title != first[2].Title {
			fewer = append(fewer, a)
		}
	}
	after := p.From(library.NewIndex(fewer))
	if len(after) != maxRandom || slices.Contains(titles(after), first[2].Title) ||
		!slices.Equal(titles(after)[:2], titles(first)[:2]) {
		t.Fatalf("after a removal %v, from %v", titles(after), titles(first))
	}
	if other := NewRandomPicks(2).From(ix); slices.Equal(titles(other), titles(first)) {
		t.Fatal("another launch picked the same albums")
	}
	if small := NewRandomPicks(3).From(library.NewIndex(albums[:3])); len(small) != 3 {
		t.Fatalf("a library of 3 gave %d picks", len(small))
	}
	var played string
	row, ok := RandomRow(first, func(a *library.Album) { played = a.Title }, nil)
	if !ok || row.Title != "Random albums" || len(row.Items) != maxRandom || !row.Cards ||
		row.Items[0].Title != first[0].Title || row.Items[0].Subtitle != first[0].Artist {
		t.Fatalf("row %+v: captioned cards, each album over its artist", row)
	}
	h := New(nil)
	h.SetRows([]fixture.Row{row})
	uitest.Golden(t, "home-random", render(t, h, t0.Add(anim.Focus)))
	row.Items[0].Play()
	if played != first[0].Title {
		t.Fatalf("played %q", played)
	}
	if _, ok := RandomRow(nil, nil, nil); ok {
		t.Fatal("no albums, no row")
	}
}

// Playlists opens a playlist's page with A and queues it with Y; Podcasts
// opens a show. Both say Open.
func TestPlaylistsAndPodcastsRows(t *testing.T) {
	song := &library.Track{Path: "/m/a/1.flac", Title: "Neon", Album: "Neon"}
	pls := []*library.Playlist{
		{Name: "Late Drive", Entries: []library.PlaylistEntry{{Song: song}, {Stream: &library.StreamSong{SpotifyID: "x"}}},
			Songs: []*library.Track{song}},
		{Name: "Empty"},
	}
	var opened, queued, shown []string
	row, ok := PlaylistsRow(pls, func(p *library.Playlist) { opened = append(opened, p.Name) },
		func(p *library.Playlist) { queued = append(queued, p.Name) })
	if !ok || row.Title != "Playlists" || row.Meta != "2 playlists" || row.Items[0].Subtitle != "2 songs" ||
		row.Items[1].Queue != nil {
		t.Fatalf("row %+v", row)
	}
	shows := []spotify.Show{{URI: "spotify:show:a", Name: "Night Shift", Publisher: "Low Tide"}}
	pod, ok := PodcastsRow(shows, func(s spotify.Show) { shown = append(shown, s.Name) })
	if !ok || pod.Meta != "1 show" || pod.Items[0].Subtitle != "Low Tide" {
		t.Fatalf("podcasts %+v", pod)
	}
	if _, ok := PodcastsRow(nil, nil); ok {
		t.Fatal("a Podcasts row with no shows")
	}
	h := New(nil)
	h.SetRows([]fixture.Row{row, pod})
	if hs := h.hints(); hs[0].Label != "Open" || hs[1].Key != "Y" {
		t.Fatalf("hints %v on a playlist", hs)
	}
	h.Handle(press(input.A), t0)
	h.Handle(press(input.Y), t0)
	h.Handle(press(input.Down), t0)
	h.Handle(press(input.A), t0)
	if !slices.Equal(opened, []string{"Late Drive"}) || !slices.Equal(queued, []string{"Late Drive"}) ||
		!slices.Equal(shown, []string{"Night Shift"}) {
		t.Fatalf("opened %v, queued %v, shows %v", opened, queued, shown)
	}
}

// With every section switched off, Home says so, and Y doesn't rescan.
func TestAllSectionsOff(t *testing.T) {
	h := New(nil)
	rescans := 0
	h.SetEmpty("/mnt/SDCARD/Music", func() { rescans++ })
	h.SetAllOff(true)
	h.SetRows(nil)
	if hs := h.hints(); !slices.Equal(hs, tabHints) {
		t.Fatalf("hints %v", hs)
	}
	h.Handle(press(input.Y), t0)
	if rescans != 0 {
		t.Fatal("Y rescanned")
	}
	uitest.Golden(t, "home-all-off", render(t, h, t0))
}

// Shuffle all songs is one card: A shuffles every song, Y queues them.
func TestShuffleRow(t *testing.T) {
	if _, ok := ShuffleRow(0, nil, nil); ok {
		t.Fatal("a Shuffle row with no songs")
	}
	played, queued := 0, 0
	row, ok := ShuffleRow(1234, func() { played++ }, func() { queued++ })
	if !ok || row.Meta != "1,234 songs" || len(row.Items) != 1 || row.Items[0].Title != "All songs" {
		t.Fatalf("row %+v", row)
	}
	h := New(nil)
	h.SetRows([]fixture.Row{row})
	h.Handle(press(input.A), t0)
	h.Handle(press(input.Y), t0)
	if hs := h.hints(); hs[0].Label != "Shuffle" {
		t.Fatalf("hints %v", hs)
	}
	if played != 1 || queued != 1 {
		t.Fatalf("played %d, queued %d", played, queued)
	}
	uitest.Golden(t, "home-shuffle", render(t, h, t0.Add(anim.Focus)))
}

// Random albums picks albums of three songs or more before singles, which
// come in only to make up the row.
func TestRandomAlbumsPreferFullOnes(t *testing.T) {
	var albums []library.Album
	tracks := func(n, i int) []library.Track {
		var ts []library.Track
		for j := range n {
			ts = append(ts, library.Track{Path: fmt.Sprintf("/m/%d/%d.flac", i, j)})
		}
		return ts
	}
	for i := range 40 {
		n := 1
		if i%10 == 0 {
			n = 3 + i/10 // four full albums among 36 singles
		}
		albums = append(albums, library.Album{Artist: fmt.Sprintf("A%d", i), Title: fmt.Sprintf("T%02d", i), Tracks: tracks(n, i)})
	}
	for seed := range int64(20) {
		picks := NewRandomPicks(seed).From(library.NewIndex(albums))
		full := 0
		for _, a := range picks {
			if len(a.Tracks) >= fullAlbum {
				full++
			}
		}
		if len(picks) != maxRandom || full != 4 {
			t.Fatalf("seed %d: %d picks, %d of them full", seed, len(picks), full)
		}
		for _, a := range picks[:4] {
			if len(a.Tracks) < fullAlbum {
				t.Fatalf("seed %d: a single before a full album", seed)
			}
		}
	}
}

// Latest releases shows each release's title over its artist, and A opens it.
func TestReleasesRow(t *testing.T) {
	if _, ok := ReleasesRow(nil, nil); ok {
		t.Fatal("a row with no releases")
	}
	var opened string
	rs := []spotify.Release{
		{URI: "spotify:album:a", Name: "Holiday Favorites", Artist: "Lindsey Stirling", Type: "Album", Tracks: 24},
		{URI: "spotify:album:b", Name: "About You Now", Artist: "Dream Tunes", Type: "Single", Tracks: 1},
		{URI: "spotify:album:c", Name: "Time Flies", Artist: "Ólafur Arnalds, Nils Frahm", Type: "Single", Tracks: 1},
	}
	row, ok := ReleasesRow(rs, func(r spotify.Release) { opened = r.URI })
	if !ok || row.Title != "Latest releases" || !row.Cards || row.Items[2].Subtitle != "Ólafur Arnalds, Nils Frahm" {
		t.Fatalf("row %+v", row)
	}
	h := New(nil)
	h.SetRows([]fixture.Row{row})
	uitest.Golden(t, "home-releases", render(t, h, t0.Add(anim.Focus)))
	h.Handle(press(input.A), t0)
	if opened != "spotify:album:a" {
		t.Fatalf("opened %q", opened)
	}
}

// The focused card's title and subtitle, too long for it, scroll from half a
// second after focus comes to it; the frames that needs are asked for.
func TestFocusedCardScrolls(t *testing.T) {
	row := fixture.Row{Title: "Continue listening", Cards: true, Items: []fixture.Item{
		{Title: "Sacred Symbols, Episode 412: Every PlayStation Mascot, Ranked", Subtitle: "Sacred Symbols: A PlayStation Podcast",
			Art: widgets.SpecFor("Sacred")},
		{Title: "Dead Mother Eyes Watching", Subtitle: "Alex Mauer", Art: widgets.SpecFor("Dead")},
	}}
	h := New(nil)
	h.SetRows([]fixture.Row{row})
	u, off := uitest.NewContext(t, theme.DeviceW, theme.DeviceH)
	u.Accent = theme.Derive(fixture.PlayingHue, fixture.PlayingChroma)
	u.Status = fixture.Status()
	at := t0.Add(anim.Focus)
	u.BeginFrame(at)
	h.Draw(u)
	if wake, ok := u.Wake(); !ok || !wake.Equal(at.Add(ui.ScrollDelay)) || u.Animating() {
		t.Fatalf("waiting: wake %v %v, animating %v", wake, ok, u.Animating())
	}
	u.BeginFrame(at.Add(ui.ScrollDelay + 2*time.Second))
	h.Draw(u)
	if !u.Animating() {
		t.Fatal("sliding should ask for frames")
	}
	uitest.Golden(t, "home-card-scrolling", off.Image())
}

// Audiobooks part way through join Continue listening by when they were
// last heard.
func TestContinueRowWithBooks(t *testing.T) {
	ix := library.NewIndex([]library.Album{
		{Artist: "Odalys", Title: "Copper Season", Tracks: []library.Track{{Path: "/a/1"}, {Path: "/a/2"}}},
	})
	t0 := time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC)
	progress := []resume.Progress{{Artist: "Odalys", Album: "Copper Season", Path: "/a/2", Fraction: 0.7, Updated: t0}}
	played := 0
	book := Started{At: t0.Add(time.Hour), Item: fixture.Item{Title: "Dune", Subtitle: "Frank Herbert", Progress: 0.4,
		Play: func() { played++ }}}
	row, ok := ContinueRow(progress, ix, func(*library.Album, int, int64) {}, nil, Episodes{}, book)
	if !ok || len(row.Items) != 2 || row.Items[0].Title != "Dune" || row.Items[1].Title != "Copper Season" {
		t.Fatalf("row %+v", row)
	}
	row.Items[0].Play()
	if played != 1 {
		t.Fatal("A didn't pick the book up")
	}
	if row, ok := ContinueRow(nil, ix, nil, nil, Episodes{}, book); !ok || len(row.Items) != 1 {
		t.Fatalf("a book alone: %+v", row)
	}
}

// With nothing played yet, a played row still shows, saying how it fills.
func TestSongsRowEmpty(t *testing.T) {
	row, ok := SongsRow("Recently played", "Songs you played last", nil, nil, nil)
	if !ok || len(row.Items) != 1 || row.Items[0].Play != nil || !row.Items[0].Note {
		t.Fatalf("row %+v", row)
	}
	rows := append([]fixture.Row{row}, fixture.Home()[1:]...)
	uitest.Golden(t, "home-played-empty", render(t, New(rows), time.Unix(1000, 0)))
}

// Stats' cards: a number over what it counts, on an icon.
func TestStatsRowLooks(t *testing.T) {
	row, ok := StatsRow("Your listening and library", []Stat{
		{Value: "312 hr", Label: "Music played", Icon: "headphones"},
		{Value: "4,210", Label: "Songs played", Icon: "play"},
		{Value: "12 days", Label: "Listening streak", Icon: "check"},
		{Value: "Odalys", Label: "Top artist · 420 plays", Icon: "user"},
	})
	if !ok || len(row.Items) != 4 || row.Title != "Stats" {
		t.Fatalf("row %+v", row)
	}
	rows := append([]fixture.Row{row}, fixture.Home()[1:]...)
	uitest.Golden(t, "home-stats", render(t, New(rows), time.Unix(1000, 0)))
}
