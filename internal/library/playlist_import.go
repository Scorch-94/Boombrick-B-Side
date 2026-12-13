package library

import (
	"hash/fnv"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ImportPrefix starts the IDs a .csv playlist's songs are imported under,
// and the URIs of those imports. The song an import downloads for a row is
// tagged with the row's ID (in SpotifyIDTag, where a Spotify import puts its
// track's), so the playlist finds it whatever YouTube Music called it.
const ImportPrefix = "csv:"

// IsImportID reports whether id names a .csv playlist's song, not a
// Spotify track.
func IsImportID(id string) bool { return strings.HasPrefix(id, ImportPrefix) }

// importID is the row's song's ID for importing it: its title, first
// artist and album, folded, so it stays the same when the file is written
// again.
func (row csvRow) importID() string {
	h := fnv.New64a()
	artist := ""
	if len(row.artists) > 0 {
		artist = row.artists[0]
	}
	for _, s := range []string{row.title, artist, row.album} {
		h.Write([]byte(foldText(s)))
		h.Write([]byte{0})
	}
	return ImportPrefix + strconv.FormatUint(h.Sum64(), 36)
}

// WantedSong is a song a .csv playlist lists that the library hasn't got,
// as the playlist gives it, to look for on YouTube Music.
type WantedSong struct {
	ID       string // ImportPrefix and the row's hash
	Title    string
	Artists  []string
	Album    string
	Duration time.Duration // 0 if not given
	ISRC     string        // "" if not given
}

// Wanted is the songs a .csv playlist lists that aren't found, each once, in
// the file's order; nil for any other playlist. Rows with only a path, which
// can't be looked for, are left out.
func (pl *Playlist) Wanted() []WantedSong {
	if !strings.EqualFold(filepath.Ext(pl.Path), ".csv") {
		return nil
	}
	var out []WantedSong
	seen := map[string]bool{}
	for _, row := range pl.lostRows {
		if row.title == "" {
			continue
		}
		id := row.importID()
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, WantedSong{ID: id, Title: row.title, Artists: row.artists, Album: row.album,
			Duration: row.duration, ISRC: row.isrc})
	}
	return out
}

// ImportURI names the import of pl's wanted songs: its file, and the name
// its rows give it in a file holding several playlists.
func (pl *Playlist) ImportURI() string {
	uri := ImportPrefix + pl.Path
	if pl.csvName != "" {
		uri += "#" + pl.csvName
	}
	return uri
}
