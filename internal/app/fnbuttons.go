package app

import (
	"time"

	"github.com/ujjwal313/boombrick/internal/audiobooks"
	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/screens/browse"
	keys "github.com/ujjwal313/boombrick/internal/settings"
)

// fnSkip is how far Back 30 s and Forward 30 s go.
const fnSkip = 30 * time.Second

// fnAction is what the function button b is set to do, from Settings.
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
		keys.FnShuffle, keys.FnRepeat, keys.FnSleep:
		return true
	}
	return false
}

// function does what a function button is set to, on its press. With the
// screen off, only what works on the music, and Screen off, which turns it
// back on.
func (a *App) function(b input.Button) {
	action := a.fnAction(b)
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
