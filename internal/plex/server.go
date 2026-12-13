package plex

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Session is a server at the address that answered.
type Session struct {
	c     *Client
	Base  string // the address, without a trailing slash
	Token string // the server's token
}

// Session is s at base.
func (c *Client) Session(base, token string) *Session {
	return &Session{c: c, Base: strings.TrimRight(base, "/"), Token: token}
}

// Album is a music library's album.
type Album struct {
	Key, Title, Artist string
	Year               int
	Thumb              string // the server's path of its picture
	Songs              int
	Added              time.Time
}

// Artist is an album artist.
type Artist struct {
	Key, Title string
	Thumb      string
}

// Playlist is a music playlist on the server.
type Playlist struct {
	Key, Title string
	Thumb      string // its picture, or Composite, the server's mosaic of its albums
	Songs      int
	Duration   time.Duration
}

// Track is a song.
type Track struct {
	Key                        string // the server's rating key: the song's id
	Title, Artist, AlbumArtist string
	Album                      string
	AlbumKey                   string
	Number, Disc               int
	Duration                   time.Duration
	Thumb                      string // the album's picture
	Part                       string // the server's path of the file
	Container                  string // the file's kind: mp3, flac, ogg, m4a…
	Size                       int64
}

// metadata is an item in a MediaContainer as Plex sends it.
type metadata struct {
	RatingKey        string `json:"ratingKey"`
	Key              string `json:"key"`
	Type             string `json:"type"`
	Title            string `json:"title"`
	ParentTitle      string `json:"parentTitle"`
	GrandparentTitle string `json:"grandparentTitle"`
	OriginalTitle    string `json:"originalTitle"`
	ParentRatingKey  string `json:"parentRatingKey"`
	Index            int    `json:"index"`
	ParentIndex      int    `json:"parentIndex"`
	Year             int    `json:"year"`
	ParentYear       int    `json:"parentYear"`
	Duration         int64  `json:"duration"`
	LeafCount        int    `json:"leafCount"`
	AddedAt          int64  `json:"addedAt"`
	Thumb            string `json:"thumb"`
	ParentThumb      string `json:"parentThumb"`
	Composite        string `json:"composite"`
	PlaylistType     string `json:"playlistType"`
	Media            []struct {
		Container string `json:"container"`
		Part      []struct {
			Key       string `json:"key"`
			File      string `json:"file"`
			Container string `json:"container"`
			Size      int64  `json:"size"`
		} `json:"Part"`
	} `json:"Media"`
}

type directory struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Title string `json:"title"`
}

type container struct {
	MediaContainer struct {
		Size      int        `json:"size"`
		TotalSize int        `json:"totalSize"`
		Metadata  []metadata `json:"Metadata"`
		Directory []directory
		Hub       []struct {
			Type     string     `json:"type"`
			Metadata []metadata `json:"Metadata"`
		} `json:"Hub"`
	} `json:"MediaContainer"`
}

func (s *Session) get(ctx context.Context, path string, q url.Values) (container, error) {
	u := s.Base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var c container
	err := s.c.do(ctx, http.MethodGet, u, s.Token, &c)
	return c, err
}

// Section is a music library on the server.
type Section struct {
	Key, Title string
}

// Sections lists the server's music libraries.
func (s *Session) Sections(ctx context.Context) ([]Section, error) {
	c, err := s.get(ctx, "/library/sections", nil)
	if err != nil {
		return nil, err
	}
	var out []Section
	for _, d := range c.MediaContainer.Directory {
		if d.Type == "artist" {
			out = append(out, Section{Key: d.Key, Title: d.Title})
		}
	}
	return out, nil
}

// pageSize is how many items one request asks for; lists longer are read
// in pages.
const pageSize = 500

