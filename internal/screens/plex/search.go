package plex

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/text"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// The search's layout, as Radio's: the keyboard on the left, what is found
// on the right under its label.
const (
	kbX      = screens.Side
	kbY      = screens.ContentTop + screens.Pad
	resultsX = kbX + widgets.KeyboardW + 28
	resultsW = theme.ScreenW - screens.Side - resultsX
	resTop   = kbY + 30
	maxQuery = 80
)

var labelText = text.Style{Face: text.Figtree, Size: 20}

// Search finds artists, albums and songs on the server as the query is
// typed: results come in beside the keyboard.
type Search struct {
	e         *Env
	kb        widgets.Keyboard
	query     string
	onResults bool
	l         list
	shownFor  string
	msg       widgets.Wrapped
}

// NewSearch returns the search, with focus on the keyboard.
func NewSearch(e *Env) *Search {
	return &Search{e: e, kb: widgets.NewKeyboard(), l: newList(resultsX, resTop, resultsW)}
}

var (
	typingHints = []widgets.Hint{{Key: "A", Label: "Type"}, {Key: "B", Label: "Delete"}, {Key: "X", Label: "Space"},
		{Key: "Y", Label: "To results"}}
	keyboardHint = widgets.Hint{Key: "B", Label: "Keyboard"}
)

// Claims takes B, which deletes, goes back to the keyboard, or with nothing
// typed closes the page.
func (s *Search) Claims(b input.Button) bool { return b == input.B }

func (s *Search) Handle(ev input.Event, now time.Time) bool {
	if ev.Kind == input.Release {
		return false
	}
	if s.onResults {
		if ev.Kind == input.Press {
			switch ev.Button {
			case input.A:
				return s.l.open(s.e)
			case input.Y:
				return s.l.enqueue(s.e)
			case input.B:
				s.toKeyboard(now)
				return true
			}
		}
		if s.l.grid.Move(ev.Button, now) {
			return true
		}
		if ev.Button == input.Left {
			s.toKeyboard(now)
			return true
		}
		return false
	}
	if ev.Kind == input.Press {
		switch ev.Button {
		case input.A:
			switch act, r := s.kb.Press(); act {
			case widgets.TypeKey:
				s.typeRune(r)
			case widgets.SpaceKey:
				s.space()
			case widgets.BackspaceKey:
				s.backspace()
			case widgets.SearchKey:
				s.toResults(now)
			}
			return true
		case input.B:
			if s.query == "" {
				s.e.Nav.Pop()
				return true
			}
			return s.backspace()
		case input.X:
			return s.space()
		case input.Y:
			return s.toResults(now)
		}
	}
	if s.kb.Move(ev.Button, now) {
		return true
	}
	return ev.Button == input.Right && s.toResults(now)
}

func (s *Search) typeRune(r rune) {
	if utf8.RuneCountInString(s.query) < maxQuery {
		s.query += string(r)
	}
}

func (s *Search) space() bool {
	if s.query == "" || strings.HasSuffix(s.query, " ") {
		return false
	}
	s.typeRune(' ')
	return true
}

func (s *Search) backspace() bool {
	if s.query == "" {
		return false
	}
	_, n := utf8.DecodeLastRuneInString(s.query)
	s.query = s.query[:len(s.query)-n]
	return true
}

func (s *Search) toResults(now time.Time) bool {
	if len(s.l.rows) == 0 {
		return false
	}
	s.onResults = true
	s.kb.SetActive(false, now)
	s.l.grid.SetActive(true, now)
	return true
}

func (s *Search) toKeyboard(now time.Time) {
	s.onResults = false
	s.l.grid.SetActive(false, now)
	s.kb.SetActive(true, now)
}

func (s *Search) Animating(now time.Time) bool { return s.kb.Animating(now) || s.l.animating(now) }

// refresh takes what the query finds as it now stands, keeping the last
// results until the query's come.
func (s *Search) refresh() {
	q := strings.TrimSpace(s.query)
	if q == "" {
		if s.shownFor != "" || len(s.l.rows) > 0 {
			s.shownFor = ""
			s.l = newList(resultsX, resTop, resultsW)
			s.l.grid.SetActive(false, time.Time{})
			s.onResults = false
			s.kb.SetActive(true, time.Time{})
		}
		return
	}
	if v := s.e.Src.Version(); v == s.l.ver && q == s.shownFor {
		return
	} else {
		s.l.ver = v
	}
	r, have, err := s.e.Src.Search(q)
	if have || err != nil {
		s.shownFor = q
	}
	s.l.setResults(s.e, r, have, err)
	if !s.onResults {
		s.l.grid.SetActive(false, time.Time{})
	}
	if len(s.l.rows) == 0 && s.onResults {
		s.toKeyboard(time.Time{})
	}
}

func (s *Search) Draw(u *ui.Context) {
	s.refresh()
	widgets.DrawBackground(u, widgets.TabGround)
	s.kb.Draw(u, kbX, kbY, s.query)
	u.Text("RESULTS", labelText, resultsX, kbY, theme.Ink3)
	q := strings.TrimSpace(s.query)
	switch {
	case len(s.l.rows) > 0 && q != "":
		s.l.draw(u, resTop, s.e.playing())
	case q == "":
		message(u, &s.msg, "Type to search your Plex server’s artists, albums and songs.", resultsX, resTop)
	case s.l.failed():
		message(u, &s.msg, failText(s.l.err), resultsX, resTop)
	case s.shownFor == q && s.l.have:
		message(u, &s.msg, "Nothing found", resultsX, resTop)
	default:
		message(u, &s.msg, "Searching…", resultsX, resTop)
	}
	widgets.StatusBar(u)
	widgets.Tabs(u, tab)
	if s.onResults {
		widgets.HintBar(u, fitHints(u, s.l.itemHints(keyboardHint)))
	} else {
		widgets.HintBar(u, typingHints)
	}
}
