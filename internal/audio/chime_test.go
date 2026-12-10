package audio

import (
	"testing"
	"time"
)

// The chimes are quiet, rise to unlock and fall to lock, and end in silence.
func TestChime(t *testing.T) {
	up, down := Chime(true), Chime(false)
	if len(up) != len(down) || len(up)%2 != 0 || len(up) == 0 {
		t.Fatalf("lengths %d and %d", len(up), len(down))
	}
	for _, pcm := range [][]float32{up, down} {
		for _, v := range pcm {
			if v > 0.13 || v < -0.13 {
				t.Fatalf("too loud: %v", v)
			}
		}
		if last := pcm[len(pcm)-2]; last > 1e-4 || last < -1e-4 {
			t.Fatalf("ends at %v, not silence", last)
		}
	}
	if slicesEqual(up, down) {
		t.Fatal("lock and unlock sound the same")
	}
}

func slicesEqual(a, b []float32) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return len(a) == len(b)
}

// With nothing playing, a sound plays alone, and the output is let go of a
// little later.
func TestSoundAlone(t *testing.T) {
	out := &sink{}
	e := NewEngine(out, nil)
	defer e.Close()
	pcm := Chime(true)
	e.Sound(pcm)
	eventually(t, "the sound to play", func() bool { return out.written() == int64(len(pcm)/2) })
	if out.isClosed() {
		t.Fatal("the output closed as the sound played")
	}
	time.Sleep(soundRelease)
	eventually(t, "the output to be let go of", out.isClosed)
}

// While music plays, a sound is mixed into it rather than written after it,
// and playback carries on.
func TestSoundOverMusic(t *testing.T) {
	out := &sink{}
	e := NewEngine(out, nil)
	defer e.Close()
	src := &ramp{rate: OutputRate, n: OutputRate * 30}
	e.Play(src)
	eventually(t, "playback", func() bool { return out.written() > 0 })
	e.Sound(Chime(false))
	eventually(t, "the sound to be mixed in", func() bool {
		e.mu.Lock()
		defer e.mu.Unlock()
		return e.chime == nil
	})
	st := e.Status()
	if !st.Playing || st.Source != src {
		t.Fatalf("playback stopped: %+v", st)
	}
	// Every frame written was the music's.
	time.Sleep(20 * time.Millisecond)
	e.Pause()
	eventually(t, "the pause", func() bool { return out.dropCount() > 0 })
	if w, f := out.written(), e.Status().Frame; w < f {
		t.Fatalf("wrote %d frames for %d of music", w, f)
	}
}
