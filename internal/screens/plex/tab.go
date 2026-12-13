package plex

import (
	"time"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/plex"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

const (
	albumsFilter = iota
	recentFilter
	artistsFilter
	playlistsFilter
	filterCount
)

var filterNames = [filterCount]string{"Albums", "Recently added", "Artists", "Playlists"}

// listTop is where the lists start, under the filter row.
const listTop = screens.ContentTop + widgets.FiltersHeight

const (
	signedOutText  = "Play the music on your Plex server: at home, or anywhere through your own address or Plex’s Remote Access. Songs are fetched as they play and kept for offline."
	connectingText = "Connecting to your Plex server…"
)

var (
	signInHints  = []widgets.Hint{{Key: "A", Label: "Sign in"}, tabsHint}
	waitTabHints = []widgets.Hint{tabsHint}
	noServerHint = []widgets.Hint{retryHint, {Key: "Select", Label: "Account"}, tabsHint}
	filterHint   = widgets.Hint{Key: "L2/R2", Label: "Filter"}
	searchHint   = widgets.Hint{Key: "X", Label: "Search"}
	accountHint  = widgets.Hint{Key: "Select", Label: "Account"}
)

// Tab is the Plex tab: a sign-in while signed out, then the server's albums,
// the ones added lately, its artists and its playlists, chosen with L2 and
// R2.
type Tab struct {
	e      *Env
	filter int
	lists  [filterCount]list
	st     plex.Status
	msg    widgets.Wrapped
}

// NewTab makes the tab.
func NewTab(e *Env) *Tab {
	t := &Tab{e: e}
	for f := range t.lists {
		t.lists[f] = newList(screens.Side, listTop, theme.ScreenW-2*screens.Side)
	}
	return t
}

// refresh takes the sign-in and the filter's list as they now stand.
func (t *Tab) refresh() {
	t.st = t.e.Src.Status()
	if t.st.State != plex.Ready {
		return
	}
	l := &t.lists[t.filter]
	if v := t.e.Src.Version(); v == l.ver && l.have {
		return
	} else {
		l.ver = v
	}
	switch t.filter {
	case albumsFilter:
		as, have, err := t.e.Src.Albums()
		l.setAlbums(t.e, as, have, err, true)
	case recentFilter:
		as, have, err := t.e.Src.Recent()
		l.setAlbums(t.e, as, have, err, true)
	case artistsFilter:
		as, have, err := t.e.Src.Artists()
		l.setArtists(t.e, as, have, err)
	case playlistsFilter:
		ps, have, err := t.e.Src.Playlists()
		l.setPlaylists(t.e, ps, have, err)
	}
}

// Claims takes Select, which opens the queue elsewhere, for the account.
func (t *Tab) Claims(b input.Button) bool { return b == input.Select && t.st.State != plex.SignedOut }

// Handle signs in with A while signed out; signed in, L2 and R2 switch
// filters, A opens or plays, Y queues a song, X searches and Select opens
// the account.
func (t *Tab) Handle(ev input.Event, now time.Time) bool {
	if ev.Kind == input.Release {
		return false
	}
	t.refresh()
	press := ev.Kind == input.Press
	switch t.st.State {
	case plex.SignedOut, plex.SigningIn:
		if press && ev.Button == input.A {
			t.e.Nav.Push(NewSignIn(t.e))
			return true
		}
		return false
	case plex.Connecting:
		return false
	case plex.NoServer:
		switch {
		case press && ev.Button == input.X:
			t.e.Src.Retry()
			return true
		case press && ev.Button == input.Select:
			t.e.Nav.Push(newAccount(t.e))
			return true
		}
		return false
	}
	if press {
		switch ev.Button {
		case input.L2, input.R2:
			f := t.filter - 1
			if ev.Button == input.R2 {
				f = t.filter + 1
			}
			if f < 0 || f >= filterCount {
				return false
			}
			t.filter = f
			t.lists[f].ver = 0
			t.refresh()
			return true
		case input.A:
			return t.lists[t.filter].open(t.e)
		case input.Y:
			return t.lists[t.filter].enqueue(t.e)
		case input.X:
			if l := &t.lists[t.filter]; len(l.rows) == 0 && l.failed() {
				t.e.Src.Retry()
				return true
			}
			t.e.Nav.Push(NewSearch(t.e))
			return true
		case input.Select:
			t.e.Nav.Push(newAccount(t.e))
			return true
		}
	}
	return t.lists[t.filter].grid.Move(ev.Button, now)
}

// Animating reports whether the list shown is moving.
func (t *Tab) Animating(now time.Time) bool { return t.lists[t.filter].animating(now) }

// Draw renders the frame.
func (t *Tab) Draw(u *ui.Context) {
	t.refresh()
	var hints []widgets.Hint
	switch t.st.State {
	case plex.SignedOut, plex.SigningIn:
		widgets.DrawBackground(u, widgets.StateGround)
		message(u, &t.msg, signedOutText, screens.Side, screens.ContentTop)
		hints = signInHints
	case plex.Connecting:
		widgets.DrawBackground(u, widgets.StateGround)
		message(u, &t.msg, connectingText, screens.Side, screens.ContentTop)
		hints = waitTabHints
	case plex.NoServer:
		widgets.DrawBackground(u, widgets.StateGround)
		message(u, &t.msg, failText(t.st.Err), screens.Side, screens.ContentTop)
		hints = noServerHint
	default:
		widgets.DrawBackground(u, widgets.TabGround)
		widgets.Filters(u, filterNames[:], nil, t.filter, screens.Side, screens.ContentTop)
		l := &t.lists[t.filter]
		if len(l.rows) > 0 {
			l.draw(u, listTop, t.e.playing())
		} else {
			empty := "Nothing here yet."
			if t.filter == playlistsFilter {
				empty = "No music playlists on your server."
			}
			message(u, &t.msg, l.note(empty), screens.Side, listTop)
		}
		hints = l.itemHints(searchHint, filterHint, accountHint)
	}
	widgets.StatusBar(u)
	widgets.Tabs(u, tab)
	widgets.HintBar(u, fitHints(u, hints))
}

// fitHints drops hints from the end, the least useful, until the rest fit.
func fitHints(u *ui.Context, h []widgets.Hint) []widgets.Hint {
	for len(h) > 1 && widgets.HintsWidth(u, h) > widgets.MaxHintsWidth {
		h = h[:len(h)-1]
	}
	return h
}
