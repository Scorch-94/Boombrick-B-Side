package app

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ujjwal313/boombrick/internal/audio"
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
		keys.FnShuffle, keys.FnRepeat, keys.FnSleep, keys.FnShuffleAll, keys.FnSpeed, keys.FnLock, keys.FnReconnect:
		return true
	}
	return false
}

// doubleTap is how soon a second tap must follow the first to make a double
// tap.
const doubleTap = 300 * time.Millisecond

// fnIndex is b's place in App.fnTaps.
func fnIndex(b input.Button) int {
	if b == input.F2 {
		return 1
	}
	return 0
}

// fnDouble is what a double tap of b is set to do.
func (a *App) fnDouble(b input.Button) string {
	if a.opts.Prefs == nil {
		return keys.FnNone
	}
	if b == input.F2 {
		return a.opts.Prefs.String(keys.FnF2Double)
	}
	return a.opts.Prefs.String(keys.FnF1Double)
}

// longPress is how long a function button is held to make a long press.
const longPress = 500 * time.Millisecond

// fnLongAction is what holding b is set to do.
func (a *App) fnLongAction(b input.Button) string {
	if a.opts.Prefs == nil {
		return keys.FnNone
	}
	if b == input.F2 {
		return a.opts.Prefs.String(keys.FnF2Long)
	}
	return a.opts.Prefs.String(keys.FnF1Long)
}

// fnEvent takes a function button's press or release at now. A button with
// nothing set for a double tap, a long press or both together acts as it's
// pressed. Otherwise it waits: held longPress, the long press's action runs
// (from fnTick) and letting go does nothing more; let go, it acts, unless the
// other was pressed while it was down, which makes the pair, whose action
// runs instead; and with a double tap set, its own action waits doubleTap for
// a second tap, which makes the double tap's action run instead.
func (a *App) fnEvent(e input.Event, now time.Time) {
	if e.Kind == input.Repeat {
		return
	}
	b, i := e.Button, fnIndex(e.Button)
	other := input.F2
	if b == input.F2 {
		other = input.F1
	}
	pair := a.opts.Prefs != nil && a.opts.Prefs.String(keys.FnBoth) != keys.FnNone
	double := a.fnDouble(b) != keys.FnNone
	long := a.fnLongAction(b) != keys.FnNone
	switch e.Kind {
	case input.Press:
		if pair && a.held(other) && !a.fnPair {
			a.fnPair, a.fnTaps, a.fnHolds = true, [2]time.Time{}, [2]time.Time{}
			a.function(a.opts.Prefs.String(keys.FnBoth))
			return
		}
		a.fnLong[i] = false
		if long {
			a.fnHolds[i] = now.Add(longPress)
		}
		if !pair && !double && !long {
			a.function(a.fnAction(b))
		}
	case input.Release:
		a.fnHolds[i] = time.Time{}
		if a.fnLong[i] {
			a.fnLong[i] = false // the long press acted
			return
		}
		if a.fnPair {
			if !a.held(input.F1) && !a.held(input.F2) {
				a.fnPair = false // both let go: the pair is done
			}
			return
		}
		switch {
		case !pair && !double && !long: // it acted as it was pressed
		case !double:
			a.function(a.fnAction(b))
		case !a.fnTaps[i].IsZero():
			a.fnTaps[i] = time.Time{}
			a.function(a.fnDouble(b))
		default:
			a.fnTaps[i] = now.Add(doubleTap) // a second tap may follow
		}
	}
}

// fnTick does a long press's action once a button's been held long enough,
// and a single tap's once no second tap came in time.
func (a *App) fnTick(now time.Time) {
	for i, due := range a.fnHolds {
		if due.IsZero() || now.Before(due) {
			continue
		}
		a.fnHolds[i], a.fnLong[i] = time.Time{}, true
		b := input.F1
		if i == 1 {
			b = input.F2
		}
		a.function(a.fnLongAction(b))
	}
	for i, due := range a.fnTaps {
		if due.IsZero() || now.Before(due) {
			continue
		}
		a.fnTaps[i] = time.Time{}
		b := input.F1
		if i == 1 {
			b = input.F2
		}
		a.function(a.fnAction(b))
	}
}

