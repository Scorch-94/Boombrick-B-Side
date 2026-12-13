package plex

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"time"

	"rsc.io/qr"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/plex"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui"
	"github.com/ujjwal313/boombrick/internal/ui/gfx"
	"github.com/ujjwal313/boombrick/internal/ui/raster"
	"github.com/ujjwal313/boombrick/internal/ui/text"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// The sign-in's layout, as Spotify's: the steps and the code on the left,
// the QR code on its paper tile on the right.
const (
	signTop  = widgets.StatusHeight + 24
	stepDot  = 36
	qrSize   = 220
	qrPad    = 22
	rightW   = qrSize + 2*qrPad
	rightX   = theme.ScreenW - screens.Side - rightW
	leftW    = rightX - 2*screens.Side
	codeTile = 18
)

var (
	signTitle = text.Style{Face: text.OutfitSemiBold, Size: 44}
	stepText  = text.Style{Face: text.Figtree, Size: 24}
	urlText   = text.Style{Face: text.Figtree, Size: 22}
	codeText  = text.Style{Face: text.OutfitSemiBold, Size: 44, Tabular: true}
	waitText  = text.Style{Face: text.Figtree, Size: 24}
	countText = text.Style{Face: text.Figtree, Size: 20, Tabular: true}
)

var steps = [...]string{
	"Scan the code with your phone, or go to " + plex.LinkURL + ".",
	"Sign in to Plex there and enter the code below if asked.",
	"Boombrick finds your server by itself.",
}

var (
	codeHints   = []widgets.Hint{{Key: "X", Label: "New code"}, {Key: "B", Label: "Cancel"}}
	cancelHints = []widgets.Hint{{Key: "B", Label: "Cancel"}}
	retryHints  = []widgets.Hint{{Key: "X", Label: "Try again"}, {Key: "B", Label: "Cancel"}}
)

// SignIn signs in to Plex with a code entered at plex.tv/link, or the QR
// code's page. It closes by itself once the code has been entered.
type SignIn struct {
	e     *Env
	steps [len(steps)]widgets.Wrapped
	msg   widgets.Wrapped
	done  bool
}

// NewSignIn starts a sign-in.
func NewSignIn(e *Env) *SignIn {
	e.Src.SignIn()
	return &SignIn{e: e}
}

// Claims takes B, to stop the sign-in as the page closes.
func (s *SignIn) Claims(b input.Button) bool { return b == input.B }

// Handle asks for a new code with X; B cancels.
func (s *SignIn) Handle(ev input.Event, now time.Time) bool {
	if ev.Kind != input.Press || s.done {
		return false
	}
	switch ev.Button {
	case input.X:
		s.e.Src.SignIn()
		return true
	case input.B:
		s.e.Src.CancelSignIn()
		s.e.Nav.Pop()
		return true
	}
	return false
}

func (s *SignIn) Animating(time.Time) bool { return false }

// Due is the next whole second, for the code's countdown.
func (s *SignIn) Due(t time.Time) (time.Time, bool) {
	return t.Truncate(time.Second).Add(time.Second), !s.done
}

// Draw renders the frame, and closes the page once signed in.
func (s *SignIn) Draw(u *ui.Context) {
	st := s.e.Src.Status()
	if (st.State == plex.Connecting || st.State == plex.Ready || st.State == plex.NoServer) && !s.done {
		s.done = true
		s.e.Nav.Pop()
		if st.Account != "" {
			s.e.Nav.Toast("Signed in to Plex as " + st.Account)
		} else {
			s.e.Nav.Toast("Signed in to Plex")
		}
	}
	widgets.DrawBackground(u, widgets.StateGround)
	widgets.StatusBar(u)
	s.drawSteps(u, st.Pin)
	right := gfx.Rect{X: rightX, Y: signTop, W: rightW, H: screens.ContentBot - signTop}
	hints := codeHints
	switch {
	case st.Err != nil && st.Pin == nil:
		screens.Message(u, &s.msg, "Couldn’t get a code from Plex. Check the Wi-Fi and try again.", right)
		hints = retryHints
	case st.Pin == nil:
		screens.Message(u, &s.msg, "Getting a code…", right)
		hints = cancelHints
	default:
		s.drawCode(u, right, st)
	}
	widgets.HintBar(u, hints)
}

