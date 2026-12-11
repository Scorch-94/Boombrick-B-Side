package app

import (
	"errors"
	"github.com/ujjwal313/boombrick/internal/library"
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/screens/browse"
	keys "github.com/ujjwal313/boombrick/internal/settings"
	"io"
	"log/slog"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
)

// fakeMenu records what reaches it while open.
type fakeMenu struct {
	page
	open bool
	due  time.Time // when its sleep timer next changes; zero for none
}

func (m *fakeMenu) Open(time.Time)                  { m.open = true }
func (m *fakeMenu) IsOpen() bool                    { return m.open }
func (m *fakeMenu) Visible(time.Time) bool          { return m.open }
func (m *fakeMenu) Due(time.Time) (time.Time, bool) { return m.due, !m.due.IsZero() }

func (m *fakeMenu) Handle(e input.Event, now time.Time) bool {
	m.got = append(m.got, e.Button)
	if e.Button == input.B || e.Button == input.Menu {
		m.open = false
	}
	return true
}

// menuClaimer keeps Menu for itself, as a screen with a dialog open does.
type menuClaimer struct{ page }

func (c *menuClaimer) Claims(b input.Button) bool { return b == input.Menu }

func TestMenuOpensTheQuickMenu(t *testing.T) {
	s, tabs, np := testShell()
	m := &fakeMenu{}
	s.menu = m
	if s.handle(press(input.Menu), t0) || m.open {
		t.Fatal("the quick menu opened before Menu was let go")
	}
	if !s.handle(release(input.Menu), t0) || !m.open {
		t.Fatal("letting Menu go didn't open the quick menu")
	}
	for _, b := range []input.Button{input.L1, input.Start, input.A, input.B} {
		s.handle(press(b), t0)
	}
	if !slices.Equal(m.got, []input.Button{input.L1, input.Start, input.A, input.B}) || len(tabs[0].got) > 0 || s.open >= 0 || s.tab != 0 {
		t.Fatalf("with the menu open: menu got %v, tab %v, overlay %d, tab %d", m.got, tabs[0].got, s.open, s.tab)
	}
	// Over an overlay too.
	s.handle(press(input.Start), t0)
	s.handle(press(input.Menu), t0)
	s.handle(release(input.Menu), t0)
	if !m.open || s.overlay() != np {
		t.Fatal("Menu over Now Playing didn't open the menu over it")
	}
}

// NextUI sets the brightness with Menu held and the volume buttons: that
// chord doesn't open the quick menu.
func TestAMenuChordDoesNotOpenTheMenu(t *testing.T) {
	s, _, _ := testShell()
	m := &fakeMenu{}
	s.menu = m
	for _, e := range []input.Event{press(input.Menu), press(input.VolUp), release(input.VolUp), release(input.Menu)} {
		s.handle(e, t0)
	}
	if m.open {
		t.Fatal("Menu with volume up opened the quick menu")
	}
	s.handle(press(input.Menu), t0)
	s.handle(release(input.Menu), t0)
	if !m.open {
		t.Fatal("Menu alone, after a chord, didn't open it")
	}
}

func TestAScreenCanKeepMenu(t *testing.T) {
	tab := &menuClaimer{page{name: "downloads"}}
	s := newShell(tab)
	m := &fakeMenu{}
	s.menu = m
	s.handle(press(input.Menu), t0)
	if m.open || !slices.Equal(tab.got, []input.Button{input.Menu}) {
		t.Fatal("Menu went past the screen keeping it")
	}
	s.handle(release(input.Menu), t0)
	if m.open {
		t.Fatal("letting go of Menu kept by the screen opened the quick menu")
	}
}

// An overlay may keep a button, as Settings keeps Start with its dialog open.
type startKeeper struct{ page }

func (k *startKeeper) Claims(b input.Button) bool { return b == input.Start }

func TestAnOverlayCanKeepAButton(t *testing.T) {
	s := newShell(&page{name: "home"})
	keeper := &startKeeper{page{name: "settings"}}
	s.overlays = []overlay{{button: input.Select, screen: keeper}, {button: input.Start, screen: &page{name: "now playing"}}}
	s.openOverlay(0, t0)
	s.handle(press(input.Start), t0)
	if s.open != 0 || !slices.Equal(keeper.got, []input.Button{input.Start}) {
		t.Fatal("Start left an overlay that keeps it")
	}
}

