package plex

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/ujjwal313/boombrick/internal/plex"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/gfx"
	"github.com/ujjwal313/boombrick/internal/ui/views"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// kind is what a row stands for.
type kind uint8

const (
	albumItem kind = iota
	artistItem
	playlistItem
	songItem
)

// item is a row's album, artist, playlist or song.
type item struct {
	kind  kind
	key   string
	title string
	album plex.Album // for an album's row
	song  int        // for a song's row, its index in the list's songs
}

// list is rows of albums, artists, playlists or songs, made when the list
// comes rather than every frame.
type list struct {
	grid  views.Grid
	left  float32
	items []item
	songs []plex.Track // the songs among items, in order, to play
	arts  []widgets.ArtSpec
	rows  []widgets.Row
	have  bool
	err   error
	ver   uint64 // the source's version the rows were made at
	src   any    // the slice the rows were made from, to tell when it changes
}

func newList(left, top, width float32) list {
	return list{left: left, grid: views.Grid{Cols: 1, CellW: width, CellH: widgets.RowHeight, Pad: screens.Pad,
		ViewH: screens.ContentBot - top}}
}

// sameSlice reports whether a and b are the one slice: the Library hands
// back the list it keeps, so one that hasn't changed comes back the same.
func sameSlice[T any](a []T, b any) bool {
	o, ok := b.([]T)
	return ok && len(a) == len(o) && (len(a) == 0 || &a[0] == &o[0])
}

// set makes the rows again for items when the slice from has changed,
// keeping focus where it was.
func (l *list) set(e *Env, from any, items []item, songs []plex.Track, art func(i int) widgets.ArtSpec, row func(i int) widgets.Row) {
	l.src = from
	f := l.grid.Focus()
	l.items, l.songs = items, songs
	l.arts = make([]widgets.ArtSpec, len(items))
	l.rows = make([]widgets.Row, len(items))
	for i := range items {
		l.arts[i] = art(i)
		l.rows[i] = row(i)
		l.rows[i].Art = &l.arts[i]
	}
	l.grid.SetCountFocus(len(items), min(f, max(len(items)-1, 0)))
}

func (l *list) setAlbums(e *Env, as []plex.Album, have bool, err error, withArtist bool) {
	l.have, l.err = have, err
	if sameSlice(as, l.src) {
		return
	}
	items := make([]item, len(as))
	for i, a := range as {
		items[i] = item{kind: albumItem, key: a.Key, title: a.Title, album: a}
	}
	l.set(e, as, items, nil, func(i int) widgets.ArtSpec { return e.art(as[i].Title, as[i].Thumb) },
		func(i int) widgets.Row {
			return widgets.Row{Title: as[i].Title, Subtitle: albumLine(as[i], withArtist)}
		})
}

func (l *list) setArtists(e *Env, as []plex.Artist, have bool, err error) {
	l.have, l.err = have, err
	if sameSlice(as, l.src) {
		return
	}
	items := make([]item, len(as))
	for i, a := range as {
		items[i] = item{kind: artistItem, key: a.Key, title: a.Title}
	}
	l.set(e, as, items, nil, func(i int) widgets.ArtSpec { return e.art(as[i].Title, as[i].Thumb) },
		func(i int) widgets.Row { return widgets.Row{Title: as[i].Title, Round: true} })
}

func (l *list) setPlaylists(e *Env, ps []plex.Playlist, have bool, err error) {
	l.have, l.err = have, err
	if sameSlice(ps, l.src) {
		return
	}
	items := make([]item, len(ps))
	for i, p := range ps {
		items[i] = item{kind: playlistItem, key: p.Key, title: p.Title}
	}
	l.set(e, ps, items, nil, func(i int) widgets.ArtSpec { return e.art(ps[i].Title, ps[i].Thumb) },
		func(i int) widgets.Row {
			return widgets.Row{Title: ps[i].Title, Subtitle: screens.SongsAndTime(ps[i].Songs, ps[i].Duration)}
		})
}

// setSongs lists ts; withAlbum puts each song's album in its second line, as
// a playlist's do.
func (l *list) setSongs(e *Env, ts []plex.Track, have bool, err error, withAlbum bool) {
	l.have, l.err = have, err
	if sameSlice(ts, l.src) {
		return
	}
	items := make([]item, len(ts))
	for i, t := range ts {
		items[i] = item{kind: songItem, key: t.Key, title: t.Title, song: i}
	}
	l.set(e, ts, items, ts, func(i int) widgets.ArtSpec { return e.art(ts[i].Album, ts[i].Thumb) },
		func(i int) widgets.Row { return songRow(ts[i], withAlbum) })
}

// setResults lists what a search found: artists, then albums, then songs.
func (l *list) setResults(e *Env, r plex.Results, have bool, err error) {
	l.have, l.err = have, err
	if o, ok := l.src.(plex.Results); !have || ok && sameSlice(r.Artists, o.Artists) && sameSlice(r.Albums, o.Albums) &&
		sameSlice(r.Tracks, o.Tracks) {
		return
	}
	var items []item
	var arts []widgets.ArtSpec
	var rows []widgets.Row
	for _, a := range r.Artists {
		items = append(items, item{kind: artistItem, key: a.Key, title: a.Title})
		arts = append(arts, e.art(a.Title, a.Thumb))
		rows = append(rows, widgets.Row{Title: a.Title, Subtitle: "Artist", Round: true})
	}
	for _, a := range r.Albums {
		items = append(items, item{kind: albumItem, key: a.Key, title: a.Title, album: a})
		arts = append(arts, e.art(a.Title, a.Thumb))
		rows = append(rows, widgets.Row{Title: a.Title, Subtitle: "Album · " + albumLine(a, true)})
	}
	for i, t := range r.Tracks {
		items = append(items, item{kind: songItem, key: t.Key, title: t.Title, song: i})
		arts = append(arts, e.art(t.Album, t.Thumb))
		rows = append(rows, songRow(t, true))
	}
	l.set(e, r, items, r.Tracks, func(i int) widgets.ArtSpec { return arts[i] }, func(i int) widgets.Row { return rows[i] })
}

