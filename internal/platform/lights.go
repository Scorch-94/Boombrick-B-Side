package platform

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The lights are the Brick's LEDs: F1, F2, the top bar and the triggers.
// NextUI's apps set them by its rules as the battery changes, but only while
// one of them is running: a Brick unplugged with B-Side open stays green. So
// B-Side keeps the same rules while it runs, the same way: green breathing
// while charging, red blinking under 10 % and orange under 20 %, and the
// lights as set in NextUI's Settings otherwise.

// light is one LED's settings, as NextUI keeps them.
type light struct {
	file                     string // its name in /sys/class/led_anim
	effect, speed            int
	brightness, inbrightness int
	color                    uint32
	cycles                   int
}

// lightProfile is which of NextUI's rules applies.
type lightProfile int

const (
	lightsNormal lightProfile = iota
	lightsCharging
	lightsLow
	lightsCritical
)

// lowCharge is NextUI's PWR_LOW_CHARGE.
const lowCharge = 10

// Lights keeps the LEDs to NextUI's rules on a Brick or Brick Pro.
type Lights struct {
	sys, settings string // /sys, and NextUI's LED settings file
	pro           bool
}

// NewLights returns the lights of the device NextUI names in $DEVICE, or nil
// if it isn't a Brick or Brick Pro, or has no LEDs to set.
func NewLights(sys string) *Lights {
	dev := os.Getenv("DEVICE")
	if dev != "brick" && dev != "brickpro" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(sys, "class/led_anim")); err != nil {
		return nil
	}
	name := "ledsettings_brick.txt"
	if dev == "brickpro" {
		name = "ledsettings_brickpro.txt"
	}
	shared := cmp.Or(os.Getenv("SHARED_USERDATA_PATH"), "/mnt/SDCARD/.userdata/shared")
	return &Lights{sys: sys, settings: filepath.Join(shared, name), pro: dev == "brickpro"}
}

// Watch sets the lights now and again whenever the rule changes, checking
// every until ctx ends, with the screen off as well as on.
func (l *Lights) Watch(ctx context.Context, every time.Duration) {
	last := lightProfile(-1)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if p := l.profile(); p != last {
			last = p
			l.set(p)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// profile is the rule that applies now, judged as NextUI judges it: charging
// while the USB supply is online and the battery isn't yet full.
func (l *Lights) profile() lightProfile {
	ps := filepath.Join(l.sys, "class/power_supply")
	online, _ := strconv.Atoi(readLine(filepath.Join(ps, "axp2202-usb"), "online"))
	toFull, _ := strconv.Atoi(readLine(filepath.Join(ps, "axp2202-battery"), "time_to_full_now"))
	charge, err := strconv.Atoi(readLine(filepath.Join(ps, "axp2202-battery"), "capacity"))
	switch {
	case online == 1 && toFull > 0:
		return lightsCharging
	case err != nil:
		return lightsNormal
	case charge < lowCharge:
		return lightsCritical
	case charge < lowCharge+10:
		return lightsLow
	}
	return lightsNormal
}

// set writes profile p's lights, made from the ones set in NextUI.
func (l *Lights) set(p lightProfile) {
	for _, lt := range l.read() {
		indicator := true
		switch p {
		case lightsNormal:
			indicator = false
		case lightsCharging:
			lt.effect, lt.color, lt.cycles = 2, 0x00FF00, -1 // breathe
		case lightsLow:
			lt.effect, lt.color, lt.cycles = 3, 0xFF3300, -1 // blink
		case lightsCritical:
			lt.effect, lt.color, lt.cycles = 3, 0xFF0000, -1
		}
		l.write(lt, indicator)
	}
}

// write sets one light as NextUI does, the effect last, which applies the
// rest. F1 and F2 share a brightness, which F1's sets.
func (l *Lights) write(lt light, indicator bool) {
	dir := filepath.Join(l.sys, "class/led_anim")
	put := func(name, v string) { _ = os.WriteFile(filepath.Join(dir, name), []byte(v+"\n"), 0o644) }
	if lt.file != "f2" {
		scale := "max_scale_" + lt.file
		switch lt.file {
		case "m":
			scale = "max_scale"
		case "f1":
			scale = "max_scale_f1f2"
		}
		b := lt.brightness
		if indicator {
			b = lt.inbrightness
		}
		put(scale, strconv.Itoa(b))
	}
	put("effect_cycles_"+lt.file, strconv.Itoa(lt.cycles))
	put("effect_duration_"+lt.file, strconv.Itoa(lt.speed))
	put("effect_rgb_hex_"+lt.file, fmt.Sprintf("%06X", lt.color))
	put("effect_"+lt.file, strconv.Itoa(lt.effect))
}

// read is the lights as set in NextUI's Settings: its defaults, with what its
// settings file changes, read afresh so a change there is picked up.
func (l *Lights) read() []light {
	files := []string{"f1", "f2", "m", "lr"}
	if l.pro {
		files = append(files, "rear")
	}
	lights := make([]light, len(files))
	for i, f := range files {
		lights[i] = light{file: f, effect: 4, speed: 1000, brightness: 100, inbrightness: 100, color: 0xFFFFFF}
	}
	fh, err := os.Open(l.settings)
	if err != nil {
		return lights
	}
	defer fh.Close()
	at := -1
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			if at++; at < len(lights) {
				lights[at].cycles = -1
			}
			continue
		}
		if at < 0 || at >= len(lights) {
			continue
		}
		key, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		lt := &lights[at]
		n, nerr := strconv.Atoi(v)
		switch key {
		case "filename":
			lt.file = v
		case "color1":
			if c, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(v), "0x"), 16, 32); err == nil {
				lt.color = uint32(c)
			}
		case "effect", "speed", "brightness", "inbrightness":
			if nerr != nil {
				continue
			}
			switch key {
			case "effect":
				lt.effect = n
			case "speed":
				lt.speed = n
			case "brightness":
				lt.brightness = n
			case "inbrightness":
				lt.inbrightness = n
			}
		}
	}
	return lights
}
