package spotify

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/spotify"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/gfx"
	"github.com/ujjwal313/boombrick/internal/ui/text"
	"github.com/ujjwal313/boombrick/internal/ui/views"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// The typing screen, laid out as the Library's search: the keyboard on the
// left, and on the right, under the filters, everything found, scrolling.
const (
	kbX        = screens.Side
	kbY        = screens.ContentTop + screens.Pad
	topX       = kbX + widgets.KeyboardW + 28
	topW       = theme.ScreenW - screens.Side - topX
	topList    = kbY + 30 // under the filters
	topRowH    = 76
	topResults = 5  // rows of 76 px under the filters, as many as show at once
	maxQuery   = 80 // runes
)

var labelText = text.Style{Face: text.Figtree, Size: 20}

const (
	typeText    = "Search Spotify for songs, albums and artists."
	offlineText = "Spotify needs Wi-Fi or a hotspot — your downloads still play."
)

// The search's filters, in the order L2 and R2 go round them, as in the
// Library's search.
const (
	findAll = iota
	findSongs
	findAlbums
	findArtists
	findFilters
)

var findNames = [findFilters]string{"All", "Songs", "Albums", "Artists"}

// Kinds of result, in the order All lists them, as the Library's does.
const (
	artistFound = iota
	albumFound
	songFound
)

// found is one result: the kind, and its place among the answer's artists,
// albums or songs.
type found struct{ kind, i int }

// Search is Spotify search, the page X opens on the tab: a query typed on the
// keyboard, and beside it the songs, albums and artists found, under the
// filters L2 and R2 go round, as the Library's search shows its own.
type Search struct {
	e         *Env
	kb        widgets.Keyboard
	query     string
	onResults bool // focus is on the results rather than the keyboard
	offline   bool // as last drawn
	res       spotify.Results
	tracks    []spotify.Track
	queue     []player.Track // all the songs found, to play
	shownFor  string         // the query the results listed answer
	done      bool           // the answer for the query asked has come
	err       error          // the last asking's failure
	found     []found        // everything, in All's order
	rows      []widgets.Row  // by found
	arts      []widgets.ArtSpec
	filter    int
	shown     []int // the found the filter shows, by index
	counts    [findFilters]int
	labels    [findFilters]string // the filters with their counts
	list      views.Grid
	msg       widgets.Wrapped
	offMsg    widgets.Wrapped
	hintsBy   [4][]widgets.Hint // on a song, a song with importing, an album, an album with importing; made on the first frame

	// The search as last asked: after the query changes, the library
	// changes, or a second on, as asking is what has the library send a
	// search that has stood for its pause.
	askedFor string
	version  uint64
	asked    time.Time
}

// NewSearch returns the typing screen, with focus on the keyboard's "a".
func NewSearch(e *Env) *Search {
	s := &Search{e: e, kb: widgets.NewKeyboard(), list: topGrid()}
	s.refilter()
	return s
}

// topGrid is the results' column, focus on its first row.
func topGrid() views.Grid {
	return views.Grid{Cols: 1, CellW: topW, CellH: topRowH, Pad: screens.Pad, ViewH: screens.ContentBot - topList}
}

// Handle types, deletes and goes to the results on the keyboard, and plays,
// queues, opens and imports the results. L2 and R2 change the filter from
// either.
func (s *Search) Handle(ev input.Event, now time.Time) bool {
	if ev.Kind == input.Release {
		return false
	}
	if ev.Kind == input.Press && (ev.Button == input.L2 || ev.Button == input.R2) {
		step := 1
		if ev.Button == input.L2 {
			step = -1
		}
		s.filter = (s.filter + step + findFilters) % findFilters
		s.refilter()
		return true
	}
	if s.onResults {
		return s.handleResults(ev, now)
	}
	if ev.Kind == input.Press {
		switch ev.Button {
		case input.A:
			switch act, r := s.kb.Press(); act {
			case widgets.TypeKey:
				s.typeRune(r)
			case widgets.SpaceKey:
				s.space()
			case widgets.BackspaceKey:
				s.backspace()
			case widgets.SearchKey:
				s.toResults(now)
			}
			return true
		case input.B:
			if s.query == "" {
				s.e.Nav.Pop()
				return true
			}
			return s.backspace()
		case input.X:
			return s.space()
		case input.Y:
			return s.toResults(now)
		}
	}
	if s.kb.Move(ev.Button, now) {
		return true
	}
	return ev.Button == input.Right && s.toResults(now)
}

