package app

import (
	"cmp"
	"slices"
	"time"

	"github.com/ujjwal313/boombrick/internal/audiobooks"
	"github.com/ujjwal313/boombrick/internal/library"
	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/screens/browse"
	keys "github.com/ujjwal313/boombrick/internal/settings"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// fnSkip is how far Back 30 s and Forward 30 s go.
const fnSkip = 30 * time.Second

// fnAction is what the function button b is set to do alone, from Settings.
func (a *App) fnAction(b input.Button) string {
	if a.opts.Prefs == nil {
		return keys.FnNone
	}
	key := keys.FnF1
	if b == input.F2 {
		key = keys.FnF2
	}
	return a.opts.Prefs.String(key)
}

// locked reports whether the buttons do nothing with the screen off.
func (a *App) locked() bool { return a.opts.Prefs != nil && a.opts.Prefs.Bool(keys.LockDark) }

// fnMusic reports whether action works on the music alone, and so works with
// the screen off too.
func fnMusic(action string) bool {
	switch action {
	case keys.FnPlayPause, keys.FnNext, keys.FnPrev, keys.FnBack30, keys.FnForward30,
		keys.FnShuffle, keys.FnRepeat, keys.FnSleep, keys.FnShuffleAll:
		return true
	}
	return false
}

// fnEvent takes a function button's press or release. With nothing set for
// both together, each acts as it's pressed. With something set, each waits
// to be let go, so a press of the other first makes the pair: the pair's
// action runs, and neither's own does.
func (a *App) fnEvent(e input.Event) {
	if e.Kind == input.Repeat {
		return
	}
	other := input.F2
	if e.Button == input.F2 {
		other = input.F1
	}
	both := a.opts.Prefs != nil && a.opts.Prefs.String(keys.FnBoth) != keys.FnNone
	switch {
	case e.Kind == input.Press && !both:
		a.function(a.fnAction(e.Button))
	case e.Kind == input.Press && a.held(other) && !a.fnPair:
		a.fnPair = true
		a.function(a.opts.Prefs.String(keys.FnBoth))
	case e.Kind == input.Release && a.fnPair:
		if !a.held(input.F1) && !a.held(input.F2) {
			a.fnPair = false // both let go: the pair is done
		}
	case e.Kind == input.Release && both:
		a.function(a.fnAction(e.Button))
	}
}

// function does action, a function button's. With the screen off, only what
// works on the music, and Screen off, which turns it back on.
func (a *App) function(action string) {
	if a.dark && !fnMusic(action) && action != keys.FnScreen {
		return
	}
	p := a.opts.Player
	if p == nil && action != keys.FnScreen {
		return
	}
	switch action {
	case keys.FnPlayPause:
		p.Toggle()
	case keys.FnNext:
		p.Next()
	case keys.FnPrev:
		p.Prev()
	case keys.FnBack30, keys.FnForward30:
		if s := p.State(); s.Queued && !s.Track.Live() {
			d := fnSkip
			if action == keys.FnBack30 {
				d = -d
			}
			p.Seek(min(max(s.Elapsed+d, 0), max(s.Duration-time.Second, 0)))
		}
	case keys.FnShuffle:
		s := p.State()
		if audiobooks.IsBook(s.Track.Path) {
			return // a book's parts keep their order
		}
		p.SetShuffle(!s.Shuffle)
		a.fnToast(map[bool]string{true: "Shuffle on", false: "Shuffle off"}[!s.Shuffle])
	case keys.FnRepeat:
		p.CycleRepeat()
		a.fnToast("Repeat: " + repeatName(p.State().Repeat))
	case keys.FnSleep:
		m := screens.NextSleep(p.Sleep().Mode, 1, p.State().Track.Live())
		p.SetSleep(m)
		a.fnToast("Sleep timer: " + screens.SleepLabel(m))
	case keys.FnScreen:
		a.setDark(!a.dark)
	case keys.FnPlaylist:
		t := p.State().Track
		if _, ok := browse.EntryOf(t); !ok {
			a.Toast("Only songs on your SD card or from Spotify can go in a playlist")
			return
		}
		if a.shell.open >= 0 {
			a.shell.closeOverlay(time.Now())
		}
		browse.AddToPlaylist(a, t, nil)
	case keys.FnNowPlaying:
		if p.State().Queued {
			a.showNowPlaying()
		}
	case keys.FnAlbum:
		a.goToAlbum(p.State())
	case keys.FnShuffleAll:
		if a.ix == nil || len(a.ix.Songs) == 0 {
			a.fnToast("No songs to shuffle")
			return
		}
		if a.dark {
			browse.ShuffleAll(p, a.ix) // the screen stays off
		} else {
			browse.ShuffleAll(a.player, a.ix) // and Now Playing opens
		}
	}
	a.dirty = true
}

// fnToast says what a function button did, while the screen's on to show it.
func (a *App) fnToast(msg string) {
	if !a.dark {
		a.Toast(msg)
	}
}

// repeatName names a repeat mode for a toast.
func repeatName(r player.Repeat) string {
	switch r {
	case player.RepeatOne:
		return "this song"
	case player.RepeatAll:
		return "all"
	}
	return "off"
}

// goToAlbum opens the album of the song playing on the Library tab, or for
// an audiobook its chapters on the Audiobooks tab. A song streamed opens
// your copy of its album, if the library has one.
func (a *App) goToAlbum(s player.State) {
	if !s.Queued {
		return
	}
	t := s.Track
	if audiobooks.IsBook(t.Path) {
		if b, ok := audiobooks.Lookup(t.Path); ok && a.books != nil {
			a.openOn(widgets.TabAudiobooks, a.books.Chapters(b))
			return
		}
	}
	var al *library.Album
	if a.ix != nil {
		if t.Path != "" {
			al = a.ix.AlbumOf(t.Path)
		}
		if al == nil && t.Album != "" {
			al = a.ix.Album(cmp.Or(t.AlbumArtist, t.Artist), t.Album)
		}
	}
	if al == nil {
		a.Toast("This song's album isn't in your library")
		return
	}
	a.openOn(widgets.TabLibrary, browse.NewAlbumPage(a, a.player, al))
}

// openOn shows page on tab, closing Now Playing or the Queue if open; with
// the tab hidden, on the tab shown.
func (a *App) openOn(tab int, page screens.Screen) {
	if slices.Contains(a.shell.tabs(), tab) {
		a.ShowTab(tab)
	} else if a.shell.open >= 0 {
		a.shell.closeOverlay(time.Now())
	}
	a.Push(page)
}
