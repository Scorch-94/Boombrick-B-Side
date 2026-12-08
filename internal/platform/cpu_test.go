package platform

import (
	"slices"
	"sync"
	"testing"
	"time"
)

type modes struct {
	mu  sync.Mutex
	got []string
}

func (m *modes) run(mode string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.got = append(m.got, mode)
	return nil
}

func (m *modes) list() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.got)
}

func (m *modes) wait(t *testing.T, want ...string) {
	t.Helper()
	for range 200 {
		if slices.Equal(m.list(), want) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("modes %v, want %v", m.list(), want)
}

// Power save goes on and off as asked, the script running only for a
// change, and Close puts the usual mode back.
func TestCPUSaver(t *testing.T) {
	m := &modes{}
	c := newCPUSaver(m.run, nil)
	c.Save(false) // already the usual mode: nothing runs
	c.Save(true)
	m.wait(t, "powersave")
	c.Save(true)
	c.Save(false)
	m.wait(t, "powersave", "auto")
	c.Save(true)
	m.wait(t, "powersave", "auto", "powersave")
	c.Close()
	m.wait(t, "powersave", "auto", "powersave", "auto")
	c.Save(true) // after Close: nothing
	c.Close()
	time.Sleep(20 * time.Millisecond)
	m.wait(t, "powersave", "auto", "powersave", "auto")
}
