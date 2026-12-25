package crud

import (
	"openfm/src/core"
)

// The catalog (artists, albums, tracks) is shared by all users. Names are
// compared case-insensitively; the first spelling wins.

func UpsertArtist(q core.Querier, name string, mbid string) (int, error) {
	var id int
	err := q.QueryRow(`select id from artist where lower(name)=lower($1)`, name).Scan(&id)
	if err == nil {
		if mbid != "" {
			_, err = q.Exec(`update artist set mbid=$2 where id=$1 and mbid is null`, id, mbid)
		}
		return id, err
	}
	if err != ErrNotFound {
		return 0, err
	}

	err = q.QueryRow(
		`insert into artist (name, mbid) values ($1, $2)
		 on conflict ((lower(name))) do update set name=artist.name
		 returning id`,
		name, nullableString(mbid),
	).Scan(&id)
	return id, err
}

func UpsertAlbum(q core.Querier, artistId int, title string, mbid string, imageUrl string) (int, error) {
	var id int
	var currentImage *string
	err := q.QueryRow(`select id, image_url from album where artist_id=$1 and lower(title)=lower($2)`, artistId, title).Scan(&id, &currentImage)
	if err == nil {
		if (imageUrl != "" && (currentImage == nil || *currentImage == "")) || mbid != "" {
			_, err = q.Exec(
				`update album set image_url=coalesce(nullif(image_url, ''), $2), mbid=coalesce(mbid, $3) where id=$1`,
				id, nullableString(imageUrl), nullableString(mbid),
			)
		}
		return id, err
	}
	if err != ErrNotFound {
		return 0, err
	}

	err = q.QueryRow(
		`insert into album (artist_id, title, mbid, image_url) values ($1, $2, $3, $4)
		 on conflict (artist_id, lower(title)) do update set title=album.title
		 returning id`,
		artistId, title, nullableString(mbid), nullableString(imageUrl),
	).Scan(&id)
	return id, err
}

func UpsertTrack(q core.Querier, artistId int, title string, mbid string, duration int) (int, error) {
	var id int
	var currentDuration *int
	err := q.QueryRow(`select id, duration from track where artist_id=$1 and lower(title)=lower($2)`, artistId, title).Scan(&id, &currentDuration)
	if err == nil {
		if (duration > 0 && (currentDuration == nil || *currentDuration != duration)) || mbid != "" {
			_, err = q.Exec(
				`update track set duration=coalesce($2, duration), mbid=coalesce(mbid, $3) where id=$1`,
				id, nullableInt(duration), nullableString(mbid),
			)
		}
		return id, err
	}
	if err != ErrNotFound {
		return 0, err
	}

	err = q.QueryRow(
		`insert into track (artist_id, title, mbid, duration) values ($1, $2, $3, $4)
		 on conflict (artist_id, lower(title)) do update set title=track.title
		 returning id`,
		artistId, title, nullableString(mbid), nullableInt(duration),
	).Scan(&id)
	return id, err
}