func (s *SignIn) drawSteps(u *ui.Context, pin *plex.Pin) {
	x, y := float32(screens.Side), float32(signTop)
	u.Icon("server", 30, 2, false, x, y, theme.Gold)
	y += 52
	u.Text("Sign in to Plex", signTitle, x, y, theme.Paper)
	y += u.LineHeight(signTitle) + 12
	for i, step := range steps {
		u.Shape(raster.Shape{W: stepDot, H: stepDot, Radius: stepDot / 2, Kind: raster.Fill},
			gfx.Rect{X: x, Y: y, W: stepDot, H: stepDot}, theme.Gold)
		n := strconv.Itoa(i + 1)
		u.Text(n, stepText, x+(stepDot-u.TextWidth(n, stepText))/2, u.CenterY(stepText, y, stepDot), theme.Ground)
		lines := s.steps[i].Lines(u, step, stepText, leftW-stepDot-14)
		ty := y + (stepDot-u.LineHeight(stepText))/2
		for _, l := range lines {
			u.Text(l, stepText, x+stepDot+14, ty, theme.Paper)
			ty += u.LineHeight(stepText)
		}
		y = max(y+stepDot, ty) + 12
	}
	if pin == nil {
		return
	}
	y += 8
	box := gfx.Rect{X: x, Y: y, W: leftW, H: 20 + u.LineHeight(urlText) + u.LineHeight(codeText) + 16}
	u.Shape(raster.Shape{W: int(box.W), H: int(box.H), Radius: 14, Kind: raster.Fill}, box, theme.PaperA(0.06))
	u.Text(plex.LinkURL, urlText, box.X+20, box.Y+14, theme.Ink2)
	u.Text(pin.Code, codeText, box.X+20, box.Y+14+u.LineHeight(urlText), theme.Paper)
}

func (s *SignIn) drawCode(u *ui.Context, box gfx.Rect, st plex.Status) {
	tile := gfx.Rect{X: box.X, Y: box.Y, W: rightW, H: rightW}
	u.Shape(raster.Shape{W: rightW, H: rightW, Radius: codeTile, Kind: raster.Fill}, tile, theme.Paper)
	url := st.AuthURL
	u.Image("qr:"+url, func() *image.NRGBA { return qrImage(url, u.Px(qrSize)) },
		gfx.Rect{X: tile.X + qrPad, Y: tile.Y + qrPad, W: qrSize, H: qrSize}, theme.Ground)
	y := tile.Y + rightW + 18
	if !u.Now.Before(st.Pin.Expires) {
		u.Text("Code expired", waitText, box.X, y, theme.Ink2)
		u.Text("Press X for a new one", countText, box.X, y+u.LineHeight(waitText), theme.Ink3)
		return
	}
	u.Text("Waiting for the code…", waitText, box.X, y, theme.GoldSoft)
	left := max(st.Pin.Expires.Sub(u.Now), 0)
	u.Text(fmt.Sprintf("Code expires in %d:%02d", int(left/time.Minute), int(left%time.Minute/time.Second)), countText,
		box.X, y+u.LineHeight(waitText), theme.Ink3)
}

// qrImage draws url's QR code px square: white modules on clear, to be
// tinted, with a quiet margin of two modules.
func qrImage(url string, px int) *image.NRGBA {
	code, err := qr.Encode(url, qr.M)
	if err != nil {
		return nil
	}
	n := code.Size + 4
	m := max(px/n, 1)
	off := (px - m*code.Size) / 2
	img := image.NewNRGBA(image.Rect(0, 0, px, px))
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	for y := range code.Size {
		for x := range code.Size {
			if !code.Black(x, y) {
				continue
			}
			for dy := range m {
				for dx := range m {
					img.SetNRGBA(off+x*m+dx, off+y*m+dy, white)
				}
			}
		}
	}
	return img
}
