package platform

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// brick sets up a fake Brick: its /sys with the battery as given, and NextUI's
// LED settings with F1 set to static blue at 60.
func brick(t *testing.T, online, toFull, capacity string) (*Lights, string) {
	t.Helper()
	sys := sysfs(t, map[string]string{
		"power_supply/axp2202-usb/online":               online,
		"power_supply/axp2202-battery/time_to_full_now": toFull,
		"power_supply/axp2202-battery/capacity":         capacity,
	})
	if err := os.MkdirAll(filepath.Join(sys, "class/led_anim"), 0o755); err != nil {
		t.Fatal(err)
	}
	shared := t.TempDir()
	settings := "[FN 1 key]\nfilename=f1\neffect=4\ncolor1=0x0000FF\nspeed=1000\nbrightness=60\ninbrightness=90\n" +
		"[FN 2 key]\nfilename=f2\neffect=4\ncolor1=0x0000FF\nspeed=1000\nbrightness=60\ninbrightness=90\n"
	if err := os.WriteFile(filepath.Join(shared, "ledsettings_brick.txt"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEVICE", "brick")
	t.Setenv("SHARED_USERDATA_PATH", shared)
	l := NewLights(sys)
	if l == nil {
		t.Fatal("no lights on a Brick")
	}
	return l, filepath.Join(sys, "class/led_anim")
}

func led(t *testing.T, dir, name string) string {
	t.Helper()
	return readLine(dir, name)
}

// Unplugged, the lights go back to those set in NextUI.
func TestLightsUnplugged(t *testing.T) {
	l, dir := brick(t, "0", "0", "60")
	if p := l.profile(); p != lightsNormal {
		t.Fatalf("profile %d", p)
	}
	l.set(lightsNormal)
	for name, want := range map[string]string{
		"effect_f1": "4", "effect_rgb_hex_f1": "0000FF", "max_scale_f1f2": "60", "effect_cycles_f1": "-1",
		"effect_f2": "4", "effect_rgb_hex_f2": "0000FF",
		"effect_m": "4", "effect_rgb_hex_m": "FFFFFF", "max_scale": "100", "max_scale_lr": "100",
	} {
		if got := led(t, dir, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "max_scale_f2")); err == nil {
		t.Error("F2 has a brightness of its own written")
	}
}

// Plugged in and filling, green breathing; full on the charger, the usual.
func TestLightsCharging(t *testing.T) {
	l, dir := brick(t, "1", "3600", "60")
	if p := l.profile(); p != lightsCharging {
		t.Fatalf("profile %d", p)
	}
	l.set(lightsCharging)
	if e, c, b := led(t, dir, "effect_f1"), led(t, dir, "effect_rgb_hex_f1"), led(t, dir, "max_scale_f1f2"); e != "2" || c != "00FF00" || b != "90" {
		t.Fatalf("charging: effect %s, colour %s, brightness %s", e, c, b)
	}
	full, _ := brick(t, "1", "0", "100")
	if p := full.profile(); p != lightsNormal {
		t.Fatalf("full on the charger: profile %d", p)
	}
}

func TestLightsLowBattery(t *testing.T) {
	for capacity, want := range map[string]lightProfile{"15": lightsLow, "9": lightsCritical, "20": lightsNormal} {
		l, _ := brick(t, "0", "0", capacity)
		if p := l.profile(); p != want {
			t.Errorf("at %s%%: profile %d, want %d", capacity, p, want)
		}
	}
}

// Watch sets them at once, and again when the Brick's unplugged.
func TestLightsWatch(t *testing.T) {
	l, dir := brick(t, "1", "3600", "60")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { l.Watch(ctx, 10*time.Millisecond); close(done) }()
	defer func() { cancel(); <-done }()
	wait := func(want string) {
		t.Helper()
		for range 200 {
			if led(t, dir, "effect_rgb_hex_f1") == want {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("F1's colour stayed %q, want %q", led(t, dir, "effect_rgb_hex_f1"), want)
	}
	wait("00FF00")
	os.WriteFile(filepath.Join(l.sys, "class/power_supply/axp2202-usb/online"), []byte("0\n"), 0o644)
	wait("0000FF")
}

func TestNoLightsOffABrick(t *testing.T) {
	t.Setenv("DEVICE", "smartpro")
	if NewLights(t.TempDir()) != nil {
		t.Fatal("lights off a Brick")
	}
}
