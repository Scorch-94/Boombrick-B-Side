// Package bluetooth reconnects Bluetooth devices paired before: a list of
// them to connect and disconnect, opened from the quick menu, and the work
// behind it, which the function buttons use too.
package bluetooth

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ujjwal313/boombrick/internal/platform"
)

// Manager is BlueZ as the list needs it. *platform.Bluetooth is one.
type Manager interface {
	Devices(ctx context.Context) ([]platform.BTDevice, error)
	Connect(ctx context.Context, d platform.BTDevice, tries int, try func(n int)) error
	Disconnect(ctx context.Context, d platform.BTDevice) error
	PowerOn(ctx context.Context) error
}

// Prefs keeps the devices used most recently. The app's settings are one.
type Prefs interface {
	String(key string) string
	Set(key, value string)
}

// recentKey is the setting the device addresses used are kept in, latest
// first, comma separated.
const recentKey = "bluetooth.recent"

// tries is how many times a connect is tried.
const tries = 3

// State is what the list shows.
type State struct {
	Loaded  bool                // a look at the devices has finished
	Off     bool                // Bluetooth is off
	Devices []platform.BTDevice // those used last first, then connected, then by name
	Busy    string              // what's under way, or ""
	Version int                 // counts changes, so the screen knows when to lay out again
}

// Service does the Bluetooth work off the UI thread, one job at a time, and
// holds what the list shows. News it has for a toast waits in News; wake, if
// set, is called whenever something changed.
type Service struct {
	m     Manager
	prefs Prefs
	wake  func()

	mu    sync.Mutex
	st    State
	news  string
	busy  bool
	stop  context.CancelFunc
	ctx   context.Context
	group sync.WaitGroup
}

// NewService makes the service. Close stops any job under way.
func NewService(m Manager, prefs Prefs, wake func()) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	return &Service{m: m, prefs: prefs, wake: wake, ctx: ctx, stop: cancel}
}

// Close stops the job under way and waits for it.
func (s *Service) Close() {
	s.stop()
	s.group.Wait()
}

// State is what the list shows now.
func (s *Service) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st
}

// News takes the message waiting for a toast, if any.
func (s *Service) News() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.news
	s.news = ""
	return n
}

// Busy reports whether a job is under way.
func (s *Service) Busy() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.busy
}

// run starts job unless one is under way, reporting whether it did.
func (s *Service) run(busy string, job func(ctx context.Context)) bool {
	s.mu.Lock()
	if s.busy {
		s.mu.Unlock()
		return false
	}
	s.busy = true
	s.st.Busy = busy
	s.st.Version++
	s.mu.Unlock()
	s.changed()
	s.group.Add(1)
	go func() {
		defer s.group.Done()
		job(s.ctx)
		s.mu.Lock()
		s.busy, s.st.Busy = false, ""
		s.st.Version++
		s.mu.Unlock()
		s.changed()
	}()
	return true
}

func (s *Service) changed() {
	if s.wake != nil {
		s.wake()
	}
}

func (s *Service) say(msg string) {
	s.mu.Lock()
	s.news = msg
	s.mu.Unlock()
}

func (s *Service) setBusy(msg string) {
	s.mu.Lock()
	s.st.Busy = msg
	s.st.Version++
	s.mu.Unlock()
	s.changed()
}

// Refresh looks at the devices again.
func (s *Service) Refresh() { s.run("Looking for paired devices…", s.refresh) }