// tickingPage shows a time that moves on by itself.
type tickingPage struct {
	page
	due time.Time
}

func (p *tickingPage) Due(time.Time) (time.Time, bool) { return p.due, true }

func TestDueIsTheSoonestChange(t *testing.T) {
	tab := &tickingPage{page: page{name: "settings"}, due: t0.Add(800 * time.Millisecond)}
	s := newShell(tab)
	m := &fakeMenu{due: t0.Add(300 * time.Millisecond)}
	s.menu = m
	if d, ok := s.due(t0); !ok || d != tab.due {
		t.Fatalf("due %v, %v with the menu closed; want the screen's", d.Sub(t0), ok)
	}
	m.open = true
	if d, ok := s.due(t0); !ok || d != m.due {
		t.Fatalf("due %v, %v with the menu open; want the menu's", d.Sub(t0), ok)
	}
	a := &App{shell: s, repeat: input.NewRepeater(), fade: newAccentFade(theme.Fallback()), ui: &ui.Context{}}
	if got := a.timeout(t0, t0.Add(100*time.Millisecond)); got != 200*time.Millisecond {
		t.Fatalf("sleep %v, want until the menu's timer changes", got)
	}
}

// lamp is a backlight.
type lamp struct {
	off       bool
	fail      bool
	offs, ons int
	level     int
	steps     []int
}

func (l *lamp) Off() error {
	if l.fail {
		return errors.New("no display driver")
	}
	l.off, l.offs = true, l.offs+1
	return nil
}

func (l *lamp) On() error { l.off, l.ons = false, l.ons+1; return nil }

func (l *lamp) Step(delta int) (int, error) {
	l.level = min(max(l.level+delta, 0), 10)
	l.steps = append(l.steps, delta)
	return l.level, nil
}

func darkApp(light Backlight) (*App, *page) {
	tab := &page{name: "home"}
	a := &App{shell: newShell(tab), repeat: input.NewRepeater(),
		fade: newAccentFade(theme.Fallback()), ui: &ui.Context{},
		opts: Options{Backlight: light, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}}
	return a, tab
}

func release(b input.Button) input.Event { return input.Event{Button: b, Kind: input.Release} }

func TestPowerTurnsTheScreenOffAndOn(t *testing.T) {
	l := &lamp{}
	a, tab := darkApp(l)
	a.dispatch(press(input.Power))
	a.dispatch(release(input.Power))
	if !a.dark || !l.off {
		t.Fatalf("a short press of Power: dark %v, light off %v", a.dark, l.off)
	}
	a.dispatch(press(input.A))
	a.dispatch(press(input.Menu))
	if len(tab.got) > 0 {
		t.Fatalf("buttons reached the screen while it was off: %v", tab.got)
	}
	a.dispatch(press(input.Power))
	a.dispatch(release(input.Power))
	if a.dark || l.off || l.ons != 1 {
		t.Fatalf("a second press: dark %v, light off %v, %d turned on", a.dark, l.off, l.ons)
	}
	a.dispatch(press(input.A))
	if !slices.Equal(tab.got, []input.Button{input.A}) {
		t.Fatal("buttons don't reach the screen once it is on again")
	}
}

// remote records what the buttons heard with the screen off ask of the music.
type remote struct{ got []string }

func (r *remote) Prev()   { r.got = append(r.got, "prev") }
func (r *remote) Next()   { r.got = append(r.got, "next") }
func (r *remote) Toggle() { r.got = append(r.got, "toggle") }

// With the screen off, L1 and R1 skip back and on and A plays or pauses; held,
// they don't repeat, and the rest are ignored.
func TestTheMusicsButtonsWithTheScreenOff(t *testing.T) {
	a, tab := darkApp(&lamp{})
	r := &remote{}
	a.music = r
	a.setDark(true)
	for _, e := range []input.Event{press(input.R1), release(input.R1), press(input.L1), press(input.A),
		{Button: input.R1, Kind: input.Repeat}, press(input.B), press(input.Start), press(input.Down)} {
		a.dispatch(e)
	}
	if !slices.Equal(r.got, []string{"next", "prev", "toggle"}) {
		t.Fatalf("the music was asked for %v", r.got)
	}
	if len(tab.got) > 0 || !a.dark {
		t.Fatalf("with the screen off the screen heard %v; dark %v", tab.got, a.dark)
	}
}

