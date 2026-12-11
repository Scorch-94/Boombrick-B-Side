package settings

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/gfx"
	"github.com/ujjwal313/boombrick/internal/ui/text"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// PCSync is B-Side for PC's sync over Wi-Fi: a server that runs while the
// Sync with PC page is open.
type PCSync interface {
	Start() error
	Stop()
	Status() SyncStatus
}

// SyncStatus is what the Sync with PC page shows.
type SyncStatus struct {
	Addr    string   // the Brick's address on the network; "" without Wi-Fi
	Code    string   // the pairing code
	Paired  []string // the PCs paired
	Busy    bool     // a PC is syncing
	Copying bool     // and copying songs from the card
	PC      string   // the PC syncing, or that synced last
	Last    string   // what the last sync did
	LastAt  time.Time
	Err     string
	// How the sync goes: the step, how far through it (Total 0: no count),
	// and what was synced, newest first.
	Stage       string
	Done, Total int
	Feed        []string
}

var (
	codeText = text.Style{Face: text.Outfit, Size: 96, Tabular: true}
	footNote = text.Style{Face: text.Figtree, Size: 20, Tabular: true}
)

// syncPage is Sync with PC: how to pair, the code, and how syncing goes.
type syncPage struct {
	sync  PCSync
	err   string // the server didn't start
	hints []widgets.Hint
	alone bool // opened from the quick menu: B closes Settings
}

func newSyncPage(sy PCSync) *syncPage {
	p := &syncPage{sync: sy, hints: []widgets.Hint{{Key: "B", Label: "Back"}}}
	if err := sy.Start(); err != nil {
		p.err = err.Error()
	}
	return p
}

func (p *syncPage) handle(s *Screen, ev input.Event, now time.Time) bool { return false }

// back stops the server and closes the page.
func (p *syncPage) back(s *Screen) bool {
	p.stop()
	s.sync = nil
	return !p.alone
}

func (p *syncPage) stop() {
	if p.err == "" {
		p.sync.Stop()
	}
	p.err = "stopped"
}

// lines writes s wrapped to the page's width from y, and returns the y under it.
func lines(u *ui.Context, s string, st text.Style, y float32, col color.NRGBA) float32 {
	for _, l := range u.Wrap(s, st, theme.ScreenW-2*side) {
		u.Text(l, st, side, y, col)
		y += u.LineHeight(st)
	}
	return y
}

func (p *syncPage) draw(s *Screen, u *ui.Context) {
	widgets.StatusBar(u)
	header(u, "Sync with PC")
	y := listTop(u) + 8
	paper, ink := theme.Paper, theme.Ink2
	if p.err != "" {
		lines(u, "Sync couldn't start: "+p.err, labelText, y, paper)
		widgets.HintBar(u, p.hints)
		return
	}
	st := p.sync.Status()
	if st.Addr == "" {
		y = lines(u, "Turn on Wi-Fi to sync.", labelText, y, paper)
		lines(u, "The Brick and the PC need to be on the same network. This page finds the network by itself once Wi-Fi is on.", aboutText, y+12, ink)
		widgets.HintBar(u, p.hints)
		return
	}
	if len(st.Paired) == 0 && !st.Busy {
		y = lines(u, "On the PC, open B-Side, then Devices. Choose this Brick under Nearby, then Pair, and type this code:", aboutText, y, ink)
		u.Text(st.Code, codeText, side, y+8, theme.Gold)
		y += 8 + u.LineHeight(codeText) + 8
		y = lines(u, "Waiting for the PC.", labelText, y, paper)
		lines(u, "This Brick is at "+st.Addr+". Keep this page open while syncing.", aboutText, y+12, ink)
		widgets.HintBar(u, p.hints)
		return
	}
	// Busy from the PC's first question to its last word, or while it says
	// it's still at a step (copying songs on after the sync proper ended).
	busy := st.Busy || st.Stage != ""
	var now string
	switch {
	case st.Stage != "":
		now = st.Stage
	case busy:
		now = "Syncing with " + st.PC + "…"
	case st.Err != "":
		now = "Sync stopped: " + st.Err
	case st.Last != "":
		now = "Synced with " + st.PC + " at " + st.LastAt.Format("3:04 PM")
	default:
		now = "Paired with " + strings.Join(st.Paired, ", ") + ". The PC syncs while this page is open."
	}
	if busy && st.Total > 0 {
		now += fmt.Sprintf(" · %d of %d", st.Done, st.Total)
	}
	y = lines(u, now, labelText, y, paper)
	// The bar: how far through the step; sweeping while there's no count.
	y += 10
	bar := gfx.Rect{X: side, Y: y, W: theme.ScreenW - 2*side, H: 10}
	u.Fill(bar, theme.PaperA(0.14))
	switch {
	case busy && st.Total > 0:
		f := float32(min(st.Done, st.Total)) / float32(st.Total)
		u.Fill(gfx.Rect{X: bar.X, Y: bar.Y, W: bar.W * f, H: bar.H}, theme.Gold)
	case busy:
		w := bar.W / 4
		t := float32(u.Now.UnixMilli()%2000) / 2000
		u.Fill(gfx.Rect{X: bar.X + (bar.W-w)*t, Y: bar.Y, W: w, H: bar.H}, theme.Gold)
	case st.Last != "":
		u.Fill(bar, theme.Gold)
	}
	y += bar.H + 14
	if !busy && st.Last != "" {
		y = lines(u, st.Last, aboutText, y, paper) + 6
	}
	// The feed: what was synced, newest first, as far as the page has room.
	for _, l := range st.Feed {
		if y+u.LineHeight(aboutText) > screens.ContentBot-34 {
			break
		}
		u.Text(u.Fit(l, aboutText, theme.ScreenW-2*side), aboutText, side, y, ink)
		y += u.LineHeight(aboutText)
	}
	u.Text("Code "+st.Code+" · "+st.Addr+" · keep this page open while syncing", footNote, side, screens.ContentBot-30, theme.Ink3)
	widgets.HintBar(u, p.hints)
}
