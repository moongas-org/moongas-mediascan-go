package main

import (
	"bytes"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moongas-org/moongas-mediascan-go/internal/shared/types/media_file"
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/types/track"
	"github.com/moongas-org/moongas-mediascan-go/internal/shared/utils"
)

func TestMediaFileTableOperations(t *testing.T) {
	db := newTestDB(t)
	createTableMediaFile(db)

	size := int64(12345)
	format := "MP3"
	duration := 210.5
	if err := insertMediaFile(db, "/music/Artist/Album/song.mp3", "/music/Artist/Album", "/music/Artist",
		"Song", "Artist", "Album Artist", "Album", "Rock", 2026, &size, &format, &duration,
		sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}); err != nil {
		t.Fatal(err)
	}

	var id, year int
	var path, albumPath, artistPath, title, artist, albumArtist, album, genre string
	var gotSize sql.NullInt64
	var gotFormat sql.NullString
	var gotDuration sql.NullFloat64
	if err := db.QueryRow("SELECT id, path, albumpath, artistpath, title, artist, albumartist, album, genre, year, size, format, duration FROM mediafile").
		Scan(&id, &path, &albumPath, &artistPath, &title, &artist, &albumArtist, &album, &genre, &year, &gotSize, &gotFormat, &gotDuration); err != nil {
		t.Fatal(err)
	}
	if id != 1 || path != "/music/Artist/Album/song.mp3" || albumPath != "/music/Artist/Album" ||
		artistPath != "/music/Artist" || title != "Song" || artist != "Artist" ||
		albumArtist != "Album Artist" || album != "Album" || genre != "Rock" || year != 2026 ||
		!gotSize.Valid || gotSize.Int64 != size || !gotFormat.Valid || gotFormat.String != format ||
		!gotDuration.Valid || gotDuration.Float64 != duration {
		t.Fatal("mediafile row differs from inserted data")
	}

	for _, index := range []string{"idx_artistpath", "idx_albumpath"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = ?", index).
			Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("missing mediafile index %s", index)
		}
	}

	displayMediaFiles(db)
}

