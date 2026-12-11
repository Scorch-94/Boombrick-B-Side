package settings

import (
	"testing"
	"time"

	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/ui/uitest"
)

type fakeSync struct {
	st            SyncStatus
	starts, stops int
}

func (f *fakeSync) Start() error       { f.starts++; return nil }
func (f *fakeSync) Stop()              { f.stops++ }
func (f *fakeSync) Status() SyncStatus { return f.st }

func TestSyncPage(t *testing.T) {
	e := newEnv(true)
	f := &fakeSync{st: SyncStatus{Addr: "192.168.1.42", Code: "4831", PC: "DESK", Paired: []string{"DESK"},
		Last: "7 plays from the PC · 1 playlist from the PC", LastAt: time.Date(2026, 12, 11, 15, 41, 0, 0, time.Local)}}
	e.s.opts.PCSync = f
	if !e.s.shown(rowSync) {
		t.Fatal("no Sync with PC row")
	}
	e.s.focus = rowSync
	e.s.Handle(press(input.A), t0)
	if e.s.sync == nil || f.starts != 1 {
		t.Fatal("page didn't open and start the server")
	}
	uitest.Golden(t, "sync", render(t, e, t0))
	f.st.Addr = ""
	uitest.Golden(t, "sync-nowifi", render(t, e, t0))
	if at, ok := e.s.Due(t0); !ok || at != t0.Add(time.Second) {
		t.Error("the page isn't redrawn for the sync's progress")
	}
	e.s.Back()
	if e.s.sync != nil || f.stops != 1 {
		t.Fatal("B didn't stop the server")
	}
	e.s.Handle(press(input.A), t0)
	e.s.Closed()
	if f.stops != 2 {
		t.Fatal("closing Settings didn't stop the server")
	}
}
