// Package quickmenu is the quick menu Menu opens over any screen: the sleep
// timer, the screen, playing in the background, Settings and quitting.
package quickmenu

import (
	"slices"
	"time"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/anim"
	"github.com/ujjwal313/boombrick/internal/ui/gfx"
	"github.com/ujjwal313/boombrick/internal/ui/text"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// Actions are what the menu's rows do.
type Actions struct {
	Sleep        func() player.Sleep
	SetSleep     func(m player.SleepMode)
	ScreenOff    func()
	OpenSettings func()
	// Bluetooth opens the Bluetooth devices list; nil leaves the row out.
	Bluetooth func()
	// SyncPC opens Sync with PC; nil leaves the row out.
	SyncPC func()
	Quit   func()
	// Playing reports whether music plays, as Play in background shows only
	// then; PlayInBackground hands the music over. Without it the row never
	// shows.
	Playing          func() bool
	PlayInBackground func()
	// Live reports whether a station plays, as the sleep timer then leaves out
	// End of track and End of album. Without it none does.
	Live func() bool
	// Spoken reports whether an audiobook or a podcast episode plays, as
	// the Playback speed row shows only then; Speed and SetSpeed read and
	// set its speed. Without them the row never shows.
	Spoken   func() bool
	Speed    func() float64
	SetSpeed func(x float64)
}

// The rows, top to bottom.
const (
	rowSleep = iota
	rowSpeed
	rowScreen
	rowBackground
	rowBluetooth
	rowSync
	rowSettings
	rowQuit
	rowCount
)

// Layout: the dialog's panel, padding 36 40, the title, then the rows.
const (
	padTop  = 36
	padSide = 20 // the rows' own padding brings their text in to the title's 40
	// compactRow is a row's height when the menu has more rows than fit at
	// the usual height.
	compactRow = 62
)

var title = text.Style{Face: text.OutfitSemiBold, Size: 42}

// Menu is the quick menu. It is drawn over the rest and takes all input
// while it is open.
type Menu struct {
	act     Actions
	open    bool
	shown   anim.Value
	focus   int
	k       [rowCount]anim.Value
	rows    [rowCount]widgets.Setting
	sleep   player.Sleep // the sleep timer as the sleep row last showed it
	at      time.Time    // and when, for its time left
	speed   float64      // the speed the speed row last showed
	hints   [rowCount][]widgets.Hint
	visible []int // the rows shown, as they were when the menu opened
	top     int   // the first of them drawn, when they don't all fit
}

// New returns the menu, closed.
func New(act Actions) *Menu {
	m := &Menu{act: act}
	m.rows = [rowCount]widgets.Setting{
		rowSleep:      {Icon: "moon", Label: "Sleep timer"},
		rowSpeed:      {Icon: "fwd30", Label: "Playback speed"},
		rowScreen:     {Icon: "power", Label: "Screen off"},
		rowBackground: {Icon: "music", Label: "Play in background"},
		rowBluetooth:  {Icon: "headphones", Label: "Bluetooth devices", Chevron: true},
		rowSync:       {Icon: "wifi", Label: "Sync with PC", Chevron: true},
		rowSettings:   {Icon: "settings", Label: "Settings", Chevron: true},
		rowQuit:       {Icon: "logout", Label: "Quit Boombrick"},
	}
	m.hints = [rowCount][]widgets.Hint{
		rowSleep:      {{Key: "◀ ▶", Label: "Change"}, {Key: "B", Label: "Close"}},
		rowSpeed:      {{Key: "◀ ▶", Label: "Slower, faster"}, {Key: "B", Label: "Close"}},
		rowScreen:     {{Key: "A", Label: "Turn off"}, {Key: "B", Label: "Close"}},
		rowBackground: {{Key: "A", Label: "Play in background"}, {Key: "B", Label: "Close"}},
		rowBluetooth:  {{Key: "A", Label: "Open"}, {Key: "B", Label: "Close"}},
		rowSync:       {{Key: "A", Label: "Open"}, {Key: "B", Label: "Close"}},
		rowSettings:   {{Key: "A", Label: "Open"}, {Key: "B", Label: "Close"}},
		rowQuit:       {{Key: "A", Label: "Quit"}, {Key: "B", Label: "Close"}},
	}
	return m
}

// Open shows the menu with its first row focused.
func (m *Menu) Open(now time.Time) {
	m.visible = m.visible[:0]
	for r := range rowCount {
		switch {
		case r == rowBackground && (m.act.PlayInBackground == nil || m.act.Playing == nil || !m.act.Playing()):
		case r == rowSpeed && (m.act.SetSpeed == nil || m.act.Spoken == nil || !m.act.Spoken()):
		case r == rowScreen: // gone (Julia, Dec 11): the power button turns the screen off
		case r == rowBluetooth && m.act.Bluetooth == nil:
		case r == rowSync && m.act.SyncPC == nil:
		default:
			m.visible = append(m.visible, r)
		}
	}
	m.open, m.focus, m.top = true, rowSleep, 0
	for i := range m.k {
		m.k[i].Set(0)
	}
	m.k[rowSleep].Set(1)
	m.shown.To(1, now, anim.Dialog, anim.EaseOutCubic)
}

func (m *Menu) close(now time.Time) {
	m.open = false
	m.shown.To(0, now, anim.Dialog, anim.EaseOutCubic)
}

// IsOpen reports whether the menu takes input.
func (m *Menu) IsOpen() bool { return m.open }

// Visible reports whether the menu is drawn: open, or fading out.
func (m *Menu) Visible(now time.Time) bool { return m.open || m.shown.At(now) > 0 }

// Handle moves between the rows, acts with A, changes the sleep timer with
// the D-pad, and closes with B or Menu.
func (m *Menu) Handle(ev input.Event, now time.Time) bool {
	if !m.open || ev.Kind == input.Release {
		return false
	}
	switch ev.Button {
	case input.Up:
		return m.move(-1, now)
	case input.Down:
		return m.move(1, now)
	case input.Left, input.Right:
		step := 1
		if ev.Button == input.Left {
			step = -1
		}
		switch m.focus {
		case rowSleep:
			m.act.SetSleep(screens.NextSleep(m.act.Sleep().Mode, step, m.live()))
		case rowSpeed:
			m.act.SetSpeed(screens.NextSpeed(m.act.Speed(), step))
		default:
			return false
		}
		return true
	}
	if ev.Kind != input.Press {
		return false
	}
	switch ev.Button {
	case input.A:
		m.do(now)
	case input.B, input.Menu:
		m.close(now)
	default:
		return false
	}
	return true
}

func (m *Menu) move(step int, now time.Time) bool {
	i := slices.Index(m.visible, m.focus) + step
	if i < 0 || i >= len(m.visible) {
		return false
	}
	next := m.visible[i]
	m.k[m.focus].To(0, now, anim.Focus, anim.EaseOutCubic)
	m.focus = next
	m.k[next].To(1, now, anim.Focus, anim.EaseOutCubic)
	return true
}

// do acts on the focused row. The menu closes for the screen, the background,
// Settings and quitting; the sleep timer steps on to its next setting.
func (m *Menu) do(now time.Time) {
	switch m.focus {
	case rowSleep:
		m.act.SetSleep(screens.NextSleep(m.act.Sleep().Mode, 1, m.live()))
	case rowSpeed:
		next := screens.NextSpeed(m.act.Speed(), 1)
		if next == m.act.Speed() { // at the fastest: round to the slowest
			next = screens.Speeds[0]
		}
		m.act.SetSpeed(next)
	case rowScreen:
		m.close(now)
		m.act.ScreenOff()
	case rowBackground:
		m.close(now)
		m.act.PlayInBackground()
	case rowBluetooth:
		m.close(now)
		m.act.Bluetooth()
	case rowSync:
		m.close(now)
		m.act.SyncPC()
	case rowSettings:
		m.close(now)
		m.act.OpenSettings()
	case rowQuit:
		m.act.Quit()
	}
}

// Animating reports whether the menu or its focus is moving.
func (m *Menu) Animating(now time.Time) bool {
	if !m.shown.Done(now) {
		return true
	}
	for i := range m.k {
		if !m.k[i].Done(now) {
			return true
		}
	}
	return false
}

// Due is when the sleep timer's time left, which the menu shows while it is
// open, next changes after t.
func (m *Menu) Due(t time.Time) (time.Time, bool) {
	if !m.open {
		return time.Time{}, false
	}
	return screens.SleepDue(m.act.Sleep(), t)
}

// Draw draws the menu over the frame drawn so far, and its hints.
func (m *Menu) Draw(u *ui.Context) {
	shown := float32(m.shown.At(u.Now))
	if shown <= 0 {
		return
	}
	m.refresh(u.Now)
	// The panel sits above the hints, which cover the screen's foot; rows
	// that don't fit scroll with the focus.
	area := float32(theme.ScreenH - widgets.HintsHeight)
	head := padTop + u.LineHeight(title) + 8
	const foot = 20
	rowH := float32(widgets.SettingHeight)
	room := area - 8 - head - foot
	if float32(len(m.visible))*rowH > room {
		rowH = compactRow // closer rows, so the whole menu fits where it can
	}
	fit := max(1, int(room/rowH))
	rows := m.visible
	if len(rows) > fit {
		at := slices.Index(rows, m.focus)
		if at < m.top {
			m.top = at
		}
		if at >= m.top+fit {
			m.top = at - fit + 1
		}
		m.top = max(0, min(m.top, len(rows)-fit))
		rows = rows[m.top : m.top+fit]
	}
	h := head + float32(len(rows))*rowH + foot
	p := widgets.BeginPanelIn(u, h, shown, area)
	box := p.Box
	y := box.Y + padTop
	u.Text("Quick menu", title, box.X+40, y, theme.Paper)
	if len(rows) < len(m.visible) { // more rows above or below
		ix := box.X + box.W - 40 - 28
		if m.top+len(rows) < len(m.visible) {
			u.Icon("down", 28, 2, false, ix, y+10, theme.PaperA(0.5))
			ix -= 32
		}
		if m.top > 0 {
			u.Icon("up", 28, 2, false, ix, y+10, theme.PaperA(0.5))
		}
	}
	y += u.LineHeight(title) + 8
	for n, i := range rows {
		row := gfx.Rect{X: box.X + padSide, Y: y, W: box.W - 2*padSide, H: rowH}
		widgets.DrawSetting(u, m.rows[i], row, float32(m.k[i].At(u.Now)), n == len(rows)-1)
		y += rowH
	}
	p.End(u)
	if m.open {
		// The menu's hints replace the screen's, which would show through.
		u.Fill(gfx.Rect{Y: theme.ScreenH - widgets.HintsHeight, W: theme.ScreenW, H: widgets.HintsHeight}, theme.Ground)
		widgets.HintBar(u, m.hints[m.focus])
	}
}

// refresh writes the sleep row's value again when the timer, or the whole
// seconds of its time left, have changed since it was last written.
func (m *Menu) refresh(now time.Time) {
	if m.act.Speed != nil {
		if x := m.act.Speed(); x != m.speed || m.rows[rowSpeed].Value == "" {
			m.speed = x
			m.rows[rowSpeed].Value = screens.SpeedLabel(x)
			m.rows[rowSpeed].Active = x != 1
		}
	}
	s := m.act.Sleep()
	if m.rows[rowSleep].Value != "" && s == m.sleep {
		if due, ok := screens.SleepDue(s, m.at); !ok || now.Before(due) {
			return
		}
	}
	m.sleep, m.at = s, now
	m.rows[rowSleep].Value = screens.SleepValue(s, now)
	m.rows[rowSleep].Active = s.Mode != player.SleepOff
}

// live reports whether a station plays.
func (m *Menu) live() bool { return m.act.Live != nil && m.act.Live() }