// focused is the result focus is on.
func (s *Search) focused() found { return s.found[s.shown[s.list.Focus()]] }

// handleResults plays all the songs found from the one focused, queues and
// imports it; opens an album, or imports it; and opens an artist.
func (s *Search) handleResults(ev input.Event, now time.Time) bool {
	if ev.Kind == input.Press {
		if ev.Button == input.B {
			s.toKeyboard(now)
			return true
		}
		f := s.focused()
		switch {
		case f.kind == songFound && ev.Button == input.A:
			return play(s.e, s.queue, f.i)
		case f.kind == songFound && ev.Button == input.Y:
			return enqueue(s.e, s.queue[f.i])
		case f.kind == songFound && ev.Button == input.X:
			return importSong(s.e, s.tracks[f.i])
		case f.kind == albumFound && ev.Button == input.A:
			s.e.Nav.Push(NewAlbumPage(s.e, s.res.Albums[f.i]))
			return true
		case f.kind == albumFound && ev.Button == input.X:
			if !s.e.CanImport() {
				return false
			}
			a := s.res.Albums[f.i]
			s.e.Nav.Push(NewReview(s.e, []spotify.Playlist{{URI: a.URI, Name: a.Name, Cover: a.Cover}}, true))
			return true
		case f.kind == artistFound && ev.Button == input.A:
			s.e.Nav.Push(NewArtistPage(s.e, s.res.Artists[f.i]))
			return true
		}
	}
	if s.list.Move(ev.Button, now) {
		return true
	}
	if ev.Button == input.Left {
		s.toKeyboard(now)
		return true
	}
	return false
}

func (s *Search) typeRune(r rune) {
	if utf8.RuneCountInString(s.query) < maxQuery {
		s.query += string(r)
	}
}

// space adds a space between words: never a leading one or two together.
func (s *Search) space() bool {
	if s.query == "" || strings.HasSuffix(s.query, " ") {
		return false
	}
	s.typeRune(' ')
	return true
}

func (s *Search) backspace() bool {
	if s.query == "" {
		return false
	}
	_, n := utf8.DecodeLastRuneInString(s.query)
	s.query = s.query[:len(s.query)-n]
	return true
}

// toResults moves focus to the results, when the filter shows some.
func (s *Search) toResults(now time.Time) bool {
	if len(s.shown) == 0 || s.offline {
		return false
	}
	s.onResults = true
	s.kb.SetActive(false, now)
	s.list.SetActive(true, now)
	return true
}

func (s *Search) toKeyboard(now time.Time) {
	s.onResults = false
	s.list.SetActive(false, now)
	s.kb.SetActive(true, now)
}

// Claims takes B, which deletes, goes back to the keyboard or, with nothing
// to delete, back to the tab.
func (s *Search) Claims(b input.Button) bool { return b == input.B }

// Animating reports whether focus is moving.
func (s *Search) Animating(now time.Time) bool {
	return s.kb.Animating(now) || s.list.Animating(now)
}

// refresh takes the query's results as they now stand, keeping the last ones
// until the answer for the query comes. Offline, Spotify isn't asked.
func (s *Search) refresh(now time.Time) {
	q := strings.TrimSpace(s.query)
	if q == "" {
		if s.askedFor != "" {
			s.e.Src.Search("") // drops the search waiting for typing to pause
		}
		s.askedFor, s.done, s.err = "", false, nil
		s.show(spotify.Results{}, "")
		return
	}
	if s.offline {
		if s.onResults {
			s.toKeyboard(now)
		}
		return
	}
	if v := s.e.Src.Version(); q != s.askedFor || v != s.version || now.Sub(s.asked) >= time.Second {
		s.askedFor, s.version, s.asked = q, v, now
		r, have, err := s.e.Src.Search(q)
		s.done, s.err = have, err
		switch {
		case have:
			s.show(r, q)
		case err != nil:
			// The query failed: the last query's results aren't its.
			s.show(spotify.Results{}, q)
		}
	}
}

