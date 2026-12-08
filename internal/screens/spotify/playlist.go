package spotify

import (
	"strconv"
	"strings"
	"time"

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

// The page's hints, kept so that no frame builds them; with importing, X
// imports the song and Select all of them, in place of Tabs.
var (
	trackHints      = []widgets.Hint{{Key: "A", Label: "Play"}, {Key: "Y", Label: "Add to queue"}, backHint, tabsHint}
	pageImportHints = []widgets.Hint{{Key: "A", Label: "Play"}, {Key: "Y", Label: "Queue"}, {Key: "X", Label: "Import song"},
		{Key: "Select", Label: "Import all"}, backHint}
	waitHints      = []widgets.Hint{backHint, tabsHint}
	songImportHint = widgets.Hint{Key: "X", Label: "Import song"}
	retryPageHints = []widgets.Hint{{Key: "X", Label: "Retry"}, backHint, tabsHint}
)

// PlaylistPage shows a playlist, or Liked Songs, as the Library shows an
// album: its picture and details on the left, its songs on the right, marked
// when they have a file. As on the Library's album pages, there are no Play
// or Shuffle pills: focus starts on the first song.
type PlaylistPage struct {
	e      *Env
	pl     spotify.Playlist
	who    string // the owner, or an album's artist and year
	album  bool   // an album's page, opened from a search
	art    widgets.ArtSpec
	have   bool
	err    error // why there are no songs yet
	tracks []spotify.Track
	queue  []player.Track // tracks, to play
	rows   []widgets.Row
	arts   []widgets.ArtSpec
	count  string // "42 songs · 2 h 31 min", once the songs have come
	list   views.Grid
	msg    widgets.Wrapped
}

// NewPlaylistPage opens playlist pl.
func NewPlaylistPage(e *Env, pl spotify.Playlist) *PlaylistPage {
	return newPage(e, pl, owner(pl), art(pl.Name, pl.Cover))
}

// NewLikedPage opens Liked Songs.
func NewLikedPage(e *Env) *PlaylistPage {
	return newPage(e, liked(), "", screens.LikedArt)
}

// NewAlbumPage opens album a, found by a search or on an artist's page: its
// cover, name, and artist and year in the left column, and its songs in
// order. X imports it as a playlist is imported.
func NewAlbumPage(e *Env, a spotify.Album) *PlaylistPage {
	who := a.Artist
	if a.Year > 0 {
		who = strings.TrimPrefix(who+" · "+strconv.Itoa(a.Year), " · ")
	}
	pg := newPage(e, spotify.Playlist{URI: a.URI, Name: a.Name, Cover: a.Cover}, who, art(a.Name, a.Cover))
	pg.album = true
	return pg
}

func newPage(e *Env, pl spotify.Playlist, who string, a widgets.ArtSpec) *PlaylistPage {
	pg := &PlaylistPage{e: e, pl: pl, who: who, art: a,
		list: views.Grid{Cols: 1, CellW: theme.ScreenW - screens.Side - screens.PageListX, CellH: widgets.RowHeight,
			Pad: screens.Pad, ViewH: screens.ContentBot - screens.ContentTop}}
	return pg
}

// load takes the songs once they have come.
func (pg *PlaylistPage) load() {
	if pg.have {
		return
	}
	ts, have, err := pg.e.Src.Tracks(pg.pl.URI)
	pg.err = err
	if !have {
		return
	}
	pg.have, pg.tracks, pg.queue = true, ts, Tracks(ts)
	pg.rows, pg.arts = songRows(pg.e, ts)
	var length time.Duration
	for _, t := range pg.queue {
		length += t.Duration
	}
	pg.count = screens.SongsAndTime(len(ts), length)
	pg.list.SetCount(len(ts))
}

// importing is whether X and Select import: with the songs come and an
// import able to start.
func (pg *PlaylistPage) importing() bool { return pg.have && len(pg.tracks) > 0 && pg.e.CanImport() }

// Claims takes Select, which opens the queue elsewhere, to import all the
// songs.
func (pg *PlaylistPage) Claims(b input.Button) bool { return b == input.Select && pg.importing() }

// Handle moves along the songs, plays from the focused one with A and queues
// it with Y. X imports the song focused and Select all of them, or X asks
// again for songs that couldn't be had.
func (pg *PlaylistPage) Handle(ev input.Event, now time.Time) bool {
	if ev.Kind == input.Release {
		return false
	}
	pg.load()
	if ev.Kind == input.Press {
		switch ev.Button {
		case input.A:
			if len(pg.queue) == 0 {
				return false
			}
			pg.e.Player.SetShuffle(false)
			pg.e.Player.Play(pg.queue, pg.list.Focus())
			return true
		case input.Y:
			if len(pg.queue) == 0 {
				return false
			}
			f := pg.list.Focus()
			pg.e.Player.Enqueue(pg.queue[f : f+1 : f+1])
			pg.e.Nav.Toast(screens.AddedToQueue)
			return true
		case input.X:
			switch {
			case !pg.have && pg.err != nil:
				pg.e.Src.Retry()
			case pg.importing():
				pg.e.Nav.Push(NewSongReview(pg.e, pg.tracks[pg.list.Focus()]))
			default:
				return false
			}
			return true
		case input.Select:
			if !pg.importing() {
				return false
			}
			pg.e.Nav.Push(NewReview(pg.e, []spotify.Playlist{pg.pl}, true))
			return true
		}
	}
	return pg.list.Move(ev.Button, now)
}

// Animating reports whether the list is moving.
func (pg *PlaylistPage) Animating(now time.Time) bool {
	return pg.list.Animating(now)
}

// Draw renders the frame.
func (pg *PlaylistPage) Draw(u *ui.Context) {
	pg.load()
	widgets.DrawBackground(u, widgets.TabGround)
	widgets.Art(u, pg.art, screens.PageArt, widgets.CardRadius,
		gfx.Rect{X: screens.Side, Y: screens.PageTop, W: screens.PageArt, H: screens.PageArt})
	y := float32(screens.PageTop + screens.PageArt + screens.Pad)
	u.Text(u.Fit(pg.pl.Name, text.Heading, screens.PageArt), text.Heading, screens.Side, y, theme.Paper)
	y += u.LineHeight(text.Heading)
	if pg.who != "" {
		u.Text(u.Fit(pg.who, text.Meta, screens.PageArt), text.Meta, screens.Side, y, theme.Ink2)
		y += u.LineHeight(text.Meta)
	}
	if pg.count != "" {
		u.Text(u.Fit(pg.count, text.Meta, screens.PageArt), text.Meta, screens.Side, y, theme.Ink3)
	}
	var hints []widgets.Hint
	switch {
	case len(pg.queue) > 0:
		pg.drawSongs(u)
		hints = trackHints
		if pg.importing() {
			hints = pageImportHints
		}
	default:
		s := "Loading…"
		hints = waitHints
		switch {
		case pg.have && pg.album:
			s = "This album has no songs."
		case pg.have:
			s = "This playlist has no songs."
		case pg.err != nil:
			s, hints = failText(pg.err), retryPageHints
		}
		screens.Message(u, &pg.msg, s, gfx.Rect{X: screens.PageListX, Y: screens.ContentTop,
			W: theme.ScreenW - screens.Side - screens.PageListX, H: screens.ContentBot - screens.ContentTop})
	}
	widgets.StatusBar(u)
	widgets.Tabs(u, tab)
	widgets.HintBar(u, hints)
}

// drawSongs draws the songs: a song with a file is marked, and offline one
// without a file, which won't play, is faded.
func (pg *PlaylistPage) drawSongs(u *ui.Context) {
	playing := pg.e.Player.State().Track
	u.PushClip(screens.GlowArea)
	pg.list.Draw(u.Now, screens.PageListX, screens.ContentTop, func(i int, x, y, k float32) {
		box := gfx.Rect{X: x, Y: y, W: pg.list.CellW, H: widgets.RowHeight}
		drawSong(u, pg.e, pg.rows[i], pg.queue[i].SpotifyID, box, k, playing, screens.ContentTop)
	})
	u.PopClip()
}
