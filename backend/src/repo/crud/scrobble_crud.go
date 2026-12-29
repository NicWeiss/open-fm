package crud

import (
	"database/sql"
	"time"

	"openfm/src/core"
	"openfm/src/repo/models"
)

// CreateScrobble stores a play; false means it is already stored.
func CreateScrobble(q core.Querier, userId int, trackId int, albumId *int, playedAt time.Time, duration int, source string) (bool, error) {
	var id int64
	err := q.QueryRow(
		`insert into scrobble (user_id, track_id, album_id, played_at, duration, source)
		 values ($1, $2, $3, $4, $5, $6)
		 on conflict do nothing
		 returning id`,
		userId, trackId, albumId, playedAt.UTC(), nullableInt(duration), source,
	).Scan(&id)

	if err == sql.ErrNoRows {
		return false, nil
	}

	return err == nil, err
}

func DeleteScrobble(q core.Querier, id int64, userId int) (bool, error) {
	result, err := q.Exec(`delete from scrobble where id=$1 and user_id=$2`, id, userId)
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	return affected > 0, err
}

func SetNowPlaying(q core.Querier, userId int, trackId int, albumId *int, startedAt time.Time, expireAt time.Time) error {
	_, err := q.Exec(
		`insert into now_playing (user_id, track_id, album_id, started_at, expire_at) values ($1, $2, $3, $4, $5)
		 on conflict (user_id) do update set track_id=excluded.track_id, album_id=excluded.album_id,
		     started_at=excluded.started_at, expire_at=excluded.expire_at`,
		userId, trackId, albumId, startedAt.UTC(), expireAt.UTC(),
	)
	return err
}

// ClearNowPlaying removes the "now playing" mark when this track is scrobbled.
func ClearNowPlaying(q core.Querier, userId int, trackId int) error {
	_, err := q.Exec(`delete from now_playing where user_id=$1 and track_id=$2`, userId, trackId)
	return err
}

func GetNowPlaying(q core.Querier, userId int, now time.Time) (*models.Play, error) {
	var p models.Play
	err := q.QueryRow(
		`select t.id, t.title, a.id, a.name, al.id, coalesce(al.title, ''), coalesce(al.image_url, ''), lt.user_id is not null
		 from now_playing n
		 join track t on t.id = n.track_id
		 join artist a on a.id = t.artist_id
		 left join album al on al.id = n.album_id
		 left join loved_track lt on lt.user_id = n.user_id and lt.track_id = n.track_id
		 where n.user_id=$1 and n.expire_at > $2`,
		userId, now.UTC(),
	).Scan(&p.TrackId, &p.Track, &p.ArtistId, &p.Artist, &p.AlbumId, &p.Album, &p.ImageUrl, &p.Loved)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	p.NowPlaying = true
	return &p, nil
}

func SetLoved(q core.Querier, userId int, trackId int, loved bool) error {
	if loved {
		_, err := q.Exec(`insert into loved_track (user_id, track_id) values ($1, $2) on conflict do nothing`, userId, trackId)
		return err
	}

	_, err := q.Exec(`delete from loved_track where user_id=$1 and track_id=$2`, userId, trackId)
	return err
}

// SetLovedAt restores a like with its original time; false - it was already there.
func SetLovedAt(q core.Querier, userId int, trackId int, at time.Time) (bool, error) {
	result, err := q.Exec(
		`insert into loved_track (user_id, track_id, created_at) values ($1, $2, $3) on conflict do nothing`,
		userId, trackId, at.UTC(),
	)
	if err != nil {
		return false, err
	}

	affected, err := result.RowsAffected()
	return affected > 0, err
}

func ClearNowPlayingExpired(q core.Querier, now time.Time) error {
	_, err := q.Exec(`delete from now_playing where expire_at < $1`, now.UTC())
	return err
}

// FirstScrobbleTime is the time of the earliest play of the user (nil - none).
func FirstScrobbleTime(q core.Querier, userId int) (*time.Time, error) {
	var first *time.Time
	err := q.QueryRow(`select min(played_at) from scrobble where user_id=$1`, userId).Scan(&first)
	return first, err
}

// LastScrobbleTime is the time of the latest play of the user (nil - none).
func LastScrobbleTime(q core.Querier, userId int) (*time.Time, error) {
	var last *time.Time
	err := q.QueryRow(`select max(played_at) from scrobble where user_id=$1`, userId).Scan(&last)
	return last, err
}
