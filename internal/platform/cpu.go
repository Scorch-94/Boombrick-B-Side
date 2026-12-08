package platform

import (
	"cmp"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// CPUSaver puts the CPU in NextUI's power-save mode and back, by NextUI's own
// governor script: "powersave" is the conservative governor, up to the middle
// speed (1.2 GHz on the Brick), "auto" schedutil up to the second highest
// (1.8 GHz), which NextUI's launcher leaves it on. The script runs on a
// goroutine of its own, so the UI never waits for it, and only the latest
// wish runs.
type CPUSaver struct {
	run func(mode string) error
	log *slog.Logger

	mu      sync.Mutex
	want    bool // power save asked for
	saving  bool // power save in force
	closed  bool
	changed chan struct{}
}

// NewCPUSaver returns a saver using NextUI's governor script, or nil where
// there is none.
func NewCPUSaver(log *slog.Logger) *CPUSaver {
	script := filepath.Join(cmp.Or(os.Getenv("SYSTEM_PATH"), "/mnt/SDCARD/.system/tg5040"), "bin", "governor.sh")
	if _, err := os.Stat(script); err != nil {
		return nil
	}
	return newCPUSaver(func(mode string) error { return exec.Command("sh", script, mode).Run() }, log)
}

func newCPUSaver(run func(string) error, log *slog.Logger) *CPUSaver {
	c := &CPUSaver{run: run, log: log, changed: make(chan struct{}, 1)}
	go c.loop()
	return c
}

// Save asks for power save, on, or the usual mode.
// After Close it does nothing.
func (c *CPUSaver) Save(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.want = on
	select {
	case c.changed <- struct{}{}:
	default:
	}
}

func (c *CPUSaver) loop() {
	for range c.changed {
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return
		}
		if c.want != c.saving {
			c.set(c.want)
		}
		c.mu.Unlock()
	}
}

// set runs the script, with c.mu held.
func (c *CPUSaver) set(on bool) {
	mode := "auto"
	if on {
		mode = "powersave"
	}
	if err := c.run(mode); err != nil {
		if c.log != nil {
			c.log.Warn("cpu mode", "mode", mode, "err", err)
		}
		return
	}
	c.saving = on
	if c.log != nil {
		c.log.Info("cpu mode", "mode", mode)
	}
}

// Close puts the usual mode back, if power save is in force, and stops.
func (c *CPUSaver) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.closed = true
	if c.saving {
		c.set(false)
	}
	close(c.changed)
}
