package settings

import (
	"time"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/anim"
	"github.com/ujjwal313/boombrick/internal/ui/gfx"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// The Function keys page's tabs, chosen with L1 and R1, and the rows of each.
var (
	fnTabs    = []string{"F1", "F2", "F1 + F2"}
	fnTabRows = [][]int{{rowF1, rowF1Double, rowF1Long}, {rowF2, rowF2Double, rowF2Long}, {rowBoth}}
)

// fnPage is the Function keys page: a tab for each button and one for both
// together, each with its rows, A opening a row's actions and Left and Right
// choosing one.
type fnPage struct {
	tab    int
	focus  [3]int // in each tab
	open   bool
	scroll anim.Value
}

// row is the row focus is on.
func (p *fnPage) row() int { return fnTabRows[p.tab][p.focus[p.tab]] }

func (p *fnPage) handle(s *Screen, ev input.Event, now time.Time) bool {
	if ev.Kind == input.Release {
		return false
	}
	switch ev.Button {
	case input.L1, input.R1:
		if ev.Kind != input.Press {
			return false
		}
		step := 1
		if ev.Button == input.L1 {
			step = -1
		}
		p.tab = (p.tab + step + len(fnTabs)) % len(fnTabs)
		p.open = false
		p.scroll.Set(0)
		return true
	case input.Up, input.Down:
		next := p.focus[p.tab] + 1
		if ev.Button == input.Up {
			next--
		}
		if next < 0 || next >= len(fnTabRows[p.tab]) {
			return false
		}
		p.focus[p.tab], p.open = next, false
		return true
	case input.Left, input.Right:
		if !p.open {
			return false
		}
		step := 1
		if ev.Button == input.Left {
			step = -1
		}
		return s.chooseFn(p.row(), step)
	case input.A:
		if ev.Kind != input.Press {
			return false
		}
		p.open = !p.open
		return true
	}
	return false
}

// back folds an open row, or closes the page.
func (p *fnPage) back(s *Screen) bool {
	if p.open {
		p.open = false
	} else {
		s.fn = nil
	}
	return true
}

var (
	fnHints     = []widgets.Hint{{Key: "A", Label: "Change"}, {Key: "L1/R1", Label: "Button"}, {Key: "B", Label: "Back"}}
	fnOpenHints = []widgets.Hint{{Key: "◀ ▶", Label: "Choose"}, {Key: "A", Label: "Done"}, {Key: "L1/R1", Label: "Button"}}
)

func (p *fnPage) draw(s *Screen, u *ui.Context) {
	widgets.StatusBar(u)
	header(u, "Function keys")
	top := listTop(u)
	widgets.FiltersOn(u, "L1", "R1", fnTabs, nil, p.tab, side, top)
	top += widgets.FiltersHeight + 8
	view := gfx.Rect{X: 0, Y: top, W: theme.ScreenW, H: screens.ContentBot - top}

	// Keep the focused row, open or not, in view.
	rows := fnTabRows[p.tab]
	var y, focusTop, focusBot float32
	hs := make([]float32, len(rows))
	for i, r := range rows {
		hs[i] = widgets.SettingHeight
		if p.open && i == p.focus[p.tab] {
			hs[i] = s.panelHeight(u, r)
		}
		if i == p.focus[p.tab] {
			focusTop, focusBot = y, y+hs[i]
			if p.open {
				// Open, down to the chosen action's line, so it stays in view
				// as Left and Right go through them.
				choices, chosen, _, cols := s.options(r)
				h := optionHeight(u, choices)
				line := y + panelPad + u.LineHeight(labelText) + u.LineHeight(aboutText) + 14 +
					float32(chosen/cols)*(h+optGap)
				focusBot = line + h + panelPad
				if chosen >= cols {
					focusTop = line
				}
			}
		}
		y += hs[i]
	}
	to := p.scroll.Target()
	to = max(to, float64(focusBot-view.H))
	to = min(to, float64(focusTop))
	p.scroll.Set(to)

	at := top - float32(p.scroll.At(u.Now))
	u.PushClip(view)
	for i, r := range rows {
		box := gfx.Rect{X: side - rowInset, Y: at, W: theme.ScreenW - 2*(side-rowInset), H: hs[i]}
		focused := i == p.focus[p.tab]
		if focused && p.open {
			s.drawPanel(u, r, box)
		} else {
			k := float32(0)
			if focused {
				k = 1
			}
			widgets.DrawSetting(u, s.rows[r], box, k, false)
		}
		at += hs[i]
	}
	u.PopClip()
	if p.open {
		widgets.HintBar(u, fnOpenHints)
		return
	}
	widgets.HintBar(u, fnHints)
}
