package bluetooth

import (
	"time"

	"github.com/ujjwal313/boombrick/internal/platform"
	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/gfx"
	"github.com/ujjwal313/boombrick/internal/ui/text"
	"github.com/ujjwal313/boombrick/internal/ui/views"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// Layout, in design pixels: the heading and the line under it, then the list.
const (
	side    = screens.Side
	listTop = screens.ContentTop + 96
)

// Screen is the Bluetooth devices list: those paired before, the one used
// last first, each to connect or disconnect with A.
type Screen struct {
	s       *Service
	tab     int // the tab it opened on, for the tab row
	version int // the state's version the rows were laid out for
	st      State
	rows    []widgets.Row
	arts    []widgets.ArtSpec
	list    views.Grid
	msg     widgets.Wrapped
}

// New opens the list on tab, and looks at the devices.
func New(s *Service, tab int) *Screen {
	sc := &Screen{s: s, tab: tab, version: -1}
	sc.list = views.Grid{Cols: 1, CellW: theme.ScreenW - 2*side, CellH: widgets.RowHeight, Pad: screens.Pad,
		ViewH: screens.ContentBot - listTop}
	s.Refresh()
	return sc
}

// icon is the art for a device of kind.
func icon(kind string) string {
	switch kind {
	case "Headphones":
		return "headphones"
	case "Speaker":
		return "volume"
	case "Controller":
		return "circleplay"
	case "Keyboard":
		return "backspace"
	}
	return "blocks"
}

// lay out the rows again when the state changed.
func (sc *Screen) layOut() {
	st := sc.s.State()
	if st.Version == sc.version {
		return
	}
	sc.version, sc.st = st.Version, st
	sc.rows, sc.arts = sc.rows[:0], sc.arts[:0]
	for _, d := range st.Devices {
		sub := d.Kind
		if d.Connected {
			sub = "Connected · " + d.Kind
		}
		sc.rows = append(sc.rows, widgets.Row{Title: d.Name, Subtitle: sub, Playing: d.Connected})
		sc.arts = append(sc.arts, widgets.IconArt(d.Name, icon(d.Kind)))
	}
	for i := range sc.rows {
		sc.rows[i].Art = &sc.arts[i]
	}
	sc.list.SetCountFocus(len(sc.rows), min(sc.list.Focus(), max(len(sc.rows)-1, 0)))
}

// Handle connects or disconnects the device focused with A, or turns
// Bluetooth on; Y looks again.
func (sc *Screen) Handle(ev input.Event, now time.Time) bool {
	sc.layOut()
	if ev.Kind == input.Press {
		switch ev.Button {
		case input.A:
			switch {
			case sc.s.Busy():
			case sc.st.Off:
				sc.s.PowerOn()
			case len(sc.st.Devices) > 0:
				sc.s.Toggle(sc.st.Devices[sc.list.Focus()])
			}
			return true
		case input.Y:
			sc.s.Refresh()
			return true
		}
	}
	return sc.list.Move(ev.Button, now)
}

// Animating reports whether focus is moving, a job is under way, or the
// state changed since the last frame.
func (sc *Screen) Animating(now time.Time) bool {
	return sc.list.Animating(now) || sc.s.Busy() || sc.s.State().Version != sc.version
}

var (
	listHints = []widgets.Hint{{Key: "A", Label: "Connect"}, {Key: "Y", Label: "Refresh"}, {Key: "B", Label: "Back"}}
	onHints   = []widgets.Hint{{Key: "A", Label: "Disconnect"}, {Key: "Y", Label: "Refresh"}, {Key: "B", Label: "Back"}}
	offHints  = []widgets.Hint{{Key: "A", Label: "Turn on"}, {Key: "B", Label: "Back"}}
	noHints   = []widgets.Hint{{Key: "Y", Label: "Refresh"}, {Key: "B", Label: "Back"}}
)

// Draw renders the frame.
func (sc *Screen) Draw(u *ui.Context) {
	sc.layOut()
	widgets.DrawBackground(u, widgets.TabGround)
	u.Text("Bluetooth devices", text.Heading, side, screens.ContentTop+8, theme.Paper)
	line, col := "Paired devices, the one you used last first", theme.Ink2
	if sc.st.Busy != "" {
		line, col = sc.st.Busy, u.Accent.Color
	}
	u.Text(u.Fit(line, text.Meta, theme.ScreenW-2*side), text.Meta, side, screens.ContentTop+8+u.LineHeight(text.Heading), col)
	hints := noHints
	switch {
	case !sc.st.Loaded:
	case sc.st.Off:
		hints = offHints
		sc.message(u, "Bluetooth is off. Press A to turn it on.")
	case len(sc.rows) == 0:
		sc.message(u, "No paired devices. Pair one once in NextUI's Settings → Bluetooth, then press Y.")
	default:
		hints = listHints
		if sc.st.Devices[sc.list.Focus()].Connected {
			hints = onHints
		}
		u.PushClip(screens.GlowArea)
		sc.list.Draw(u.Now, side, listTop, func(i int, x, y, k float32) {
			box := gfx.Rect{X: x, Y: y, W: sc.list.CellW, H: widgets.RowHeight}
			widgets.RowGlow(u, box, widgets.RowRadius, k)
			u.PushClip(screens.Below(listTop))
			widgets.ListRow(u, sc.rows[i], box, k)
			u.PopClip()
		})
		u.PopClip()
	}
	widgets.StatusBar(u)
	widgets.Tabs(u, sc.tab)
	widgets.HintBar(u, hints)
}

func (sc *Screen) message(u *ui.Context, msg string) {
	screens.Message(u, &sc.msg, msg, gfx.Rect{X: side, Y: listTop, W: theme.ScreenW - 2*side, H: screens.ContentBot - listTop})
}

var _ Manager = (*platform.Bluetooth)(nil)