// all reads every item of path, a page at a time.
func (s *Session) all(ctx context.Context, path string, q url.Values) ([]metadata, error) {
	if q == nil {
		q = url.Values{}
	}
	var out []metadata
	for {
		q.Set("X-Plex-Container-Start", strconv.Itoa(len(out)))
		q.Set("X-Plex-Container-Size", strconv.Itoa(pageSize))
		c, err := s.get(ctx, path, q)
		if err != nil {
			return nil, err
		}
		mc := c.MediaContainer
		out = append(out, mc.Metadata...)
		if len(mc.Metadata) < pageSize || mc.TotalSize > 0 && len(out) >= mc.TotalSize {
			return out, nil
		}
	}
}

// Plex's item types, for /all?type=.
const (
	typeArtist = "8"
	typeAlbum  = "9"
	typeTrack  = "10"
)

func albumOf(m metadata) Album {
	return Album{Key: m.RatingKey, Title: m.Title, Artist: m.ParentTitle, Year: cmp.Or(m.Year, m.ParentYear),
		Thumb: m.Thumb, Songs: m.LeafCount, Added: time.Unix(m.AddedAt, 0)}
}

func artistOf(m metadata) Artist { return Artist{Key: m.RatingKey, Title: m.Title, Thumb: m.Thumb} }

func trackOf(m metadata) Track {
	t := Track{Key: m.RatingKey, Title: m.Title, AlbumArtist: m.GrandparentTitle, Artist: cmp.Or(m.OriginalTitle, m.GrandparentTitle),
		Album: m.ParentTitle, AlbumKey: m.ParentRatingKey, Number: m.Index, Disc: m.ParentIndex,
		Duration: time.Duration(m.Duration) * time.Millisecond, Thumb: cmp.Or(m.ParentThumb, m.Thumb)}
	for _, md := range m.Media {
		for _, p := range md.Part {
			if p.Key != "" {
				t.Part, t.Container, t.Size = p.Key, cmp.Or(p.Container, md.Container), p.Size
				return t
			}
		}
	}
	return t
}

func mapItems[T any](ms []metadata, kind string, f func(metadata) T) []T {
	out := make([]T, 0, len(ms))
	for _, m := range ms {
		if kind == "" || m.Type == kind {
			out = append(out, f(m))
		}
	}
	return out
}

// Albums lists every album of the music libraries, by album artist then
// title, as the Library sorts them.
func (s *Session) Albums(ctx context.Context, sections []Section) ([]Album, error) {
	var out []Album
	for _, sec := range sections {
		ms, err := s.all(ctx, "/library/sections/"+sec.Key+"/all", url.Values{"type": {typeAlbum}})
		if err != nil {
			return nil, err
		}
		out = append(out, mapItems(ms, "", albumOf)...)
	}
	slices.SortStableFunc(out, func(a, b Album) int {
		return cmp.Or(compareFold(a.Artist, b.Artist), compareFold(a.Title, b.Title), cmp.Compare(a.Year, b.Year))
	})
	return out, nil
}

// recentCount is how many of the newest albums Recently added lists.
const recentCount = 60

// Recent lists the albums added last, newest first.
func (s *Session) Recent(ctx context.Context, sections []Section) ([]Album, error) {
	var out []Album
	for _, sec := range sections {
		c, err := s.get(ctx, "/library/sections/"+sec.Key+"/all", url.Values{"type": {typeAlbum}, "sort": {"addedAt:desc"},
			"X-Plex-Container-Start": {"0"}, "X-Plex-Container-Size": {strconv.Itoa(recentCount)}})
		if err != nil {
			return nil, err
		}
		out = append(out, mapItems(c.MediaContainer.Metadata, "", albumOf)...)
	}
	slices.SortStableFunc(out, func(a, b Album) int { return b.Added.Compare(a.Added) })
	return out[:min(len(out), recentCount)], nil
}

// Artists lists the music libraries' album artists by name.
func (s *Session) Artists(ctx context.Context, sections []Section) ([]Artist, error) {
	var out []Artist
	for _, sec := range sections {
		ms, err := s.all(ctx, "/library/sections/"+sec.Key+"/all", url.Values{"type": {typeArtist}})
		if err != nil {
			return nil, err
		}
		out = append(out, mapItems(ms, "", artistOf)...)
	}
	slices.SortStableFunc(out, func(a, b Artist) int { return compareFold(a.Title, b.Title) })
	return out, nil
}

