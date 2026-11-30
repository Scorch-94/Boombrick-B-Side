package bluetooth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ujjwal313/boombrick/internal/fixture"
	"github.com/ujjwal313/boombrick/internal/platform"
	"github.com/ujjwal313/boombrick/internal/platform/input"
	"github.com/ujjwal313/boombrick/internal/theme"
	"github.com/ujjwal313/boombrick/internal/ui/uitest"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

type fakeManager struct {
	mu    sync.Mutex
	off   bool
	devs  []platform.BTDevice
	fail  bool
	tries []int
}

func (f *fakeManager) Devices(context.Context) ([]platform.BTDevice, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.off {
		return nil, platform.ErrBluetoothOff
	}
	return append([]platform.BTDevice(nil), f.devs...), nil
}

func (f *fakeManager) Connect(_ context.Context, d platform.BTDevice, tries int, try func(int)) error {
	for n := 1; n <= tries; n++ {
		try(n)
		f.mu.Lock()
		f.tries = append(f.tries, n)
		fail := f.fail
		f.mu.Unlock()
		if !fail {
			f.set(d.Address, true)
			return nil
		}
	}
	return errors.New("failed")
}

func (f *fakeManager) Disconnect(_ context.Context, d platform.BTDevice) error {
	f.set(d.Address, false)
	return nil
}

func (f *fakeManager) PowerOn(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.off = false
	return nil
}

func (f *fakeManager) set(addr string, on bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := range f.devs {
		if f.devs[i].Address == addr {
			f.devs[i].Connected = on
		}
	}
}

type prefs map[string]string

func (p prefs) String(k string) string { return p[k] }
func (p prefs) Set(k, v string)        { p[k] = v }

func devices() *fakeManager {
	return &fakeManager{devs: []platform.BTDevice{
		{Address: "1", Name: "8BitDo SN30 Pro+", Kind: "Controller"},
		{Address: "2", Name: "Beats Fit Pro", Kind: "Headphones"},
		{Address: "3", Name: "JBL Flip 5", Kind: "Speaker"},
	}}
}

// wait waits for the job under way to finish.
func wait(t *testing.T, s *Service) {
	t.Helper()
	for range 200 {
		if !s.Busy() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the job never finished")
}

// Connecting puts the device first next time, and says so.
func TestConnectRemembersTheDevice(t *testing.T) {
	m, p := devices(), prefs{}
	s := NewService(m, p, nil)
	defer s.Close()
	s.Refresh()
	wait(t, s)
	st := s.State()
	if len(st.Devices) != 3 || st.Devices[0].Name != "8BitDo SN30 Pro+" {
		t.Fatalf("devices %+v", st.Devices)
	}
	s.Toggle(st.Devices[2])
	wait(t, s)
	if n := s.News(); n != "Connected to JBL Flip 5" {
		t.Fatalf("news %q", n)
	}
	st = s.State()
	if st.Devices[0].Name != "JBL Flip 5" || !st.Devices[0].Connected || p[recentKey] != "3" {
		t.Fatalf("after: %+v, recent %q", st.Devices, p[recentKey])
	}
	s.Toggle(st.Devices[0])
	wait(t, s)
	if n := s.News(); n != "Disconnected JBL Flip 5" || s.State().Devices[0].Connected {
		t.Fatalf("news %q", n)
	}
}

// A connect that keeps failing tries three times, then asks if it's on.
func TestConnectFails(t *testing.T) {
	m := devices()
	m.fail = true
	s := NewService(m, prefs{}, nil)
	defer s.Close()
	s.Toggle(m.devs[1])
	wait(t, s)
	if n := s.News(); n != "Couldn't reach Beats Fit Pro. Is it on and nearby?" || len(m.tries) != 3 {
		t.Fatalf("news %q, tries %v", n, m.tries)
	}
}

// Reconnect last connects the one used last; with none used, the first
// headphones or speaker; turning Bluetooth on first if it's off.
func TestReconnectLast(t *testing.T) {
	m := devices()
	m.off = true
	s := NewService(m, prefs{}, nil)
	defer s.Close()
	if !s.ReconnectLast() {
		t.Fatal("didn't start")
	}
	wait(t, s)
	if n := s.News(); n != "Connected to Beats Fit Pro" {
		t.Fatalf("news %q", n)
	}
	s.ReconnectLast()
	wait(t, s)
	if n := s.News(); n != "Beats Fit Pro is connected" {
		t.Fatalf("again: %q", n)
	}
	m.devs = nil
	s.ReconnectLast()
	wait(t, s)
	if n := s.News(); n != "No devices paired. Pair one in NextUI's Settings → Bluetooth" {
		t.Fatalf("none: %q", n)
	}
}

func TestScreen(t *testing.T) {
	m, p := devices(), prefs{recentKey: "2"}
	m.devs[1].Connected = true
	s := NewService(m, p, nil)
	defer s.Close()
	sc := New(s, widgets.TabHome)
	wait(t, s)
	u, off := uitest.NewContext(t, theme.DeviceW, theme.DeviceH)
	u.Status = fixture.Status()
	u.BeginFrame(time.Unix(1000, 0))
	sc.Draw(u)
	uitest.Golden(t, "bluetooth-devices", off.Image())
	if sc.rows[0].Title != "Beats Fit Pro" || sc.rows[0].Subtitle != "Connected · Headphones" {
		t.Fatalf("rows %+v", sc.rows)
	}
	m.off = true
	sc.Handle(input.Event{Button: input.Y, Kind: input.Press}, time.Now())
	wait(t, s)
	sc.Handle(input.Event{Button: input.A, Kind: input.Press}, time.Now()) // turn on
	wait(t, s)
	if st := s.State(); st.Off || len(st.Devices) != 3 {
		t.Fatalf("after turning on: %+v", st)
	}
}