// With the setting on, Left and Right skip too, but not held, and not with
// the buttons locked; with it off, they do nothing.
func TestTheDpadWithTheScreenOff(t *testing.T) {
	a, tab := darkApp(&lamp{})
	prefs := switchPrefs{keys.DarkDpad: "false"}
	a.opts.Prefs = prefs
	r := &remote{}
	a.music = r
	a.setDark(true)
	a.dispatch(press(input.Right))
	if len(r.got) > 0 {
		t.Fatalf("with the setting off, Right asked for %v", r.got)
	}
	prefs[keys.DarkDpad] = "true"
	for _, e := range []input.Event{press(input.Right), {Button: input.Right, Kind: input.Repeat}, release(input.Right),
		press(input.Left), press(input.Up)} {
		a.dispatch(e)
	}
	if !slices.Equal(r.got, []string{"next", "prev"}) || len(tab.got) > 0 || !a.dark {
		t.Fatalf("the music was asked for %v, the screen heard %v; dark %v", r.got, tab.got, a.dark)
	}
	prefs[keys.LockDark] = "true"
	a.dispatch(press(input.Right))
	if len(r.got) != 2 {
		t.Fatalf("locked, Right asked for %v", r.got)
	}
}

type cpuModes struct{ got []bool }

func (c *cpuModes) Save(on bool) { c.got = append(c.got, on) }

// With the setting on, the screen going off puts the CPU in power save, and
// coming on takes it out; with it off, the CPU stays as it is.
func TestPowerSaveWithTheScreenOff(t *testing.T) {
	a, _ := darkApp(&lamp{})
	prefs := switchPrefs{keys.DarkPowerSave: "true"}
	cpu := &cpuModes{}
	a.opts.Prefs, a.opts.CPU = prefs, cpu
	a.setDark(true)
	a.setDark(false)
	prefs[keys.DarkPowerSave] = "false"
	a.setDark(true)
	if !slices.Equal(cpu.got, []bool{true, false, false}) {
		t.Fatalf("the CPU was asked for %v", cpu.got)
	}
}

// With the backlight off nothing is drawn, however often something changes;
// the test's context has no canvas, so a frame would panic.
func TestNothingIsDrawnWithTheLightOff(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.setDark(true)
	for range 3 {
		a.dirty = true
		a.darkFrame()
	}
	if a.dirty {
		t.Fatal("the change is still waiting to be drawn")
	}
}

// A key Boombrick has no use for, as the Brick's volume keys may be, still
// makes a chord of Menu, so NextUI's brightness doesn't open the quick menu.
func TestAnUnusedKeyMakesAChordOfMenu(t *testing.T) {
	a, _ := darkApp(nil)
	m := &fakeMenu{}
	a.shell.menu = m
	a.dispatch(press(input.Menu))
	a.event(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Scancode: 128}})
	a.dispatch(release(input.Menu))
	if m.open {
		t.Fatal("Menu with a key Boombrick doesn't use opened the quick menu")
	}
}

// lateClaimer keeps Menu once its dialog opens.
type lateClaimer struct {
	page
	dialog bool
}

func (c *lateClaimer) Claims(b input.Button) bool { return c.dialog && b == input.Menu }

// A dialog that opens while Menu is down keeps the quick menu from opening
// over it.
func TestADialogOpenedWhileMenuIsDownKeepsIt(t *testing.T) {
	tab := &lateClaimer{page: page{name: "settings"}}
	s := newShell(tab)
	m := &fakeMenu{}
	s.menu = m
	s.handle(press(input.Menu), t0)
	tab.dialog = true
	s.handle(release(input.Menu), t0)
	if m.open {
		t.Fatal("the quick menu opened over the dialog")
	}
}

func TestScreenOffWithoutABacklight(t *testing.T) {
	a, _ := darkApp(&lamp{fail: true})
	a.setDark(true)
	if !a.dark || a.lightOff || !a.dirty {
		t.Fatalf("dark %v, light off %v, dirty %v; want dark, a black frame to draw", a.dark, a.lightOff, a.dirty)
	}
	a.setDark(false) // nothing to turn on
}

