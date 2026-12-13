package plex

import (
	"strconv"
	"time"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/plex"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/gfx"
	"github.com/ujjwal313/boombrick/internal/ui/text"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// SongsPage is an album's or a playlist's songs, as the Library shows an
// album: its picture and details on the left, its songs on the right, focus
// on the first.
type SongsPage struct {
	e        *Env
	title    string
	who      string
	art      widgets.ArtSpec
	ask      func() ([]plex.Track, bool, error)
	playlist bool
	l        list
	count    string
	msg      widgets.Wrapped
}

func newSongsPage(e *Env, title, who string, art widgets.ArtSpec, playlist bool, ask func() ([]plex.Track, bool, error)) *SongsPage {
	return &SongsPage{e: e, title: title, who: who, art: art, ask: ask, playlist: playlist,
		l: newList(screens.PageListX, screens.ContentTop, theme.ScreenW-screens.Side-screens.PageListX)}
}

func newAlbumPage(e *Env, a plex.Album) *SongsPage {
	who := a.Artist
	if a.Year > 0 {
		who += " · " + strconv.Itoa(a.Year)
	}
	return newSongsPage(e, a.Title, who, e.art(a.Title, a.Thumb), false, func() ([]plex.Track, bool, error) { return e.Src.Tracks(a.Key) })
}

func newPlaylistPage(e *Env, key, title string) *SongsPage {
	return newSongsPage(e, title, "Playlist", widgets.SpecFor(title), true, func() ([]plex.Track, bool, error) { return e.Src.PlaylistTracks(key) })
}

func (pg *SongsPage) refresh() {
	if v := pg.e.Src.Version(); v == pg.l.ver && pg.l.have {
		return
	} else {
		pg.l.ver = v
	}
	ts, have, err := pg.ask()
	before := len(pg.l.songs)
	pg.l.setSongs(pg.e, ts, have, err, pg.playlist)
	if have && (pg.count == "" || before != len(ts)) {
		var d time.Duration
		for _, t := range ts {
			d += t.Duration
		}
		pg.count = screens.SongsAndTime(len(ts), d)
		if pg.playlist && len(ts) > 0 {
			pg.art = pg.e.art(pg.title, ts[0].Thumb)
		}
	}
}

// Handle plays from the focused song with A and queues it with Y; X asks
// again for songs that couldn't be had.
func (pg *SongsPage) Handle(ev input.Event, now time.Time) bool {
	if ev.Kind == input.Release {
		return false
	}
	pg.refresh()
	if ev.Kind == input.Press {
		switch ev.Button {
		case input.A:
			return pg.l.open(pg.e)
		case input.Y:
			return pg.l.enqueue(pg.e)
		case input.X:
			if pg.l.failed() {
				pg.e.Src.Retry()
				return true
			}
			return false
		}
	}
	return pg.l.grid.Move(ev.Button, now)
}

func (pg *SongsPage) Animating(now time.Time) bool { return pg.l.animating(now) }

func (pg *SongsPage) Draw(u *ui.Context) {
	pg.refresh()
	widgets.DrawBackground(u, widgets.TabGround)
	widgets.Art(u, pg.art, screens.PageArt, widgets.CardRadius,
		gfx.Rect{X: screens.Side, Y: screens.PageTop, W: screens.PageArt, H: screens.PageArt})
	y := float32(screens.PageTop + screens.PageArt + screens.Pad)
	u.Text(u.Fit(pg.title, text.Heading, screens.PageArt), text.Heading, screens.Side, y, theme.Paper)
	y += u.LineHeight(text.Heading)
	if pg.who != "" {
		u.Text(u.Fit(pg.who, text.Meta, screens.PageArt), text.Meta, screens.Side, y, theme.Ink2)
		y += u.LineHeight(text.Meta)
	}
	if pg.count != "" {
		u.Text(u.Fit(pg.count, text.Meta, screens.PageArt), text.Meta, screens.Side, y, theme.Ink3)
	}
	if len(pg.l.rows) > 0 {
		pg.l.draw(u, screens.ContentTop, pg.e.playing())
	} else {
		empty := "This album has no songs."
		if pg.playlist {
			empty = "This playlist has no songs."
		}
		message(u, &pg.msg, pg.l.note(empty), screens.PageListX, screens.ContentTop)
	}
	widgets.StatusBar(u)
	widgets.Tabs(u, tab)
	widgets.HintBar(u, pg.l.itemHints(backHint, tabsHint))
}

// ArtistPage is an artist's albums.
type ArtistPage struct {
	e     *Env
	key   string
	title string
	l     list
	top   float32
	msg   widgets.Wrapped
}

func newArtistPage(e *Env, key, title string) *ArtistPage {
	return &ArtistPage{e: e, key: key, title: title, l: newList(screens.Side, screens.ContentTop, theme.ScreenW-2*screens.Side)}
}

func (pg *ArtistPage) refresh() {
	if v := pg.e.Src.Version(); v == pg.l.ver && pg.l.have {
		return
	} else {
		pg.l.ver = v
	}
	as, have, err := pg.e.Src.ArtistAlbums(pg.key)
	pg.l.setAlbums(pg.e, as, have, err, false)
}

func (pg *ArtistPage) Handle(ev input.Event, now time.Time) bool {
	if ev.Kind == input.Release {
		return false
	}
	pg.refresh()
	if ev.Kind == input.Press {
		switch ev.Button {
		case input.A:
			return pg.l.open(pg.e)
		case input.X:
			if pg.l.failed() {
				pg.e.Src.Retry()
				return true
			}
			return false
		}
	}
	return pg.l.grid.Move(ev.Button, now)
}

func (pg *ArtistPage) Animating(now time.Time) bool { return pg.l.animating(now) }

func (pg *ArtistPage) Draw(u *ui.Context) {
	if pg.top == 0 {
		pg.top = screens.PageTop + u.LineHeight(text.Heading)
		pg.l.grid.ViewH = screens.ContentBot - pg.top
	}
	pg.refresh()
	widgets.DrawBackground(u, widgets.TabGround)
	meta := ""
	if pg.l.have {
		meta = strconv.Itoa(len(pg.l.items)) + " albums"
		if len(pg.l.items) == 1 {
			meta = "1 album"
		}
	}
	screens.Heading(u, pg.title, meta, screens.PageTop)
	if len(pg.l.rows) > 0 {
		pg.l.draw(u, pg.top, "")
	} else {
		message(u, &pg.msg, pg.l.note("No albums."), screens.Side, pg.top)
	}
	widgets.StatusBar(u)
	widgets.Tabs(u, tab)
	widgets.HintBar(u, pg.l.itemHints(backHint, tabsHint))
}

// Account shows who is signed in, to which server, and signs out with A.
type Account struct {
	e   *Env
	msg widgets.Wrapped
}

func newAccount(e *Env) *Account { return &Account{e: e} }

var accountHints = []widgets.Hint{{Key: "A", Label: "Sign out"}, retryHint, backHint}

func (a *Account) Handle(ev input.Event, now time.Time) bool {
	if ev.Kind != input.Press {
		return false
	}
	switch ev.Button {
	case input.A:
		a.e.Src.SignOut()
		a.e.Nav.Pop()
		a.e.Nav.Toast("Signed out of Plex")
		return true
	case input.X:
		a.e.Src.Retry()
		a.e.Nav.Toast("Looking for your server again")
		return true
	}
	return false
}

func (a *Account) Animating(time.Time) bool { return false }

func (a *Account) Draw(u *ui.Context) {
	st := a.e.Src.Status()
	widgets.DrawBackground(u, widgets.StateGround)
	screens.Heading(u, "Plex account", "", screens.PageTop)
	s := "Signed in"
	if st.Account != "" {
		s = "Signed in as " + st.Account
	}
	switch {
	case st.Server != "" && st.State == plex.Ready:
		s += ". Playing from “" + st.Server + "”."
	case st.State == plex.Connecting:
		s += ". Connecting…"
	case st.Err != nil:
		s += ". " + failText(st.Err)
	}
	s += " Signing out also deletes the songs kept on this card."
	message(u, &a.msg, s, screens.Side, screens.PageTop+u.LineHeight(text.Heading))
	widgets.StatusBar(u)
	widgets.Tabs(u, tab)
	widgets.HintBar(u, accountHints)
}