// ArtistAlbums lists an artist's albums, newest first.
func (s *Session) ArtistAlbums(ctx context.Context, artistKey string) ([]Album, error) {
	ms, err := s.all(ctx, "/library/metadata/"+url.PathEscape(artistKey)+"/children", nil)
	if err != nil {
		return nil, err
	}
	out := mapItems(ms, "album", albumOf)
	slices.SortStableFunc(out, func(a, b Album) int { return cmp.Compare(b.Year, a.Year) })
	return out, nil
}

// Tracks lists an album's songs, by disc and number.
func (s *Session) Tracks(ctx context.Context, albumKey string) ([]Track, error) {
	ms, err := s.all(ctx, "/library/metadata/"+url.PathEscape(albumKey)+"/children", nil)
	if err != nil {
		return nil, err
	}
	out := mapItems(ms, "track", trackOf)
	slices.SortStableFunc(out, func(a, b Track) int { return cmp.Or(cmp.Compare(a.Disc, b.Disc), cmp.Compare(a.Number, b.Number)) })
	return out, nil
}

// Playlists lists the music playlists.
func (s *Session) Playlists(ctx context.Context) ([]Playlist, error) {
	ms, err := s.all(ctx, "/playlists", url.Values{"playlistType": {"audio"}})
	if err != nil {
		return nil, err
	}
	out := mapItems(ms, "playlist", func(m metadata) Playlist {
		return Playlist{Key: m.RatingKey, Title: m.Title, Thumb: cmp.Or(m.Thumb, m.Composite), Songs: m.LeafCount,
			Duration: time.Duration(m.Duration) * time.Millisecond}
	})
	slices.SortStableFunc(out, func(a, b Playlist) int { return compareFold(a.Title, b.Title) })
	return out, nil
}

// PlaylistTracks lists a playlist's songs in its order.
func (s *Session) PlaylistTracks(ctx context.Context, key string) ([]Track, error) {
	ms, err := s.all(ctx, "/playlists/"+url.PathEscape(key)+"/items", nil)
	if err != nil {
		return nil, err
	}
	return mapItems(ms, "track", trackOf), nil
}

// Results are what a search found.
type Results struct {
	Tracks  []Track
	Albums  []Album
	Artists []Artist
}

// searchLimit is how many of each kind a search returns.
const searchLimit = 30

// Search looks for q among the songs, albums and artists of the music
// libraries.
func (s *Session) Search(ctx context.Context, q string, sections []Section) (Results, error) {
	var r Results
	for _, sec := range sections {
		c, err := s.get(ctx, "/hubs/search", url.Values{"query": {q}, "sectionId": {sec.Key}, "limit": {strconv.Itoa(searchLimit)}})
		if err != nil {
			return Results{}, err
		}
		for _, h := range c.MediaContainer.Hub {
			switch h.Type {
			case "track":
				r.Tracks = append(r.Tracks, mapItems(h.Metadata, "track", trackOf)...)
			case "album":
				r.Albums = append(r.Albums, mapItems(h.Metadata, "album", albumOf)...)
			case "artist":
				r.Artists = append(r.Artists, mapItems(h.Metadata, "artist", artistOf)...)
			}
		}
	}
	return r, nil
}

// FileURL is where t's file is fetched from, as it is on the server.
func (s *Session) FileURL(t Track) string {
	return s.Base + t.Part + "?download=1&X-Plex-Token=" + url.QueryEscape(s.Token)
}

// PictureURL is the server's picture at path, px square, or "" with none.
func (s *Session) PictureURL(path string, px int) string {
	if path == "" {
		return ""
	}
	n := strconv.Itoa(px)
	return s.Base + "/photo/:/transcode?" + url.Values{"url": {path}, "width": {n}, "height": {n}, "minSize": {"1"},
		"upscale": {"1"}, "X-Plex-Token": {s.Token}}.Encode()
}

func compareFold(a, b string) int {
	return strings.Compare(strings.ToLower(strings.TrimPrefix(a, "The ")), strings.ToLower(strings.TrimPrefix(b, "The ")))
}
