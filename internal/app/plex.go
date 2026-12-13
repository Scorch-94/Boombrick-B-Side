package app

import (
	"cmp"
	"strings"

	"github.com/ujjwal313/boombrick/internal/media"
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/plex"
	plexscreen "github.com/ujjwal313/boombrick/internal/screens/plex"
)

// Plex is what the app needs from the Plex library. *plex.Library is one.
type Plex interface {
	plexscreen.Source
	Ready() <-chan struct{}
	Fetch(keys ...string)
	FetchFirst(key string)
	File(key string) (string, bool)
	FetchState(key string) (plex.FetchState, float32)
	Fetched() <-chan struct{}
	Outcomes() []plex.Fetched
}

// plexAhead is how many songs after the one starting are fetched with it,
// so they play gapless and on through a dropped connection.
const plexAhead = 2

// plexPlayer is what playing Plex songs needs from the player.
type plexPlayer interface {
	SetShuffle(on bool)
	Play(tracks []player.Track, start int)
	Enqueue(tracks []player.Track)
}

// plexActions plays Plex songs for the Plex screens: one fetched plays from
// its file, any other as a pending track while it is fetched.
type plexActions struct {
	px Plex
	p  plexPlayer
}

// plexTrack is t as a queue entry, with its file when it has been fetched.
func plexTrack(px Plex, t plex.Track) player.Track {
	out := player.Track{PlexKey: t.Key, Title: t.Title, Artist: t.Artist, AlbumArtist: cmp.Or(t.AlbumArtist, t.Artist),
		Album: t.Album, Duration: t.Duration, Cover: px.Picture(t.Thumb, 640)}
	out.Path, _ = px.File(t.Key)
	return out
}

func (pa plexActions) tracks(ts []plex.Track) []player.Track {
	out := make([]player.Track, len(ts))
	for i, t := range ts {
		out[i] = plexTrack(pa.px, t)
	}
	return out
}

// Play plays ts from start, in order; the one starting is fetched first,
// then the few after it.
func (pa plexActions) Play(ts []plex.Track, start int) {
	if len(ts) == 0 {
		return
	}
	start = min(max(start, 0), len(ts)-1)
	tracks := pa.tracks(ts)
	if tracks[start].Pending() {
		pa.px.FetchFirst(ts[start].Key)
	}
	var ahead []string
	for i := start + 1; i < len(ts) && len(ahead) < plexAhead; i++ {
		ahead = append(ahead, ts[i].Key)
	}
	pa.px.Fetch(ahead...)
	pa.p.SetShuffle(false)
	pa.p.Play(tracks, start)
}

func (pa plexActions) Enqueue(ts []plex.Track) {
	pa.p.Enqueue(pa.tracks(ts))
}

// plexSettler is what settling fetched songs needs from the player.
type plexSettler interface {
	Resolve(key, path string)
	Drop(key string) int
}

// followPlex gives the player the Plex songs fetched, and takes those that
// failed out of the queue; and fetches first the song playback waits on,
// handing over its file at once when it was fetched before. It runs off the
// UI thread, as Resolve and Drop may open the next file, and ends when the
// app closes.
func (a *App) followPlex(px Plex, p plexSettler) {
	for {
		select {
		case <-a.stop:
			return
		case <-px.Fetched():
			for _, o := range px.Outcomes() {
				if o.Path != "" {
					p.Resolve(player.PlexPrefix+o.Key, o.Path)
				} else if p.Drop(player.PlexPrefix+o.Key) > 0 {
					a.plexSkipped.Store(true)
				}
			}
			a.downloaded.Store(true) // Now Playing shows how far it's got
			a.wake()
		case t := <-a.plexWaits:
			if path, ok := px.File(t.PlexKey); ok {
				p.Resolve(t.WaitKey(), path)
				continue
			}
			px.FetchFirst(t.PlexKey)
		case keys := <-a.plexNext:
			px.Fetch(keys...)
		}
	}
}

// askPlex hands followPlex the Plex song playback now waits on, in place of
// any it hasn't taken yet.
func (a *App) askPlex(t player.Track) {
	select {
	case <-a.plexWaits:
	default:
	}
	a.plexWaits <- t
}

// plexUpcoming has the next Plex song after the one playing fetched, while
// this one plays, so it follows gapless.
func (a *App) plexUpcoming() {
	t, ok := a.opts.Player.Upcoming()
	if !ok || !t.Pending() || t.PlexKey == "" {
		return
	}
	select {
	case <-a.plexNext:
	default:
	}
	a.plexNext <- []string{t.PlexKey}
}

// downloadState is where the song playback waits on stands, for Now
// Playing: a Plex song's fetching, or a YouTube Music song's download.
func (a *App) downloadState(key string) (media.DownloadState, float32) {
	if k, ok := strings.CutPrefix(key, player.PlexPrefix); ok {
		if a.opts.Plex == nil {
			return media.Queued, 0
		}
		st, p := a.opts.Plex.FetchState(k)
		switch st {
		case plex.FetchRunning:
			return media.Downloading, p
		case plex.FetchDone:
			return media.Saved, 1
		case plex.FetchFailed:
			return media.Failed, 0
		}
		return media.Queued, 0
	}
	if a.opts.Downloads == nil {
		return media.Queued, 0
	}
	return a.opts.Downloads.State(key)
}

// plexTab is the Plex tab's root.
func (a *App) plexTab() *plexscreen.Tab {
	return plexscreen.NewTab(&plexscreen.Env{Nav: a, Src: a.opts.Plex, Acts: plexActions{px: a.opts.Plex, p: a.player},
		Player: a.opts.Player})
}