// fnDue is when a long press, or a single tap waiting for a second, is next
// due.
func (a *App) fnDue() (time.Time, bool) {
	var due time.Time
	for _, d := range append(a.fnTaps[:], a.fnHolds[:]...) {
		if !d.IsZero() && (due.IsZero() || d.Before(due)) {
			due = d
		}
	}
	return due, !due.IsZero()
}

// function does action, a function button's. With the screen off, only what
// works on the music, and Screen off, which turns it back on; and with the
// buttons locked too, only Lock / unlock.
func (a *App) function(action string) {
	if a.dark && !fnMusic(action) && action != keys.FnScreen {
		return
	}
	if a.dark && a.locked() && action != keys.FnLock {
		return // locked: only unlocking
	}
	p := a.opts.Player
	switch action {
	case keys.FnBluetooth:
		if a.bt != nil {
			a.openBluetooth()
		}
		return
	case keys.FnReconnect:
		if a.bt != nil && !a.bt.ReconnectLast() {
			a.fnToast("Bluetooth is busy")
		}
		return
	}
	if p == nil && action != keys.FnScreen && action != keys.FnLock && action != keys.FnSearch {
		return
	}
	switch action {
	case keys.FnPlayPause:
		p.Toggle()
	case keys.FnNext: // in an audiobook, the next chapter
		if a.chapters == nil || !a.chapters.Step(p.State(), 1) {
			p.Next()
		}
	case keys.FnPrev:
		if a.chapters == nil || !a.chapters.Step(p.State(), -1) {
			p.Prev()
		}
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
	case keys.FnArtist:
		a.goToArtist(p.State())
	case keys.FnSearch:
		if a.ix != nil {
			a.openOn(widgets.TabLibrary, browse.NewSearch(a, a.player, a.ix))
		}
	case keys.FnSpeed:
		s := p.State()
		if !s.Queued || !audiobooks.Spoken(s.Track) || a.opts.Prefs == nil {
			a.fnToast("Playback speed is for audiobooks and podcasts")
			return
		}
		x := screens.NextSpeed(audiobooks.ParseSpeed(a.opts.Prefs.String(keys.SpokenSpeed)), 1)
		if x == audiobooks.ParseSpeed(a.opts.Prefs.String(keys.SpokenSpeed)) {
			x = screens.Speeds[0] // at the fastest: round to the slowest
		}
		a.opts.Prefs.Set(keys.SpokenSpeed, strconv.FormatFloat(x, 'f', -1, 64))
		p.SetSpeed(x)
		a.fnToast("Playback speed " + screens.SpeedLabel(x))
	case keys.FnLyrics:
		if a.lyricsAt >= 0 && p.State().Queued && !p.State().Track.Live() {
			a.shell.openOverlay(a.lyricsAt, time.Now())
		}
	case keys.FnQueue:
		a.shell.openOverlay(a.queueAt, time.Now())
	case keys.FnLock:
		if a.opts.Prefs == nil {
			return
		}
		on := !a.locked()
		a.opts.Prefs.SetBool(keys.LockDark, on)
		if a.dark && p != nil {
			p.Sound(audio.Chime(!on)) // no toast to see: a sound says which
		}
		a.fnToast(map[bool]string{true: "Buttons lock with the screen off", false: "Buttons work with the screen off"}[on])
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

// goToArtist opens the artist of the song playing on the Library tab: the
// album's artist, else the song's.
func (a *App) goToArtist(s player.State) {
	if !s.Queued || a.ix == nil {
		return
	}
	t := s.Track
	if t.Path != "" {
		if song := a.ix.Song(t.Path); song != nil {
			t.Artist, t.AlbumArtist = song.Artist, cmp.Or(song.AlbumArtist, song.Artist)
		}
	}
	for _, name := range []string{t.AlbumArtist, t.Artist} {
		if name == "" {
			continue
		}
		for _, ar := range a.ix.Artists {
			if strings.EqualFold(ar.Name, name) {
				a.openOn(widgets.TabLibrary, browse.NewArtistPage(a, a.player, ar))
				return
			}
		}
	}
	a.Toast("This song's artist isn't in your library")
}