func TestQuittingTurnsTheLightBackOn(t *testing.T) {
	l := &lamp{}
	a, _ := darkApp(l)
	a.setDark(true)
	a.lightUp()
	if l.off || l.ons != 1 {
		t.Fatal("the light stays off after quitting with the screen off")
	}
	a.lightUp()
	if l.ons != 1 {
		t.Fatal("the light was turned on twice")
	}
}

func TestHoldingPowerPowersOff(t *testing.T) {
	a, _ := darkApp(nil)
	asked := 0
	a.opts.PowerOff = func() error { asked++; return nil }
	a.dispatch(press(input.Power))
	// Pressed at t0, well before a minute ends: in a minute's last second the
	// clock's tick comes before the hold's end, and the sleep is shorter.
	a.powerAt = t0
	if a.powerHeld(a.powerAt.Add(powerHold / 2)) {
		t.Fatal("powered off half a hold in")
	}
	if got := a.timeout(a.powerAt, a.powerAt); got != powerHold {
		t.Fatalf("sleep %v while Power is held, want %v", got, powerHold)
	}
	if !a.powerHeld(a.powerAt.Add(powerHold)) || !a.quit || asked != 1 {
		t.Fatalf("held for %v: quit %v, NextUI asked %d times", powerHold, a.quit, asked)
	}
	a.dispatch(release(input.Power))
	if a.dark {
		t.Fatal("letting go after the hold turned the screen off")
	}
}

// Where the firmware keeps Power, as Knulli suspends with it and shuts down
// when it is held, Boombrick neither turns the screen off with it nor
// quits when it is held.
func TestFirmwarePowerIsLeftAlone(t *testing.T) {
	l := &lamp{}
	a, tab := darkApp(l)
	a.opts.FirmwarePower = true
	asked := 0
	a.opts.PowerOff = func() error { asked++; return nil }
	a.dispatch(press(input.Power))
	if a.powerHeld(time.Now().Add(powerHold)) || a.quit || asked > 0 {
		t.Fatal("holding Power quit")
	}
	a.dispatch(release(input.Power))
	if a.dark || l.off || len(tab.got) > 0 {
		t.Fatalf("Power: dark %v, light off %v, the screen heard %v", a.dark, l.off, tab.got)
	}
}

// With Power the firmware's, a screen turned off from the quick menu comes
// back on with any button the music doesn't use, which goes no further.
func TestAnyButtonTurnsTheScreenOnWhenTheFirmwareHasPower(t *testing.T) {
	l := &lamp{}
	a, tab := darkApp(l)
	a.opts.FirmwarePower = true
	r := &remote{}
	a.music = r
	a.setDark(true)
	a.dispatch(press(input.A))
	a.dispatch(release(input.A))
	if !a.dark || !slices.Equal(r.got, []string{"toggle"}) {
		t.Fatalf("A: dark %v, the music was asked for %v", a.dark, r.got)
	}
	a.dispatch(press(input.B))
	if a.dark || l.off || len(tab.got) > 0 {
		t.Fatalf("B: dark %v, light off %v, the screen heard %v", a.dark, l.off, tab.got)
	}
}

func TestNothingTicksWhileDark(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.last.Playing = true
	a.setDark(true)
	if got := a.timeout(t0, t0); got < 10*time.Second {
		t.Fatalf("sleep %v with the screen off and music playing, want until the clock's next minute", got)
	}
}

// When the background player can't take the music, the app says so and
// carries on.
func TestPlayInBackgroundFails(t *testing.T) {
	s, _, _ := testShell()
	a := &App{shell: s, closed: true, opts: Options{Log: slog.New(slog.DiscardHandler),
		Background: func() error { return errors.New("no answer") }}}
	a.playInBackground()
	for end := time.Now().Add(2 * time.Second); !a.handFailed.Load(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the failure never came")
		}
	}
	a.backgroundNews()
	if s.toast != "Couldn’t play in the background" {
		t.Fatalf("toast %q", s.toast)
	}
}