// show lists r, the answer for q, unless it is already listed: artists,
// albums, then songs, as the Library's search lists them.
func (s *Search) show(r spotify.Results, q string) {
	same := func(a, b spotify.Results) bool {
		return slices.EqualFunc(a.Tracks, b.Tracks, func(x, y spotify.Track) bool { return x.ID == y.ID }) &&
			slices.EqualFunc(a.Albums, b.Albums, func(x, y spotify.Album) bool { return x.URI == y.URI }) &&
			slices.EqualFunc(a.Artists, b.Artists, func(x, y spotify.Artist) bool { return x.URI == y.URI })
	}
	if q == s.shownFor && same(r, s.res) {
		return
	}
	s.shownFor, s.res, s.tracks, s.queue = q, r, r.Tracks, Tracks(r.Tracks)
	n := len(r.Artists) + len(r.Albums) + len(r.Tracks)
	s.found, s.rows, s.arts = make([]found, 0, n), make([]widgets.Row, 0, n), make([]widgets.ArtSpec, n)
	add := func(f found, a widgets.ArtSpec, row widgets.Row) {
		s.arts[len(s.found)] = a
		row.Art = &s.arts[len(s.found)]
		s.found, s.rows = append(s.found, f), append(s.rows, row)
	}
	for i, a := range r.Artists {
		add(found{artistFound, i}, art(a.Name, a.Photo), widgets.Row{Round: true, Title: a.Name, Subtitle: "Artist"})
	}
	for i, a := range r.Albums {
		add(found{albumFound, i}, art(a.Name, a.Cover), widgets.Row{Title: a.Name, Subtitle: releaseLine(a)})
	}
	for i, t := range r.Tracks {
		row := widgets.Row{Title: t.Title, Subtitle: "Song · " + strings.Join(t.Artists, ", ")}
		if s.e.Import != nil {
			row.Trail = copyCircle
		}
		add(found{songFound, i}, art(t.Album, t.Cover), row)
	}
	if !s.onResults {
		// A new answer under the keyboard: Y goes to its first result, not
		// the row the last answer was left on. One coming while the results
		// have focus keeps the place.
		s.list = topGrid()
	}
	s.refilter()
}

// refilter lists the results the filter shows, and counts each kind.
func (s *Search) refilter() {
	want := -1
	switch s.filter {
	case findSongs:
		want = songFound
	case findAlbums:
		want = albumFound
	case findArtists:
		want = artistFound
	}
	s.shown, s.counts = s.shown[:0], [findFilters]int{}
	for i, f := range s.found {
		s.counts[findAll]++
		s.counts[findSongs+2-f.kind]++ // songs, albums, artists
		if want < 0 || f.kind == want {
			s.shown = append(s.shown, i)
		}
	}
	for f := range s.labels {
		s.labels[f] = findNames[f] + " " + strconv.Itoa(s.counts[f])
	}
	focus := s.list.Focus()
	s.list.SetCount(len(s.shown))
	if focus >= len(s.shown) {
		s.list = topGrid()
		s.list.SetCount(len(s.shown))
	}
	switch {
	case len(s.shown) == 0 && s.onResults:
		s.onResults = false
		s.kb.SetActive(true, time.Time{})
		s.list.SetActive(false, time.Time{})
	case !s.onResults:
		s.list.SetActive(false, time.Time{})
	default:
		s.list.SetActive(true, time.Time{})
	}
}

// emptyText says why the filter shows nothing.
func (s *Search) emptyText() string {
	q := strings.TrimSpace(s.query)
	switch {
	case q == "":
		return typeText
	case s.err != nil && !s.done:
		return searchFailed
	case !s.done:
		return "Searching…"
	case s.filter != findAll && len(s.found) > 0:
		return "No " + strings.ToLower(findNames[s.filter]) + " found for “" + q + "”. L2 and R2 change what's shown."
	}
	return "Nothing found for “" + q + "”"
}

