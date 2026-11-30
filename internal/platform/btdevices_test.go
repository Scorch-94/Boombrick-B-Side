package platform

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/godbus/dbus/v5"
)

// fakeBluez is BlueZ with an adapter and devices, connecting those it's
// told to after fails failures.
type fakeBluez struct {
	mu      sync.Mutex
	powered bool
	devs    map[dbus.ObjectPath]map[string]dbus.Variant
	fails   int
	calls   []string
}

func (f *fakeBluez) objects(context.Context) (map[dbus.ObjectPath]map[string]map[string]dbus.Variant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[dbus.ObjectPath]map[string]map[string]dbus.Variant{
		"/org/bluez/hci0": {"org.bluez.Adapter1": {"Powered": dbus.MakeVariant(f.powered)}},
	}
	for p, d := range f.devs {
		c := map[string]dbus.Variant{}
		for k, v := range d {
			c[k] = v
		}
		out[p] = map[string]map[string]dbus.Variant{"org.bluez.Device1": c}
	}
	return out, nil
}

func (f *fakeBluez) set(_ context.Context, path dbus.ObjectPath, iface, prop string, v any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, "set "+string(path)+" "+prop)
	if iface == "org.bluez.Adapter1" {
		f.powered = v.(bool)
	} else {
		f.devs[path][prop] = dbus.MakeVariant(v)
	}
	return nil
}

func (f *fakeBluez) call(_ context.Context, path dbus.ObjectPath, method string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, method+" "+string(path))
	switch method {
	case "org.bluez.Device1.Connect":
		if f.fails > 0 {
			f.fails--
			return errors.New("org.bluez.Error.Failed")
		}
		f.devs[path]["Connected"] = dbus.MakeVariant(true)
	case "org.bluez.Device1.Disconnect":
		f.devs[path]["Connected"] = dbus.MakeVariant(false)
	}
	return nil
}

func dev(name, icon string, paired, connected bool) map[string]dbus.Variant {
	return map[string]dbus.Variant{"Alias": dbus.MakeVariant(name), "Icon": dbus.MakeVariant(icon),
		"Paired": dbus.MakeVariant(paired), "Connected": dbus.MakeVariant(connected), "Address": dbus.MakeVariant("AA:" + name)}
}

func testBluetooth() (*Bluetooth, *fakeBluez) {
	f := &fakeBluez{powered: true, devs: map[dbus.ObjectPath]map[string]dbus.Variant{
		"/org/bluez/hci0/dev_1": dev("Beats Fit Pro", "audio-headset", true, false),
		"/org/bluez/hci0/dev_2": dev("8BitDo", "input-gaming", true, true),
		"/org/bluez/hci0/dev_3": dev("Scan Thing", "", false, false),
		"/org/bluez/hci0/dev_4": dev("JBL Flip", "audio-card", true, false),
	}}
	return &Bluetooth{test: f}, f
}

func TestDevicesList(t *testing.T) {
	b, f := testBluetooth()
	ds, err := b.Devices(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range ds {
		got = append(got, d.Name+"/"+d.Kind)
	}
	if want := []string{"8BitDo/Controller", "Beats Fit Pro/Headphones", "JBL Flip/Speaker"}; !slices.Equal(got, want) {
		t.Fatalf("devices %v, want %v", got, want)
	}
	f.powered = false
	if _, err := b.Devices(context.Background()); !errors.Is(err, ErrBluetoothOff) {
		t.Fatalf("off: %v", err)
	}
}

func TestConnectRetries(t *testing.T) {
	b, f := testBluetooth()
	f.fails = 2
	ds, _ := b.Devices(context.Background())
	var tries []int
	if err := b.Connect(context.Background(), ds[1], 3, func(n int) { tries = append(tries, n) }); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tries, []int{1, 2, 3}) || f.calls[0] != "set /org/bluez/hci0/dev_1 Trusted" {
		t.Fatalf("tries %v, calls %v", tries, f.calls)
	}
	f.fails = 5
	b.Disconnect(context.Background(), ds[1])
	if err := b.Connect(context.Background(), ds[1], 2, nil); err == nil {
		t.Fatal("connected through failures")
	}
	b.Disconnect(context.Background(), ds[0])
	if ds, _ := b.Devices(context.Background()); ds[0].Connected {
		t.Fatalf("still connected: %+v", ds[0])
	}
}

func TestPowerOn(t *testing.T) {
	b, f := testBluetooth()
	f.powered = false
	dir := t.TempDir()
	t.Setenv("SHARED_USERDATA_PATH", dir)
	settings := filepath.Join(dir, "minuisettings.txt")
	os.WriteFile(settings, []byte("font=1\nbluetooth=0\nwifi=1\n"), 0o644)
	if err := b.PowerOn(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !f.powered {
		t.Fatal("the adapter wasn't powered")
	}
	if data, _ := os.ReadFile(settings); string(data) != "font=1\nbluetooth=1\nwifi=1\n" {
		t.Fatalf("settings %q", data)
	}
}
