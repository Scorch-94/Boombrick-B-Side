package devicesync

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func call(t *testing.T, method, url, token string, in any, out any) int {
	t.Helper()
	var body io.Reader
	switch v := in.(type) {
	case nil:
	case []byte:
		body = bytes.NewReader(v)
	default:
		b, _ := json.Marshal(v)
		body = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, body)
	if token != "" {
		req.Header.Set("X-BSide-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if out != nil && resp.StatusCode == 200 {
		if p, ok := out.(*[]byte); ok {
			*p = b
		} else if err := json.Unmarshal(b, out); err != nil {
			t.Fatalf("%s %s: %v: %s", method, url, err, b)
		}
	}
	return resp.StatusCode
}

func TestServer(t *testing.T) {
	dir := t.TempDir()
	music := filepath.Join(dir, "Music")
	data := filepath.Join(dir, "data")
	os.MkdirAll(filepath.Join(music, "Artist", "Album"), 0o755)
	os.MkdirAll(filepath.Join(music, "Playlists"), 0o755)
	os.MkdirAll(filepath.Join(music, ".hidden"), 0o755)
	os.MkdirAll(data, 0o755)
	os.WriteFile(filepath.Join(music, "Artist", "Album", "01 One.flac"), []byte("one"), 0o644)
	os.WriteFile(filepath.Join(music, "Artist", "Album", "02 Two.mp3"), []byte("two"), 0o644)
	os.WriteFile(filepath.Join(music, ".hidden", "x.mp3"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(music, "Playlists", "Mix.m3u"), []byte("#EXTM3U\n"), 0o644)
	db, err := sql.Open("sqlite3", filepath.Join(data, "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		`CREATE TABLE plays (song TEXT PRIMARY KEY, path TEXT NOT NULL, spotify TEXT NOT NULL, title TEXT NOT NULL, artist TEXT NOT NULL, album TEXT NOT NULL, cover TEXT NOT NULL, duration INTEGER NOT NULL, count INTEGER NOT NULL, last INTEGER NOT NULL) WITHOUT ROWID`,
		`CREATE TABLE listening (day TEXT PRIMARY KEY, ms INTEGER NOT NULL) WITHOUT ROWID`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	one := music + "/Artist/Album/01 One.flac"
	db.Exec(`INSERT INTO plays VALUES (?, ?, '', 'One', 'Artist', 'Album', '', 1000, 3, 100)`, one, one)
	db.Exec(`INSERT INTO plays VALUES ('spotify:abc', '', 'abc', 'S', 'A', 'B', '', 1000, 2, 50)`)
	db.Exec(`INSERT INTO listening VALUES ('2026-12-10', 60000)`)

	changed := 0
	s, err := Start(Config{DB: db, Music: music, Data: data, Name: "Brick", Kind: "brick", Changed: func() { changed++ }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	base := "http://127.0.0.1:47124"

	// Discovery.
	u, _ := net.ListenUDP("udp4", nil)
	u.WriteToUDP([]byte("BSIDE?"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: DiscoverPort})
	u.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 512)
	n, _, err := u.ReadFromUDP(buf)
	if err != nil {
		t.Fatal("no answer:", err)
	}
	var hi map[string]any
	json.Unmarshal(buf[:n], &hi)
	if hi["kind"] != "brick" || hi["port"] != float64(Port) {
		t.Fatalf("answer %s", buf[:n])
	}
	u.Close()

	// Pairing.
	if c := call(t, "GET", base+"/state", "nope", nil, nil); c != 401 {
		t.Fatalf("unpaired state: %d", c)
	}
	if c := call(t, "POST", base+"/pair", "", map[string]string{"code": "x", "pc": "Desk"}, nil); c != 403 {
		t.Fatalf("wrong code: %d", c)
	}
	var pr struct{ Token, ID string }
	if c := call(t, "POST", base+"/pair", "", map[string]string{"code": s.Status().Code, "pc": "Desk"}, &pr); c != 200 || pr.Token == "" || pr.ID == "" {
		t.Fatalf("pair: %d %+v", c, pr)
	}
	tok := pr.Token
	if b, _ := os.ReadFile(filepath.Join(data, "bside-device.json")); !bytes.Contains(b, []byte(pr.ID)) {
		t.Fatal("id not kept")
	}

	// State.
	var st state
	call(t, "GET", base+"/state", tok, nil, &st)
	if !s.Status().Busy {
		t.Fatal("not busy during a sync")
	}
	keys := map[string]int64{}
	for _, p := range st.Plays {
		keys[p.Key] = p.Count
	}
	if keys["f:artist/album/01 one.flac"] != 3 || keys["s:abc"] != 2 || st.Days["2026-12-10"] != 60000 {
		t.Fatalf("state %+v", st)
	}
	if len(st.Songs) != 2 || st.Lists["Mix.m3u"] == "" {
		t.Fatalf("songs/lists %+v %+v", st.Songs, st.Lists)
	}

	// Apply.
	ap := applyReq{
		Plays: []play{
			{Key: "f:artist/album/01 one.flac", Count: 2, Last: 500},
			{Key: "f:artist/album/02 two.mp3", Count: 1, Last: 400, Path: "Artist/Album/02 Two.mp3", Title: "Two"},
			{Key: "f:not/here.mp3", Count: 1, Last: 400, Path: "not/here.mp3"},
			{Key: "f:evil", Count: 1, Last: 400, Path: "../x.mp3"},
			{Key: "s:def", Count: 4, Last: 300, Spotify: "def", Title: "D"},
		},
		Days: map[string]int64{"2026-12-10": 1000, "2026-12-11": 5000},
	}
	if c := call(t, "POST", base+"/apply", tok, ap, nil); c != 200 {
		t.Fatalf("apply %d", c)
	}
	call(t, "POST", base+"/progress", tok, map[string]any{"stage": "Copying new songs to the PC", "done": 2, "total": 5}, nil)
	if st := s.Status(); st.Stage != "Copying new songs to the PC" || st.Done != 2 || st.Total != 5 || len(st.Feed) < 1 || st.Feed[0] != "7 plays from the PC" {
		t.Fatalf("progress %+v", st)
	}
	var cnt, last int64
	db.QueryRow(`SELECT count, last FROM plays WHERE song = ?`, one).Scan(&cnt, &last)
	if cnt != 5 || last != 500 {
		t.Fatalf("one: %d %d", cnt, last)
	}
	db.QueryRow(`SELECT count FROM plays WHERE song = ?`, music+"/Artist/Album/02 Two.mp3").Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("two: %d", cnt)
	}
	db.QueryRow(`SELECT count FROM plays WHERE song = 'spotify:def'`).Scan(&cnt)
	if cnt != 4 {
		t.Fatalf("def: %d", cnt)
	}
	var rows int
	db.QueryRow(`SELECT COUNT(*) FROM plays`).Scan(&rows)
	if rows != 4 {
		t.Fatalf("rows %d", rows)
	}
	db.QueryRow(`SELECT ms FROM listening WHERE day = '2026-12-10'`).Scan(&cnt)
	if cnt != 61000 {
		t.Fatalf("day %d", cnt)
	}

	// Playlists.
	if c := call(t, "PUT", base+"/list?name=New.m3u", tok, []byte("#EXTM3U\na.mp3\n"), nil); c != 200 {
		t.Fatalf("put %d", c)
	}
	var got []byte
	call(t, "GET", base+"/list?name=New.m3u", tok, nil, &got)
	if string(got) != "#EXTM3U\na.mp3\n" {
		t.Fatalf("get %q", got)
	}
	if c := call(t, "PUT", base+"/list?name=../x.m3u", tok, []byte("x"), nil); c != 400 {
		t.Fatalf("bad name %d", c)
	}
	call(t, "DELETE", base+"/list?name=Mix.m3u", tok, nil, nil)
	if _, err := os.Stat(filepath.Join(music, "Playlists", "Mix.m3u")); !os.IsNotExist(err) {
		t.Fatal("not deleted")
	}

	// Files.
	call(t, "GET", base+"/file?p="+"Artist/Album/02%20Two.mp3", tok, nil, &got)
	if string(got) != "two" {
		t.Fatalf("file %q", got)
	}
	if c := call(t, "GET", base+"/file?p=../data/b.db", tok, nil, nil); c != 400 {
		t.Fatalf("escape %d", c)
	}

	// Deleting a song the PC deleted, with its .lrc and emptied folder.
	os.MkdirAll(filepath.Join(music, "Gone", "Album"), 0o755)
	os.WriteFile(filepath.Join(music, "Gone", "Album", "x.opus"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(music, "Gone", "Album", "x.lrc"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(music, "Gone", "Album", "cover.jpg"), []byte("x"), 0o644)
	if c := call(t, "DELETE", base+"/file?p=Gone/Album/x.opus", tok, nil, nil); c != 200 {
		t.Fatalf("delete %d", c)
	}
	if _, err := os.Stat(filepath.Join(music, "Gone")); !os.IsNotExist(err) {
		t.Fatal("folder left")
	}
	if c := call(t, "DELETE", base+"/file?p=../data/b.db", tok, nil, nil); c != 400 {
		t.Fatalf("delete escape %d", c)
	}
	if c := call(t, "DELETE", base+"/file?p=Playlists/New.m3u", tok, nil, nil); c != 400 {
		t.Fatalf("delete non-song %d", c)
	}
	changed = 0

	// Done.
	call(t, "POST", base+"/done", tok, report{PlaysToDevice: 7, ListsToDevice: []string{"New.m3u"}}, nil)
	if st := s.Status(); st.Busy || st.Last != "7 plays from the PC · 1 playlist from the PC" || changed != 1 || st.PC != "Desk" {
		t.Fatalf("done %+v %d", st, changed)
	}

	// Pairing again from the same PC drops the old token.
	var pr2 struct{ Token string }
	call(t, "POST", base+"/pair", "", map[string]string{"code": s.Status().Code, "pc": "Desk"}, &pr2)
	if c := call(t, "GET", base+"/state", tok, nil, nil); c != 401 {
		t.Fatalf("old token still works: %d", c)
	}
}