// Draw renders the frame.
func (s *Search) Draw(u *ui.Context) {
	s.offline = !u.Status.Online
	s.refresh(u.Now)
	if s.hintsBy[0] == nil {
		back := widgets.Hint{Key: "B", Label: "Keyboard"}
		s.hintsBy[0] = fitHints(u, []widgets.Hint{playHint, queueHint, back, filterHint})
		s.hintsBy[1] = fitHints(u, []widgets.Hint{playHint, {Key: "Y", Label: "Queue"}, songImportHint, back, filterHint})
		s.hintsBy[2] = fitHints(u, []widgets.Hint{openHint, back, filterHint})
		s.hintsBy[3] = fitHints(u, []widgets.Hint{openHint, {Key: "X", Label: "Import"}, back, filterHint})
	}
	if s.offline {
		widgets.DrawBackground(u, widgets.StateGround)
	} else {
		widgets.DrawBackground(u, widgets.TabGround)
	}
	s.kb.Draw(u, kbX, kbY, s.query)
	switch {
	case s.offline:
		widgets.OfflineStateIn(u, &s.offMsg, offlineText, gfx.Rect{X: topX, Y: kbY, W: topW, H: screens.ContentBot - kbY})
	case len(s.shown) > 0:
		s.drawFilters(u)
		s.drawResults(u)
	default:
		s.drawFilters(u)
		screens.Message(u, &s.msg, s.emptyText(), gfx.Rect{X: topX, Y: topList, W: topW, H: screens.ContentBot - topList})
	}
	widgets.StatusBar(u)
	widgets.Tabs(u, tab)
	widgets.HintBar(u, s.hints())
}

// drawFilters draws the filters over the results, as the Library's search
// does: the one shown in the accent, underlined.
func (s *Search) drawFilters(u *ui.Context) {
	x := float32(topX)
	labels, gap := s.labels[:], float32(22)
	width := func() float32 {
		w := gap * float32(len(labels)-1)
		for _, l := range labels {
			w += u.TextWidth(l, labelText)
		}
		return w
	}
	if width() > topW {
		gap = 12 // many results: closer together
		if width() > topW {
			labels = findNames[:] // and then without their counts
		}
	}
	for f, label := range labels {
		col := theme.Ink3
		if f == s.filter {
			col = u.Accent.Color
		}
		w := u.Text(label, labelText, x, kbY, col)
		if f == s.filter {
			u.Fill(gfx.Rect{X: x, Y: kbY + u.LineHeight(labelText) + 2, W: w, H: 3}, col)
		}
		x += w + gap
	}
}

func (s *Search) drawResults(u *ui.Context) {
	playing := s.e.Player.State().Track
	u.PushClip(screens.GlowArea)
	s.list.Draw(u.Now, topX, topList, func(i int, x, y, k float32) {
		box := gfx.Rect{X: x, Y: y, W: topW, H: topRowH}
		j := s.shown[i]
		if f := s.found[j]; f.kind == songFound {
			drawSong(u, s.e, s.rows[j], s.tracks[f.i].ID, box, k, playing, topList)
			return
		}
		widgets.RowGlow(u, box, widgets.RowRadius, k)
		u.PushClip(screens.Below(topList))
		widgets.ListRow(u, s.rows[j], box, k)
		u.PopClip()
	})
	u.PopClip()
}

// The keyboard's hints, kept so that no frame builds them: with results to go
// to, or without, or offline.
var (
	typingHints = []widgets.Hint{{Key: "A", Label: "Type"}, {Key: "B", Label: "Delete"}, {Key: "X", Label: "Space"},
		{Key: "Y", Label: "To results"}, filterHint}
	typingAloneHints = []widgets.Hint{{Key: "A", Label: "Type"}, {Key: "B", Label: "Delete"}, {Key: "X", Label: "Space"},
		filterHint}
	offlineTypingHints = []widgets.Hint{{Key: "A", Label: "Type"}, {Key: "B", Label: "Delete"}, {Key: "X", Label: "Space"}}
	artistFoundHints   = []widgets.Hint{openHint, {Key: "B", Label: "Keyboard"}, filterHint}
)

func (s *Search) hints() []widgets.Hint {
	switch {
	case s.offline:
		return offlineTypingHints
	case s.onResults:
		imp := 0
		if s.e.CanImport() {
			imp = 1
		}
		switch s.focused().kind {
		case songFound:
			return s.hintsBy[imp]
		case albumFound:
			return s.hintsBy[2+imp]
		}
		return artistFoundHints
	case len(s.shown) > 0:
		return typingHints
	}
	return typingAloneHints
}
