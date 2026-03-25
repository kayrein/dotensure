-- name: create-artist-table
CREATE TABLE artist (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL
);

-- name: create-track-table
CREATE TABLE track (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    track_artist_id INTEGER NOT NULL,
    album_id INTEGER,
    FOREIGN KEY (track_artist_id) REFERENCES artist(id)
);

-- name: create-album-table
CREATE TABLE album (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    album_artist_id INTEGER NOT NULL,
    FOREIGN KEY (album_artist_id) REFERENCES artist(id)
);
