-- name: insert-artist
INSERT INTO artist (id, name)
VALUES (NULL, ?)
RETURNING id;

-- name: insert-track
INSERT INTO track (id, name, track_artist_id, album_id)
VALUES (NULL, ?, ?, ?)
RETURNING id;

-- name: insert-album
INSERT INTO album (id, name, album_artist_id)
VALUES (NULL, ?, ?)
RETURNING id;

-- name: add-track-to-album
UPDATE track
SET album_id = ?
WHERE id = ?;

-- name: list-artists
SELECT id, name
FROM artist
ORDER BY id;

-- name: list-tracks
SELECT id, name, track_artist_id, album_id
FROM track
ORDER BY id;

-- name: list-tracks-for-artist
SELECT id, name, track_artist_id,  album_id
FROM track
WHERE track_artist_id = ?
ORDER BY id;

-- name: list-albums
SELECT id, name, album_artist_id
FROM album
ORDER BY id;