// While the music is handed over, a second pick does nothing and the buttons
// reach no screen, though their press and release are still counted; when it
// fails, input comes back.
func TestInputWaitsWhileHandingOver(t *testing.T) {
	a, tab := darkApp(nil)
	a.closed = true
	unblock := make(chan struct{})
	var entered atomic.Int32
	a.opts.Background = func() error {
		entered.Add(1)
		<-unblock
		return errors.New("no answer")
	}
	a.playInBackground()
	a.playInBackground()
	for end := time.Now().Add(2 * time.Second); entered.Load() == 0; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the hand-over never began")
		}
	}
	time.Sleep(50 * time.Millisecond) // time for a second hand-over to begin, were it let
	if n := entered.Load(); n != 1 {
		t.Fatalf("Background entered %d times while handing over, want 1", n)
	}
	a.dispatch(press(input.Down))
	if _, held := a.repeat.Next(); !held || len(tab.got) > 0 {
		t.Fatalf("during the hand-over: Down held %v, the screen heard %v", held, tab.got)
	}
	a.dispatch(release(input.Down))
	if _, held := a.repeat.Next(); held {
		t.Fatal("a button let go during the hand-over is stuck")
	}
	close(unblock)
	for end := time.Now().Add(2 * time.Second); !a.handFailed.Load(); time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the failure never came")
		}
	}
	time.Sleep(50 * time.Millisecond)
	if n := entered.Load(); n != 1 {
		t.Fatalf("Background entered %d times in all, want 1", n)
	}
	if a.handing.Load() {
		t.Fatal("still handing over after the failure")
	}
	a.backgroundNews()
	if a.shell.toast != "Couldn’t play in the background" {
		t.Fatalf("toast %q", a.shell.toast)
	}
	a.dispatch(press(input.A))
	if !slices.Equal(tab.got, []input.Button{input.A}) {
		t.Fatalf("input didn't come back: %v", tab.got)
	}
}

func TestVolumeChangedShowsThePill(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.closed = true // no SDL here to wake
	a.VolumeChanged(0)
	if a.shell.volumeOn {
		t.Fatal("the pill showed before the loop looked")
	}
	a.volumeNews(t0)
	if !a.shell.volumeOn || a.shell.volume != 0 || !a.dirty || a.volume.Load() != 0 {
		t.Fatalf("level 0: on %v, level %d, dirty %v, flag %d", a.shell.volumeOn, a.shell.volume, a.dirty, a.volume.Load())
	}
	a.dirty = false
	a.volumeNews(t0)
	if a.dirty {
		t.Fatal("a volume change was shown twice")
	}
	a.VolumeChanged(17)
	a.volumeNews(t0.Add(time.Second))
	if a.shell.volume != 17 {
		t.Fatalf("level %d, want 17", a.shell.volume)
	}
}

// volumeWatcher records what the app tells it.
type volumeWatcher struct {
	presses int
	paused  []bool
}

func (v *volumeWatcher) Pressed()          { v.presses++ }
func (v *volumeWatcher) Pause(paused bool) { v.paused = append(v.paused, paused) }

// Every button pressed, even one Boombrick doesn't use, has the volume read.
// With the screen off the volume watcher and the status reader wait, and they
// carry on as it comes back on.
func TestTheReadersFollowTheScreen(t *testing.T) {
	a, _ := darkApp(&lamp{})
	v := &volumeWatcher{}
	a.opts.Volume = v
	a.lit = make(chan bool, 1)
	a.event(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Scancode: 128}})
	a.event(&sdl.JoyButtonEvent{Type: sdl.JOYBUTTONDOWN, Button: 14, State: sdl.PRESSED})
	a.event(&sdl.JoyButtonEvent{Type: sdl.JOYBUTTONUP, Button: 14, State: sdl.RELEASED})
	if v.presses != 2 {
		t.Fatalf("the volume watcher heard %d presses, want 2", v.presses)
	}
	a.setDark(true)
	if on := <-a.lit; on || !slices.Equal(v.paused, []bool{true}) {
		t.Fatalf("screen off: lit %v, volume paused %v", on, v.paused)
	}
	a.setDark(false)
	if on := <-a.lit; !on || !slices.Equal(v.paused, []bool{true, false}) {
		t.Fatalf("screen on: lit %v, volume paused %v", on, v.paused)
	}
}

func TestVolumeChangedWithTheScreenOffShowsNothing(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.closed = true
	a.dark = true
	a.VolumeChanged(9)
	a.volumeNews(t0)
	if a.shell.volumeOn || a.volume.Load() != 0 {
		t.Fatal("the pill showed with the screen off, or the news was kept")
	}
}