func albumLine(a plex.Album, withArtist bool) string {
	var parts []string
	if withArtist && a.Artist != "" {
		parts = append(parts, a.Artist)
	}
	if a.Year > 0 {
		parts = append(parts, strconv.Itoa(a.Year))
	}
	if a.Songs > 0 {
		parts = append(parts, songCount(a.Songs))
	}
	return strings.Join(parts, " · ")
}

func songCount(n int) string {
	if n == 1 {
		return "1 song"
	}
	return screens.Count(n) + " songs"
}

func songRow(t plex.Track, withAlbum bool) widgets.Row {
	sub := t.Artist
	if withAlbum && t.Album != "" {
		sub = strings.TrimPrefix(sub+" · "+t.Album, " · ")
	}
	r := widgets.Row{Title: t.Title, Subtitle: sub}
	if t.Duration > 0 {
		r.Duration = screens.Clock(t.Duration)
	}
	return r
}

// focused is the item focused, if any.
func (l *list) focused() (item, bool) {
	f := l.grid.Focus()
	if f < 0 || f >= len(l.items) {
		return item{}, false
	}
	return l.items[f], true
}

// failed reports whether the asking failed with nothing had.
func (l *list) failed() bool { return !l.have && l.err != nil }

// note says why there are no rows.
func (l *list) note(empty string) string {
	switch {
	case l.failed():
		return failText(l.err)
	case !l.have:
		return "Loading…"
	}
	return empty
}

// failText says what went wrong, in words.
func failText(err error) string {
	switch {
	case errors.Is(err, plex.ErrSignedOut):
		return "Signed out of Plex."
	case errors.Is(err, plex.ErrNoServer):
		return "Your Plex account has no server with music, or it’s switched off."
	case errors.Is(err, plex.ErrUnreachable):
		return "Couldn’t reach your Plex server. Check it’s on and that Remote Access, or your own address, works."
	}
	return "Couldn’t load from your Plex server. Check the connection and try again."
}

// open opens the focused album, artist or playlist, or plays the songs
// from the focused one; it reports whether there was one.
func (l *list) open(e *Env) bool {
	it, ok := l.focused()
	if !ok {
		return false
	}
	switch it.kind {
	case albumItem:
		e.Nav.Push(newAlbumPage(e, it.album))
	case artistItem:
		e.Nav.Push(newArtistPage(e, it.key, it.title))
	case playlistItem:
		e.Nav.Push(newPlaylistPage(e, it.key, it.title))
	case songItem:
		e.Acts.Play(l.songs, it.song)
	}
	return true
}

// enqueue adds the focused song to the queue.
func (l *list) enqueue(e *Env) bool {
	it, ok := l.focused()
	if !ok || it.kind != songItem {
		return false
	}
	e.Acts.Enqueue(l.songs[it.song : it.song+1])
	e.Nav.Toast(screens.AddedToQueue)
	return true
}

// draw draws the rows from top down, the playing song's in the accent.
func (l *list) draw(u *ui.Context, top float32, playing string) {
	u.PushClip(screens.GlowArea)
	l.grid.Draw(u.Now, l.left, top, func(i int, x, y, k float32) {
		r := l.rows[i]
		r.Playing = playing != "" && l.items[i].kind == songItem && l.items[i].key == playing
		box := gfx.Rect{X: x, Y: y, W: l.grid.CellW, H: l.grid.CellH}
		widgets.RowGlow(u, box, widgets.RowRadius, k)
		u.PushClip(screens.Below(top))
		widgets.ListRow(u, r, box, k)
		u.PopClip()
	})
	u.PopClip()
}

// message draws s where the rows would be.
func message(u *ui.Context, c *widgets.Wrapped, s string, left, top float32) {
	screens.Message(u, c, s, gfx.Rect{X: left, Y: top, W: theme.ScreenW - screens.Side - left, H: screens.ContentBot - top})
}

// Hints the screens share.
var (
	tabsHint  = widgets.Hint{Key: "L1/R1", Label: "Tabs"}
	backHint  = widgets.Hint{Key: "B", Label: "Back"}
	retryHint = widgets.Hint{Key: "X", Label: "Retry"}
	openHint  = widgets.Hint{Key: "A", Label: "Open"}
	playHint  = widgets.Hint{Key: "A", Label: "Play"}
	queueHint = widgets.Hint{Key: "Y", Label: "Add to queue"}
)

// itemHints are the hints for the focused item: open, or play and queue.
func (l *list) itemHints(rest ...widgets.Hint) []widgets.Hint {
	it, ok := l.focused()
	switch {
	case !ok && l.failed():
		return append([]widgets.Hint{retryHint}, rest...)
	case !ok:
		return rest
	case it.kind == songItem:
		return append([]widgets.Hint{playHint, queueHint}, rest...)
	}
	return append([]widgets.Hint{openHint}, rest...)
}

// animating reports whether the list is moving.
func (l *list) animating(now time.Time) bool { return l.grid.Animating(now) }
