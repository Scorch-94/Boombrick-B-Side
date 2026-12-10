package audio

import "math"

// Chime is two short, soft notes as interleaved stereo frames at OutputRate,
// for Sound: rising when up, as a thing unlocks, and falling otherwise, as it
// locks. They're quiet: well under the music's level.
func Chime(up bool) []float32 {
	notes := []float64{1046.5, 1568} // C6, then G6
	if !up {
		notes[0], notes[1] = notes[1], notes[0]
	}
	const (
		level = 0.12
		note  = 70 * OutputRate / 1000 // each note's length
		step  = 85 * OutputRate / 1000 // from one note's start to the next's
		fade  = 4 * OutputRate / 1000  // the attack, so it doesn't click
	)
	n := step + note
	pcm := make([]float32, 2*n)
	for k, f := range notes {
		for i := range note {
			t := float64(i) / OutputRate
			env := math.Exp(-t * 45) // a soft ring that dies away
			if i < fade {
				env *= float64(i) / fade
			}
			if tail := note - i; tail < fade { // and ends at zero
				env *= float64(tail) / fade
			}
			v := float32(level * env * math.Sin(2*math.Pi*f*t))
			j := k*step + i
			pcm[2*j] += v
			pcm[2*j+1] += v
		}
	}
	return pcm
}
