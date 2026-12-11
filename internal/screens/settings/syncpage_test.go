package settings

import (
	"testing"
	"time"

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
	if e.s.shown(rowSync) {
		t.Fatal("Sync with PC is in the quick menu now, not Settings")
	}
	e.s.OpenSync()
	if e.s.sync == nil || f.starts != 1 {
		t.Fatal("page didn't open and start the server")
	}
	uitest.Golden(t, "sync", render(t, e, t0))
	f.st.Busy, f.st.Stage, f.st.Done, f.st.Total = true, "Copying new songs to the PC", 3, 8
	f.st.Feed = []string{"To the PC: 03 Midnight City · Hurry Up, We're Dreaming", "To the PC: 02 Wait · Hurry Up, We're Dreaming",
		"To the PC: 01 Intro · Hurry Up, We're Dreaming", "Playlist from the PC: Road trip", "Playlist to the PC: Gym", "14 plays from the PC", "38 minutes listened on the PC"}
	uitest.Golden(t, "sync-busy", render(t, e, t0))
	f.st.Busy = false
	f.st.Addr, f.st.Paired = "", nil
	uitest.Golden(t, "sync-nowifi", render(t, e, t0))
	if at, ok := e.s.Due(t0); !ok || at != t0.Add(200*time.Millisecond) {
		t.Error("the page isn't redrawn for the sync's progress")
	}
	if e.s.Back() {
		t.Error("B on the page opened from the quick menu should close Settings")
	}
	if e.s.sync != nil || f.stops != 1 {
		t.Fatal("B didn't stop the server")
	}
	e.s.OpenSync()
	e.s.Closed()
	if f.stops != 2 {
		t.Fatal("closing Settings didn't stop the server")
	}
}