func (s *Service) refresh(ctx context.Context) {
	ds, err := s.m.Devices(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.st.Loaded, s.st.Off = true, errors.Is(err, platform.ErrBluetoothOff)
	if err != nil {
		s.st.Devices = nil
		if !s.st.Off {
			s.news = "Couldn't ask Bluetooth for its devices"
		}
	} else {
		s.st.Devices = s.ordered(ds)
	}
	s.st.Version++
}

// ordered puts the devices used last first, latest first, then the rest as
// they came.
func (s *Service) ordered(ds []platform.BTDevice) []platform.BTDevice {
	recent := s.recent()
	rank := func(d platform.BTDevice) int {
		if i := slices.Index(recent, d.Address); i >= 0 {
			return i
		}
		return len(recent)
	}
	slices.SortStableFunc(ds, func(x, y platform.BTDevice) int { return cmp.Compare(rank(x), rank(y)) })
	return ds
}

func (s *Service) recent() []string {
	if s.prefs == nil {
		return nil
	}
	v := s.prefs.String(recentKey)
	if v == "" {
		return nil
	}
	return strings.Split(v, ",")
}

// used puts address first among those used.
func (s *Service) used(address string) {
	if s.prefs == nil {
		return
	}
	r := slices.DeleteFunc(s.recent(), func(a string) bool { return a == address })
	r = append([]string{address}, r...)
	if len(r) > 16 {
		r = r[:16]
	}
	s.prefs.Set(recentKey, strings.Join(r, ","))
}

// PowerOn turns Bluetooth on, then looks at the devices.
func (s *Service) PowerOn() {
	s.run("Turning Bluetooth on…", func(ctx context.Context) {
		if err := s.m.PowerOn(ctx); err != nil {
			s.say("Couldn't turn Bluetooth on. Try NextUI's Settings → Bluetooth")
		}
		s.refresh(ctx)
	})
}

// Toggle connects d, or disconnects it if it's connected, then looks again.
func (s *Service) Toggle(d platform.BTDevice) {
	if d.Connected {
		s.run("Disconnecting "+d.Name+"…", func(ctx context.Context) {
			if err := s.m.Disconnect(ctx, d); err != nil {
				s.say("Couldn't disconnect " + d.Name)
			} else {
				s.say("Disconnected " + d.Name)
			}
			s.refresh(ctx)
		})
		return
	}
	s.run("Connecting to "+d.Name+"…", func(ctx context.Context) { s.connect(ctx, d) })
}

func (s *Service) connect(ctx context.Context, d platform.BTDevice) {
	err := s.m.Connect(ctx, d, tries, func(n int) {
		if n > 1 {
			s.setBusy("Connecting to " + d.Name + " · try " + strconv.Itoa(n) + " of " + strconv.Itoa(tries) + "…")
		}
	})
	if err != nil {
		s.say("Couldn't reach " + d.Name + ". Is it on and nearby?")
	} else {
		s.used(d.Address)
		s.say("Connected to " + d.Name)
	}
	s.refresh(ctx)
}

// ReconnectLast connects the device used last, turning Bluetooth on first if
// it's off. With it connected already, or none used, it says so. It reports
// false while another job is under way.
func (s *Service) ReconnectLast() bool {
	return s.run("Reconnecting…", func(ctx context.Context) {
		ds, err := s.m.Devices(ctx)
		if errors.Is(err, platform.ErrBluetoothOff) {
			s.setBusy("Turning Bluetooth on…")
			if s.m.PowerOn(ctx) != nil {
				s.say("Couldn't turn Bluetooth on")
				return
			}
			// The adapter may take a moment to list what it remembers.
			for range 5 {
				if ds, err = s.m.Devices(ctx); err == nil && len(ds) > 0 {
					break
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Second):
				}
			}
		}
		if err != nil {
			s.say("Couldn't ask Bluetooth for its devices")
			return
		}
		ds = s.ordered(ds)
		if len(ds) == 0 {
			s.say("No devices paired. Pair one in NextUI's Settings → Bluetooth")
			return
		}
		last := pickLast(ds, s.recent())
		if last.Connected {
			s.say(last.Name + " is connected")
			s.refresh(ctx)
			return
		}
		s.setBusy("Connecting to " + last.Name + "…")
		s.connect(ctx, last)
	})
}

// pickLast is the device to reconnect: the one used last, else the first
// pair of headphones or speaker, else the first.
func pickLast(ds []platform.BTDevice, recent []string) platform.BTDevice {
	for _, a := range recent {
		if i := slices.IndexFunc(ds, func(d platform.BTDevice) bool { return d.Address == a }); i >= 0 {
			return ds[i]
		}
	}
	if i := slices.IndexFunc(ds, func(d platform.BTDevice) bool { return d.Kind == "Headphones" || d.Kind == "Speaker" }); i >= 0 {
		return ds[i]
	}
	return ds[0]
}