func TestInsertMediaFilesUsesActualRowIDs(t *testing.T) {
	db := newTestDB(t)
	createTableArtist(db)
	if err := createTableAlbum(db); err != nil {
		t.Fatal(err)
	}
	if err := createTableTrack(db); err != nil {
		t.Fatal(err)
	}
	createTableMediaFile(db)
	for _, statement := range []string{
		`INSERT INTO artist(id, path) VALUES (7, '/music/Artist')`,
		`INSERT INTO album(id, path, artistid) VALUES (19, '/music/Artist/Album', 7)`,
		`INSERT INTO track(id, path) VALUES (31, '/music/Artist/Album/unrelated.yml')`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	tracks := []track.Track{{
		Path: "/music/Artist/Album/song.yml",
		TrackYamlFile: track.TrackYamlFile{
			MediaFileData: []media_file.MediaFileData{
				{Path: utils.Pointer("./audio.mp3")},
				{},
			},
		},
	}}
	if err := insertTracks(db, tracks, nil); err != nil {
		t.Fatal(err)
	}
	files := []media_file.MediaFileData{{
		Path:  utils.Pointer("/music/Artist/Album/audio.mp3"),
		Title: utils.Pointer("Song"), Artist: utils.Pointer("Artist"),
		AlbumArtist: utils.Pointer("Artist"), Album: utils.Pointer("Album"),
		Genre: utils.Pointer("Rock"), Year: utils.Pointer(2001),
		Size: utils.Pointer(int64(12345)), Format: utils.Pointer("MP3"), Duration: utils.Pointer(210.5),
	}}
	if err := insertMediaFiles(db, files, tracks); err != nil {
		t.Fatal(err)
	}
	var artistID, albumID, trackID int
	if err := db.QueryRow("SELECT artistid, albumid, trackid FROM mediafile").
		Scan(&artistID, &albumID, &trackID); err != nil {
		t.Fatal(err)
	}
	if artistID != 7 || albumID != 19 || trackID != 32 {
		t.Fatalf("incorrect IDs: %d %d %d", artistID, albumID, trackID)
	}
	var size sql.NullInt64
	var format sql.NullString
	var duration sql.NullFloat64
	if err := db.QueryRow("SELECT size, format, duration FROM mediafile").Scan(&size, &format, &duration); err != nil {
		t.Fatal(err)
	}
	if !size.Valid || size.Int64 != 12345 || !format.Valid || format.String != "MP3" ||
		!duration.Valid || duration.Float64 != 210.5 {
		t.Fatalf("mediafile technical metadata differs from inserted data: %v %v %v", size, format, duration)
	}
	if err := db.QueryRow("SELECT artistid, albumid FROM track WHERE id = 32").Scan(&artistID, &albumID); err != nil {
		t.Fatal(err)
	}
	if artistID != 7 || albumID != 19 {
		t.Fatalf("incorrect track parents: %d %d", artistID, albumID)
	}
	displayMediaFiles(db)
}

func TestInsertMediaFilesRejectsConflictingTracks(t *testing.T) {
	dir := t.TempDir()
	tracks := []track.Track{
		{Path: filepath.Join(dir, "first.yml"), TrackYamlFile: track.TrackYamlFile{
			MediaFileData: []media_file.MediaFileData{{Path: utils.Pointer("song.mp3")}},
		}},
		{Path: filepath.Join(dir, "second.yml"), TrackYamlFile: track.TrackYamlFile{
			MediaFileData: []media_file.MediaFileData{{Path: utils.Pointer(filepath.Join(dir, "song.mp3"))}},
		}},
	}
	err := insertMediaFiles(newTestDB(t), nil, tracks)
	if err == nil || !strings.Contains(err.Error(), "claimed by both") {
		t.Fatalf("expected conflicting track paths error, got %v", err)
	}
}

func TestInsertMediaFilesMissingPath(t *testing.T) {
	for _, path := range []*string{nil, utils.Pointer("")} {
		err := insertMediaFiles(newTestDB(t), []media_file.MediaFileData{{Path: path}}, nil)
		if err == nil || !strings.Contains(err.Error(), "missing a path") {
			t.Fatalf("expected missing path error, got %v", err)
		}
	}
}

func TestInsertMediaFilesFilenameFallback(t *testing.T) {
	db := newTestDB(t)
	for _, create := range []func(*sql.DB) error{createTableArtist, createTableAlbum, createTableTrack, createTableMediaFile} {
		if err := create(db); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(t.TempDir(), "Artist", "Album")
	tracks := []track.Track{
		{Path: filepath.Join(dir, "song.yml"), TrackYamlFile: track.TrackYamlFile{
			MediaFileData: []media_file.MediaFileData{{}},
		}},
		{Path: filepath.Join(dir, "other.yml"), TrackYamlFile: track.TrackYamlFile{
			MediaFileData: []media_file.MediaFileData{{Path: utils.Pointer("song.flac")}},
		}},
	}
	if err := insertTracks(db, tracks, nil); err != nil {
		t.Fatal(err)
	}
	var files []media_file.MediaFileData
	for _, name := range []string{"song.mp3", "song.ogg", "song.flac", "missing.mp3"} {
		files = append(files, media_file.MediaFileData{
			Path:  utils.Pointer(filepath.Join(dir, name)),
			Title: utils.Pointer(""), Artist: utils.Pointer(""), AlbumArtist: utils.Pointer(""),
			Album: utils.Pointer(""), Genre: utils.Pointer(""), Year: utils.Pointer(0),
		})
	}
	files = append(files, media_file.MediaFileData{
		Path:  utils.Pointer(filepath.Join(dir, "subdirectory", "song.mp3")),
		Title: utils.Pointer(""), Artist: utils.Pointer(""), AlbumArtist: utils.Pointer(""),
		Album: utils.Pointer(""), Genre: utils.Pointer(""), Year: utils.Pointer(0),
	})
	var logs bytes.Buffer
	captureSlog(t, &logs)
	if err := insertMediaFiles(db, files, tracks); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ file, track string }{
		{"song.mp3", "song.yml"}, {"song.ogg", "song.yml"},
		{"song.flac", "other.yml"}, {"missing.mp3", ""},
		{filepath.Join("subdirectory", "song.mp3"), ""},
	} {
		var trackPath sql.NullString
		err := db.QueryRow(`SELECT t.path FROM mediafile m LEFT JOIN track t ON t.id = m.trackid WHERE m.path = ?`,
			filepath.Join(dir, tc.file)).Scan(&trackPath)
		if err != nil {
			t.Fatal(err)
		}
		if tc.track == "" {
			if trackPath.Valid {
				t.Errorf("%s unexpectedly matched %q", tc.file, trackPath.String)
			}
		} else if !trackPath.Valid || trackPath.String != filepath.Join(dir, tc.track) {
			t.Errorf("%s matched %v, want %s", tc.file, trackPath, tc.track)
		}
	}
	if !strings.Contains(logs.String(), "No track YAML matches media file path or filename") {
		t.Errorf("missing warning for unlinked media file: %s", logs.String())
	}
}
