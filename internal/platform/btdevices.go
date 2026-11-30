package platform

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// BTDevice is a Bluetooth device BlueZ remembers: one paired, or trusted,
// before.
type BTDevice struct {
	Path      dbus.ObjectPath
	Address   string
	Name      string
	Kind      string // "Headphones", "Speaker", "Controller", "Keyboard", "Mouse" or "Device"
	Connected bool
	Paired    bool
	Trusted   bool
}

// The bus calls the device list makes, so tests can stand in for BlueZ.
type bluezBus interface {
	objects(ctx context.Context) (map[dbus.ObjectPath]map[string]map[string]dbus.Variant, error)
	set(ctx context.Context, path dbus.ObjectPath, iface, prop string, v any) error
	call(ctx context.Context, path dbus.ObjectPath, method string) error
}

// systemBus is BlueZ on the system bus.
type systemBus struct{ b *Bluetooth }

func (s systemBus) conn() (*dbus.Conn, error) {
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	if s.b.conn == nil {
		c, err := dbus.ConnectSystemBus()
		if err != nil {
			return nil, err
		}
		s.b.conn = c
	}
	return s.b.conn, nil
}

func (s systemBus) objects(ctx context.Context) (map[dbus.ObjectPath]map[string]map[string]dbus.Variant, error) {
	c, err := s.conn()
	if err != nil {
		return nil, err
	}
	var objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	err = c.Object("org.bluez", "/").CallWithContext(ctx, "org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects)
	return objects, err
}

func (s systemBus) set(ctx context.Context, path dbus.ObjectPath, iface, prop string, v any) error {
	c, err := s.conn()
	if err != nil {
		return err
	}
	return c.Object("org.bluez", path).CallWithContext(ctx, "org.freedesktop.DBus.Properties.Set", 0,
		iface, prop, dbus.MakeVariant(v)).Err
}

func (s systemBus) call(ctx context.Context, path dbus.ObjectPath, method string) error {
	c, err := s.conn()
	if err != nil {
		return err
	}
	return c.Object("org.bluez", path).CallWithContext(ctx, method, 0).Err
}

// bus is the bus the device list asks: BlueZ's, unless a test set another.
func (b *Bluetooth) bus() bluezBus {
	if b.test != nil {
		return b.test
	}
	return systemBus{b}
}

// ErrBluetoothOff is returned when Bluetooth is off: no adapter, or one not
// powered.
var ErrBluetoothOff = errors.New("bluetooth is off")

// Devices lists the devices BlueZ remembers, paired or trusted, connected
// ones first, then by name. It reports ErrBluetoothOff when Bluetooth is
// off.
func (b *Bluetooth) Devices(ctx context.Context) ([]BTDevice, error) {
	if b.test == nil && !hasAdapter(b.sys) {
		return nil, ErrBluetoothOff
	}
	objects, err := b.bus().objects(ctx)
	if err != nil {
		return nil, err
	}
	if _, ok := adapter(objects); !ok {
		return nil, ErrBluetoothOff
	}
	var out []BTDevice
	for path, ifaces := range objects {
		dev, ok := ifaces["org.bluez.Device1"]
		if !ok {
			continue
		}
		d := BTDevice{Path: path}
		d.Address, _ = dev["Address"].Value().(string)
		d.Connected, _ = dev["Connected"].Value().(bool)
		d.Paired, _ = dev["Paired"].Value().(bool)
		d.Trusted, _ = dev["Trusted"].Value().(bool)
		if !d.Paired && !d.Trusted {
			continue // seen in a scan, never used
		}
		alias, _ := dev["Alias"].Value().(string)
		name, _ := dev["Name"].Value().(string)
		d.Name = cmp.Or(alias, name, d.Address)
		icon, _ := dev["Icon"].Value().(string)
		d.Kind = kindOf(icon)
		out = append(out, d)
	}
	slices.SortFunc(out, func(x, y BTDevice) int {
		if x.Connected != y.Connected {
			if x.Connected {
				return -1
			}
			return 1
		}
		return cmp.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	return out, nil
}

// adapter is the Bluetooth adapter's path among objects, if one is powered.
func adapter(objects map[dbus.ObjectPath]map[string]map[string]dbus.Variant) (dbus.ObjectPath, bool) {
	for path, ifaces := range objects {
		if a, ok := ifaces["org.bluez.Adapter1"]; ok {
			on, _ := a["Powered"].Value().(bool)
			return path, on
		}
	}
	return "", false
}

// kindOf names what a device is by the icon BlueZ gives it.
func kindOf(icon string) string {
	switch {
	case icon == "audio-card":
		return "Speaker"
	case strings.HasPrefix(icon, "audio-"):
		return "Headphones"
	case icon == "input-gaming":
		return "Controller"
	case icon == "input-keyboard":
		return "Keyboard"
	case icon == "input-mouse" || icon == "input-tablet":
		return "Mouse"
	}
	return "Device"
}

// Connect connects d, trusting it first so it may connect again by itself,
// trying up to tries times; each try reports through try, numbered from 1.
func (b *Bluetooth) Connect(ctx context.Context, d BTDevice, tries int, try func(n int)) error {
	bus := b.bus()
	sctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	bus.set(sctx, d.Path, "org.bluez.Device1", "Trusted", true)
	cancel()
	var err error
	for n := 1; n <= tries; n++ {
		if try != nil {
			try(n)
		}
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		err = bus.call(cctx, d.Path, "org.bluez.Device1.Connect")
		cancel()
		if err == nil || b.connected(ctx, d.Path) {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if n < tries {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(b.pause):
			}
		}
	}
	return err
}

// connected reports whether the device at path is connected now.
func (b *Bluetooth) connected(ctx context.Context, path dbus.ObjectPath) bool {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	objects, err := b.bus().objects(ctx)
	if err != nil {
		return false
	}
	on, _ := objects[path]["org.bluez.Device1"]["Connected"].Value().(bool)
	return on
}

// Disconnect disconnects d.
func (b *Bluetooth) Disconnect(ctx context.Context, d BTDevice) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return b.bus().call(ctx, d.Path, "org.bluez.Device1.Disconnect")
}

// PowerOn turns Bluetooth on as NextUI's settings do: it starts the
// firmware's Bluetooth service if no adapter is up, powers the adapter, and
// writes bluetooth=1 to NextUI's settings so they agree.
func (b *Bluetooth) PowerOn(ctx context.Context) error {
	if b.test == nil && !hasAdapter(b.sys) {
		if script := btInitScript(); script != "" {
			sctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			exec.CommandContext(sctx, "sh", script, "start").Run()
			cancel()
		}
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		qctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		objects, err := b.bus().objects(qctx)
		cancel()
		if err == nil {
			path, on := adapter(objects)
			if on {
				setNextUIBluetooth(nextUISettings(), true)
				return nil
			}
			if path != "" {
				sctx, cancel := context.WithTimeout(ctx, 3*time.Second)
				b.bus().set(sctx, path, "org.bluez.Adapter1", "Powered", true)
				cancel()
			}
		}
		if time.Now().After(deadline) {
			return ErrBluetoothOff
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(b.pause):
		}
	}
}

// btInitScript is NextUI's script that starts Bluetooth, or "" if it isn't
// there.
func btInitScript() string {
	sys := cmp.Or(os.Getenv("SYSTEM_PATH"), "/mnt/SDCARD/.system/tg5040")
	p := filepath.Join(sys, "etc", "bluetooth", "bt_init.sh")
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

// nextUISettings is NextUI's text settings file, where bluetooth=1 says
// Bluetooth is on.
func nextUISettings() string {
	return filepath.Join(cmp.Or(os.Getenv("SHARED_USERDATA_PATH"), "/mnt/SDCARD/.userdata/shared"), "minuisettings.txt")
}

// setNextUIBluetooth writes bluetooth=1 or 0 into the settings file at path,
// keeping the rest, if the file is there.
func setNextUIBluetooth(path string, on bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	v := "bluetooth=0"
	if on {
		v = "bluetooth=1"
	}
	var out bytes.Buffer
	found := false
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "bluetooth=") {
			line, found = v, true
		}
		out.WriteString(line + "\n")
	}
	if !found {
		out.WriteString(v + "\n")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