// Menu held with the volume buttons steps the brightness, saying the level,
// and Menu coming up after doesn't open the quick menu; Menu and Start quit.
func TestMenuChords(t *testing.T) {
	light := &lamp{level: 5}
	a, _ := darkApp(light)
	a.opts.QuitChord = true
	a.dispatch(press(input.Menu))
	a.dispatch(press(input.VolUp))
	a.dispatch(input.Event{Button: input.VolUp, Kind: input.Repeat})
	a.dispatch(release(input.VolUp))
	a.dispatch(press(input.VolDown))
	a.dispatch(release(input.VolDown))
	a.dispatch(release(input.Menu))
	if len(light.steps) != 3 || light.level != 6 || a.shell.toast != "Brightness 6 of 10" {
		t.Fatalf("steps %v, level %d, toast %q", light.steps, light.level, a.shell.toast)
	}
	if a.shell.menu != nil && a.shell.menu.IsOpen() {
		t.Fatal("the quick menu opened after the chord")
	}
	a.dispatch(press(input.VolUp)) // without Menu: the volume's, not ours
	if len(light.steps) != 3 {
		t.Fatal("the volume button alone stepped the brightness")
	}
	a.dispatch(press(input.Menu))
	a.dispatch(press(input.Start))
	if !a.quit {
		t.Fatal("Menu and Start should quit")
	}
}

// Locked, no button does anything with the screen off: only Power turns it
// back on, or Menu where the firmware keeps Power.
func TestLockedButtonsWithTheScreenOff(t *testing.T) {
	a, tab := darkApp(&lamp{})
	a.opts.Prefs = switchPrefs{keys.LockDark: "true", keys.FnF1: keys.FnScreen}
	r := &remote{}
	a.music = r
	a.setDark(true)
	for _, b := range []input.Button{input.R1, input.L1, input.A, input.Menu, input.F1} {
		a.dispatch(press(b))
		a.dispatch(release(b))
	}
	if len(r.got) > 0 || len(tab.got) > 0 || !a.dark {
		t.Fatalf("locked, the music heard %v, the screen %v; dark %v", r.got, tab.got, a.dark)
	}
	a.dispatch(press(input.Power))
	a.dispatch(release(input.Power))
	if a.dark {
		t.Fatal("Power didn't turn the screen on")
	}
	a.opts.FirmwarePower = true
	a.setDark(true)
	a.dispatch(press(input.A))
	if !a.dark || len(r.got) > 0 {
		t.Fatal("A did something, locked")
	}
	a.dispatch(press(input.Menu))
	if a.dark {
		t.Fatal("Menu didn't turn the screen on where the firmware keeps Power")
	}
}

// Locked with the screen off, Lock / unlock still works, from whichever press
// it's set to, so the same press locks and unlocks without turning the screen
// on; nothing else does.
func TestUnlockWithTheScreenOff(t *testing.T) {
	a, tab := darkApp(&lamp{})
	prefs := switchPrefs{keys.LockDark: "true", keys.FnBoth: keys.FnLock, keys.FnF1: keys.FnPlayPause}
	a.opts.Prefs = prefs
	r := &remote{}
	a.music = r
	a.setDark(true)
	both := func() {
		a.dispatch(press(input.F1))
		a.dispatch(press(input.F2))
		a.dispatch(release(input.F2))
		a.dispatch(release(input.F1))
	}
	a.dispatch(press(input.F1))
	a.dispatch(release(input.F1))
	if prefs[keys.LockDark] != "true" || len(r.got) > 0 {
		t.Fatalf("F1 alone acted while locked: %v", r.got)
	}
	both()
	if prefs[keys.LockDark] != "false" || !a.dark || len(tab.got) > 0 {
		t.Fatalf("F1 + F2 didn't unlock with the screen off: lock %q, dark %v", prefs[keys.LockDark], a.dark)
	}
	both()
	if prefs[keys.LockDark] != "true" || !a.dark {
		t.Fatalf("F1 + F2 didn't lock again: lock %q", prefs[keys.LockDark])
	}
}

// A function button does what it's set to, from any screen, and the screen
// never hears it.
func TestFunctionButtons(t *testing.T) {
	a, tab := darkApp(&lamp{})
	a.opts.Prefs = switchPrefs{keys.FnF1: keys.FnScreen}
	a.dispatch(press(input.F1))
	a.dispatch(release(input.F1))
	if !a.dark {
		t.Fatal("F1 set to Screen off didn't turn it off")
	}
	a.dispatch(press(input.F1))
	if a.dark {
		t.Fatal("F1 didn't turn the screen back on")
	}
	a.dispatch(press(input.F2)) // set to nothing
	if len(tab.got) > 0 {
		t.Fatalf("the screen heard %v", tab.got)
	}
}

