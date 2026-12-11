package devicesync

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBooks(t *testing.T) {
	dir := t.TempDir()
	books := filepath.Join(dir, "Audiobooks")
	os.MkdirAll(filepath.Join(books, "Dune"), 0o755)
	os.MkdirAll(filepath.Join(books, "Emma"), 0o755)
	db, err := sql.Open("sqlite3", filepath.Join(dir, "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.Exec(`CREATE TABLE plays (song TEXT PRIMARY KEY, path TEXT NOT NULL, spotify TEXT NOT NULL)`)
	db.Exec(`CREATE TABLE listening (day TEXT PRIMARY KEY, ms INTEGER NOT NULL)`)
	db.Exec(`CREATE TABLE audiobooks (book TEXT PRIMARY KEY, part TEXT NOT NULL, position INTEGER NOT NULL, finished INTEGER NOT NULL, updated INTEGER NOT NULL) WITHOUT ROWID`)
	db.Exec(`INSERT INTO audiobooks VALUES (?, ?, 5000, 0, 100)`, books+"/Dune", books+"/Dune/01.mp3")
	db.Exec(`INSERT INTO audiobooks VALUES (?, ?, 9000, 0, 900)`, books+"/Emma", books+"/Emma/02.mp3")
	db.Exec(`INSERT INTO audiobooks VALUES ('/elsewhere/X', '/elsewhere/X/1.mp3', 1, 0, 1)`)
	s := &Server{cfg: Config{DB: db, Music: filepath.Join(dir, "Music"), Books: books}}

	got, _ := s.books()
	if len(got) != 2 || got["dune"].Part != "Dune/01.mp3" || got["emma"].Ms != 9000 {
		t.Fatalf("books %+v", got)
	}

	in := applyReq{Books: map[string]book{
		"dune":    {Book: "DUNE", Part: "Dune/03.mp3", Ms: 61000, Upd: 200},  // newer: kept, in the row's own case
		"emma":    {Book: "Emma", Part: "Emma/01.mp3", Ms: 1, Upd: 800},      // older: left
		"gone":    {Book: "Gone", Part: "Gone/1.mp3", Ms: 1, Upd: 999},       // not on the Brick
		"../evil": {Book: "../evil", Part: "../evil/1.mp3", Ms: 1, Upd: 999}, // outside
	}}
	b, _ := json.Marshal(in)
	w := httptest.NewRecorder()
	s.apply(w, httptest.NewRequest("POST", "/apply", bytes.NewReader(b)))
	if w.Code != 200 {
		t.Fatalf("apply %d %s", w.Code, w.Body)
	}
	got, _ = s.books()
	if len(got) != 2 || got["dune"].Part != "Dune/03.mp3" || got["dune"].Ms != 61000 || got["dune"].Book != "Dune" || got["emma"].Ms != 9000 {
		t.Fatalf("after %+v", got)
	}
	if st := s.Status(); len(st.Feed) != 1 || st.Feed[0] != "Audiobook place from the PC: Dune · 1:01 into 03" {
		t.Fatalf("feed %q", st.Feed)
	}
}
