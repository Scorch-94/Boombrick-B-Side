// Package plex is the Plex tab: signing in with a code, then the server's
// albums, the ones added lately, its artists and playlists, an album's or a
// playlist's songs, an artist's albums, and search.
package plex

import (
	"github.com/ujjwal313/boombrick/internal/player"
	"github.com/ujjwal313/boombrick/internal/plex"
	"github.com/ujjwal313/boombrick/internal/screens"
	"github.com/ujjwal313/boombrick/internal/ui/widgets"
)

// tab is the Plex tab's ID.
const tab = widgets.TabPlex

// Source is the account and the server's music as these screens ask for
// them: each list call returns what is known at once, with have false until
// an answer has come, and asks for what isn't. *plex.Library is one.
type Source interface {
	Status() plex.Status
	SignIn()
	CancelSignIn()
	SignOut()
	Retry()
	Albums() ([]plex.Album, bool, error)
	Recent() ([]plex.Album, bool, error)
	Artists() ([]plex.Artist, bool, error)
	Playlists() ([]plex.Playlist, bool, error)
	ArtistAlbums(key string) ([]plex.Album, bool, error)
	Tracks(albumKey string) ([]plex.Track, bool, error)
	PlaylistTracks(key string) ([]plex.Track, bool, error)
	Search(q string) (plex.Results, bool, error)
	Picture(path string, px int) string
	Version() uint64
}

// Actions play songs: fetched ones from their files, the others once
// fetched, the one starting first.
type Actions interface {
	Play(ts []plex.Track, start int)
	Enqueue(ts []plex.Track)
}

// Player says what plays. *player.Player is one.
type Player interface {
	State() player.State
}

// Env is what the Plex screens work with, shared by them all.
type Env struct {
	Nav    screens.Nav
	Src    Source
	Acts   Actions
	Player Player
}

// artPx is the size pictures are asked for at: one size for rows and pages,
// so that they share the picture.
const artPx = 320

// art is a picture of the server's at path, over a placeholder made from
// name.
func (e *Env) art(name, path string) widgets.ArtSpec {
	s := widgets.SpecFor(name)
	if u := e.Src.Picture(path, artPx); u != "" {
		s.Cover.URL = u
	}
	return s
}

// playing is the key of the Plex song playing, or "".
func (e *Env) playing() string { return e.Player.State().Track.PlexKey }