// F1 and F2 together do the pair's action, and neither's own; with a pair
// set, one alone acts as it's let go.
func TestFunctionButtonPair(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.opts.Prefs = switchPrefs{keys.FnBoth: keys.FnScreen, keys.FnF1: keys.FnScreen, keys.FnF2: keys.FnScreen}
	a.dispatch(press(input.F1))
	if a.dark {
		t.Fatal("F1 acted as it was pressed, with a pair set")
	}
	a.dispatch(press(input.F2))
	if !a.dark {
		t.Fatal("F1 + F2 didn't do the pair's action")
	}
	a.dispatch(release(input.F1))
	a.dispatch(release(input.F2))
	if !a.dark {
		t.Fatal("letting the pair go did F1's or F2's own action too")
	}
	a.dispatch(press(input.F2))
	a.dispatch(release(input.F2))
	if a.dark {
		t.Fatal("F2 alone, let go, didn't do its own action")
	}
}

// Go to album opens the album of the song playing, by its file or, for a
// song streamed, by its album's name; one not in the library says so.
func TestGoToAlbum(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.ix = library.NewIndex([]library.Album{{Title: "Copper Season", Artist: "Odalys", Tracks: []library.Track{
		{Path: "/m/1.flac", Title: "Rust", Artist: "Odalys", Album: "Copper Season"}}}})
	for _, tr := range []player.Track{
		{Path: "/m/1.flac"},
		{SpotifyID: "4uLU6hMCjMI75M1A2tKUQC", Album: "Copper Season", Artist: "Odalys"},
	} {
		a.goToAlbum(player.State{Queued: true, Track: tr})
		pg, ok := a.shell.top().(*browse.AlbumPage)
		if !ok {
			t.Fatalf("%+v: the top page is %T", tr, a.shell.top())
		}
		if pg == nil {
			t.Fatal("no page")
		}
		a.shell.pop(time.Now())
	}
	a.goToAlbum(player.State{Queued: true, Track: player.Track{SpotifyID: "4uLU6hMCjMI75M1A2tKUQC", Album: "Elsewhere"}})
	if _, ok := a.shell.top().(*browse.AlbumPage); ok || a.shell.toast != "This song's album isn't in your library" {
		t.Fatalf("an album not in the library opened, toast %q", a.shell.toast)
	}
}

// The status bar's lock follows Lock buttons with the screen off.
func TestLockShowsInTheStatusBar(t *testing.T) {
	a, _ := darkApp(&lamp{})
	p := switchPrefs{}
	a.opts.Prefs = p
	if a.locked() {
		t.Fatal("locked by default")
	}
	p[keys.LockDark] = "true"
	if !a.locked() {
		t.Fatal("not locked once switched on")
	}
}

// With a double tap set, two taps in time do its action, and one tap does
// its own once no second came.
func TestFunctionButtonDoubleTap(t *testing.T) {
	a, _ := darkApp(&lamp{})
	p := switchPrefs{keys.FnF1: keys.FnScreen, keys.FnF1Double: keys.FnLock}
	a.opts.Prefs = p
	t0 := time.Now()
	tap := func(at time.Time) {
		a.down[input.F1] = true
		a.fnEvent(press(input.F1), at)
		a.down[input.F1] = false
		a.fnEvent(release(input.F1), at)
	}
	tap(t0)
	a.fnTick(t0.Add(100 * time.Millisecond))
	if a.dark {
		t.Fatal("one tap acted before a second could come")
	}
	tap(t0.Add(200 * time.Millisecond))
	a.fnTick(t0.Add(time.Second))
	if a.dark || !a.locked() {
		t.Fatalf("a double tap: dark %v, locked %v", a.dark, a.locked())
	}
	tap(t0.Add(2 * time.Second))
	if due, ok := a.fnDue(); !ok || !due.Equal(t0.Add(2*time.Second+doubleTap)) {
		t.Fatalf("due %v, %v", due, ok)
	}
	a.fnTick(t0.Add(3 * time.Second))
	if !a.dark {
		t.Fatal("one tap didn't act once no second came")
	}
}

