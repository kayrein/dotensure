package test

import (
	"database/sql"
	"os"
	"path"
	"testing"

	"github.com/kayrein/dotensure/pkg/dotensure"
	"github.com/qustavo/dotsql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func setupTestFixtures(t *testing.T) (*sql.DB, dotensure.DotSql, func()) {
	tmpDir, err := os.MkdirTemp("", "dotensure-test-*")
	require.NoError(t, err)
	db, err := sql.Open("sqlite", path.Join(tmpDir, "test.db"))
	require.NoError(t, err)

	dotFixtures, err := dotsql.LoadFromFile("fixtures.sql")
	if err != nil {
		require.NoError(t, err)
	}
	dotQueries, err := dotsql.LoadFromFile("queries.sql")
	if err != nil {
		require.NoError(t, err)
	}
	ensured := dotensure.NewDotEnsure(dotQueries, "")

	_, err = dotFixtures.Exec(db, "create-artist-table")
	require.NoError(t, err)
	_, err = dotFixtures.Exec(db, "create-track-table")
	require.NoError(t, err)
	_, err = dotFixtures.Exec(db, "create-album-table")
	require.NoError(t, err)

	return db, ensured, func() {
		err1 := db.Close()
		err2 := os.RemoveAll(tmpDir)
		require.NoError(t, err1)
		require.NoError(t, err2)
	}
}

type Track struct {
	ID       int64
	Name     string
	ArtistID int64
	AlbumID  *int64
}

func scanTracks(rows dotensure.Rows) ([]Track, error) {
	tracks := make([]Track, 0)
	for rows.Next() {
		var track Track
		err := rows.Scan(&track.ID, &track.Name, &track.ArtistID, &track.AlbumID)
		if err != nil {
			return nil, err
		}
		tracks = append(tracks, track)
	}
	return tracks, nil
}

type Artist struct {
	ID   int64
	Name string
}

func scanArtists(rows dotensure.Rows) ([]Artist, error) {
	artists := make([]Artist, 0)
	for rows.Next() {
		var artist Artist
		err := rows.Scan(&artist.ID, &artist.Name)
		if err != nil {
			return nil, err
		}
		artists = append(artists, artist)
	}
	return artists, nil
}

type Album struct {
	ID       int64
	Name     string
	ArtistID int64
}

func scanAlbums(rows dotensure.Rows) ([]Album, error) {
	albums := make([]Album, 0)
	for rows.Next() {
		var album Album
		err := rows.Scan(&album.ID, &album.Name, &album.ArtistID)
		if err != nil {
			return nil, err
		}
		albums = append(albums, album)
	}
	return albums, nil
}

func TestQueries(t *testing.T) {
	db, dots, closer := setupTestFixtures(t)
	defer closer()

	var lilyAllen, westEndGirl, ruminating int64

	t.Run("list_tracks_no_results", func(t *testing.T) {
		rows, err := dots.Query(db, "list-tracks")
		require.NoError(t, err)
		tracks, err := scanTracks(rows)
		assert.Empty(t, tracks)
	})

	t.Run("test_data", func(t *testing.T) {
		res, err := dots.Exec(db, "insert-artist", "Lily Allen")
		require.NoError(t, err)
		lilyAllen, err = res.LastInsertId()
		require.NoError(t, err)

		res, err = dots.Exec(db, "insert-album", "West End Girl", lilyAllen)
		require.NoError(t, err)
		westEndGirl, err = res.LastInsertId()
		require.NoError(t, err)

		res, err = dots.Exec(db, "insert-track", "Ruminating", lilyAllen, westEndGirl)
		require.NoError(t, err)
		ruminating, err = res.LastInsertId()
		require.NoError(t, err)
	})

	t.Run("first_aid_kit", func(t *testing.T) {
		res, err := dots.Exec(db, "insert-artist", "First Aid Kit")
		require.NoError(t, err)
		firstAidKit, err := res.LastInsertId()
		require.NoError(t, err)

		res, err = dots.Exec(db, "insert-track", "I Found a Way", firstAidKit, nil)
		require.NoError(t, err)
	})

	t.Run("add_track_to_album", func(t *testing.T) {
		res, err := dots.Exec(db, "insert-track", "Smile", lilyAllen, nil)
		require.NoError(t, err)
		trackId, err := res.LastInsertId()
		require.NoError(t, err)

		res, err = dots.Exec(db, "insert-album", "Alright, Still", lilyAllen, nil)
		require.NoError(t, err)
		alrightAlbumId, err := res.LastInsertId()
		require.NoError(t, err)

		res, err = dots.Exec(db, "add-track-to-album", alrightAlbumId, trackId)
		require.NoError(t, err)
	})

	t.Run("lists", func(t *testing.T) {
		rows, err := dots.Query(db, "list-artists")
		require.NoError(t, err)
		artists, err := scanArtists(rows)
		require.NoError(t, err)
		if assert.Len(t, artists, 2) {
			assert.Equal(t, lilyAllen, artists[0].ID)
			assert.Equal(t, "Lily Allen", artists[0].Name)
			assert.Equal(t, "First Aid Kit", artists[1].Name)
		}

		rows, err = dots.Query(db, "list-albums")
		require.NoError(t, err)
		albums, err := scanAlbums(rows)
		require.NoError(t, err)
		if assert.Len(t, albums, 2) {
			assert.Equal(t, "West End Girl", albums[0].Name)
			assert.Equal(t, "Alright, Still", albums[1].Name)
		}
	})

	t.Run("list_tracks", func(t *testing.T) {
		rows, err := dots.Query(db, "list-tracks")
		require.NoError(t, err)
		tracks, err := scanTracks(rows)
		require.NoError(t, err)
		if assert.Len(t, tracks, 3) {
			assert.Equal(t, ruminating, tracks[0].ID)
			assert.Equal(t, "Ruminating", tracks[0].Name)
			assert.Equal(t, lilyAllen, tracks[0].ArtistID)
			if assert.NotNil(t, tracks[0].AlbumID) {
				assert.Equal(t, westEndGirl, *tracks[0].AlbumID)
			}

			assert.Equal(t, "I Found a Way", tracks[1].Name)
			assert.Equal(t, "Smile", tracks[2].Name)
		}

		rows, err = dots.Query(db, "list-tracks-for-artist", lilyAllen)
		require.NoError(t, err)
		tracks, err = scanTracks(rows)
		require.NoError(t, err)
		if assert.Len(t, tracks, 2) {
			assert.Equal(t, "Ruminating", tracks[0].Name)
			assert.Equal(t, "Smile", tracks[1].Name)
		}
	})
}
