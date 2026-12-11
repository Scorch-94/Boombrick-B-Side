package settings

import (
	"image/color"
	"strings"
	"time"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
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
}

var codeText = text.Style{Face: text.Outfit, Size: 96, Tabular: true}

// syncPage is Sync with PC: how to pair, the code, and how syncing goes.
type syncPage struct {
	sync  PCSync
	err   string // the server didn't start
	hints []widgets.Hint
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
	return true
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
	y = lines(u, "On the PC, open B-Side, then Devices. Choose this Brick under Nearby, then Pair, and type this code:", aboutText, y, ink)
	u.Text(st.Code, codeText, side, y+8, theme.Gold)
	y += 8 + u.LineHeight(codeText) + 8
	var now string
	switch {
	case st.Busy && st.Copying:
		now = "Copying new songs to " + st.PC + "…"
	case st.Busy:
		now = "Syncing with " + st.PC + "…"
	case st.Err != "":
		now = "Sync stopped: " + st.Err
	case st.Last != "":
		now = "Synced with " + st.PC + " at " + st.LastAt.Format("3:04 PM") + ": " + st.Last
	case len(st.Paired) > 0:
		now = "Paired with " + strings.Join(st.Paired, ", ") + ". The PC syncs while this page is open."
	default:
		now = "Waiting for the PC."
	}
	y = lines(u, now, labelText, y, paper)
	lines(u, "This Brick is at "+st.Addr+". Keep this page open while syncing.", aboutText, y+12, ink)
	widgets.HintBar(u, p.hints)
}