// Go to artist opens the artist of the song playing; one not in the library
// says so.
func TestGoToArtist(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.ix = library.NewIndex([]library.Album{{Title: "Copper Season", Artist: "Odalys", Tracks: []library.Track{
		{Path: "/m/1.flac", Title: "Rust", Artist: "Odalys", Album: "Copper Season"}}}})
	a.goToArtist(player.State{Queued: true, Track: player.Track{SpotifyID: "4uLU6hMCjMI75M1A2tKUQC", Artist: "odalys"}})
	if _, ok := a.shell.top().(*browse.ArtistPage); !ok {
		t.Fatalf("the top page is %T", a.shell.top())
	}
	a.shell.pop(time.Now())
	a.goToArtist(player.State{Queued: true, Track: player.Track{SpotifyID: "4uLU6hMCjMI75M1A2tKUQC", Artist: "Nobody"}})
	if a.shell.toast != "This song's artist isn't in your library" {
		t.Fatalf("toast %q", a.shell.toast)
	}
}

// A function button set to Search opens the Library's search.
func TestFunctionButtonSearch(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.opts.Prefs = switchPrefs{keys.FnF2: keys.FnSearch}
	a.ix = library.NewIndex(nil)
	a.dispatch(press(input.F2))
	if _, ok := a.shell.top().(*browse.Search); !ok {
		t.Fatalf("the top page is %T", a.shell.top())
	}
}

// With a long press set, F1 held half a second does it, and letting go then
// does nothing more; a short press does F1's own action as it's let go.
func TestFunctionButtonLongPress(t *testing.T) {
	a, _ := darkApp(&lamp{})
	a.opts.Prefs = switchPrefs{keys.FnF1Long: keys.FnScreen, keys.FnF1: keys.FnLock}
	a.dispatch(press(input.F1))
	if a.dark || a.locked() {
		t.Fatal("F1 acted as it was pressed, with a long press set")
	}
	if due, ok := a.fnDue(); !ok || due.Before(time.Now().Add(longPress-50*time.Millisecond)) {
		t.Fatalf("long press due %v, %v", due, ok)
	}
	a.fnTick(time.Now().Add(longPress / 2))
	if a.dark {
		t.Fatal("the long press acted too soon")
	}
	a.fnTick(time.Now().Add(longPress))
	if !a.dark {
		t.Fatal("held, F1 didn't do its long press")
	}
	a.dispatch(release(input.F1))
	if a.locked() {
		t.Fatal("letting go after a long press did F1's own action too")
	}
	a.dispatch(press(input.F1))
	a.dispatch(release(input.F1))
	a.fnTick(time.Now().Add(longPress))
	if !a.locked() || !a.dark {
		t.Fatalf("a short press: locked %v, dark %v", a.locked(), a.dark)
	}
}

// Menu tapped twice goes Home, at the top of its tab; tapped once, then again
// later, it opens and closes the menu as before.
func TestMenuDoubleTapGoesHome(t *testing.T) {
	home, lib := &page{name: "home"}, &page{name: "library"}
	s := newShell(home, lib)
	m := &fakeMenu{}
	s.menu = m
	s.push(&page{name: "album"}, t0)
	s.tab = 1
	s.push(&page{name: "artist"}, t0)
	s.handle(press(input.Menu), t0)
	s.handle(release(input.Menu), t0)
	if !m.open {
		t.Fatal("Menu didn't open the menu")
	}
	s.handle(press(input.Menu), t0.Add(200*time.Millisecond))
	if m.open || s.tab != 0 || len(s.stacks[0]) != 1 {
		t.Fatalf("double tap: menu open %v, tab %d, home depth %d", m.open, s.tab, len(s.stacks[0]))
	}
	s.handle(release(input.Menu), t0.Add(250*time.Millisecond))
	if m.open {
		t.Fatal("letting go of the second tap opened the menu again")
	}
	s.tab = 1
	s.handle(press(input.Menu), t0.Add(time.Second))
	s.handle(release(input.Menu), t0.Add(time.Second))
	s.handle(press(input.Menu), t0.Add(2*time.Second))
	if m.open || s.tab != 1 {
		t.Fatalf("slow second tap: menu open %v, tab %d; want closed, tab kept", m.open, s.tab)
	}
}
