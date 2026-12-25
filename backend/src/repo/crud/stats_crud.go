package crud

import (
	"fmt"
	"time"

	"github.com/lib/pq"

	"openfm/src/core"
	"openfm/src/repo/models"
)

const playColumns = `s.id, s.played_at, t.id, t.title, a.id, a.name, al.id, coalesce(al.title, ''), coalesce(al.image_url, ''), lt.user_id is not null`

const playJoins = `
	join track t on t.id = s.track_id
	join artist a on a.id = t.artist_id
	left join album al on al.id = s.album_id
	left join loved_track lt on lt.user_id = s.user_id and lt.track_id = s.track_id`

func scanPlay(row scanner) (models.Play, error) {
	var p models.Play
	var playedAt time.Time
	err := row.Scan(&p.Id, &playedAt, &p.TrackId, &p.Track, &p.ArtistId, &p.Artist, &p.AlbumId, &p.Album, &p.ImageUrl, &p.Loved)
	p.PlayedAt = &playedAt
	return p, err
}

// GetPlays returns the history of the user from the newest. from/to limit
// the period when they are not zero.
func GetPlays(q core.Querier, userId int, from time.Time, to time.Time, limit int, offset int) ([]models.Play, int, error) {
	where, args := periodFilter(userId, from, to)

	var total int
	if err := q.QueryRow(`select count(*) from scrobble s where `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, limit, offset)
	rows, err := q.Query(
		fmt.Sprintf(`select %s from scrobble s %s where %s order by s.played_at desc, s.id desc limit $%d offset $%d`,
			playColumns, playJoins, where, len(args)-1, len(args)),
		args...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	plays := make([]models.Play, 0)
	for rows.Next() {
		play, err := scanPlay(rows)
		if err != nil {
			return nil, 0, err
		}
		plays = append(plays, play)
	}

	return plays, total, rows.Err()
}

func periodFilter(userId int, from time.Time, to time.Time) (string, []any) {
	where := `s.user_id=$1`
	args := []any{userId}

	if !from.IsZero() {
		args = append(args, from.UTC())
		where += fmt.Sprintf(` and s.played_at >= $%d`, len(args))
	}
	if !to.IsZero() {
		args = append(args, to.UTC())
		where += fmt.Sprintf(` and s.played_at < $%d`, len(args))
	}

	return where, args
}

// GetTop counts the plays of the period grouped by kind (artists, albums or
// tracks), the second result is the number of all items of the top.
func GetTop(q core.Querier, kind string, userId int, from time.Time, to time.Time, limit int, offset int) ([]models.TopItem, int, error) {
	where, args := periodFilter(userId, from, to)

	var query string
	switch kind {
	case "artists":
		query = `select a.id, a.name, 0, '', coalesce(max(al.image_url), ''), count(*) as plays, count(*) over ()
			from scrobble s
			join track t on t.id = s.track_id
			join artist a on a.id = t.artist_id
			left join album al on al.id = s.album_id
			where ` + where + `
			group by a.id`
	case "albums":
		query = `select al.id, al.title, a.id, a.name, coalesce(al.image_url, ''), count(*) as plays, count(*) over ()
			from scrobble s
			join album al on al.id = s.album_id
			join artist a on a.id = al.artist_id
			where ` + where + `
			group by al.id, a.id`
	case "tracks":
		query = `select t.id, t.title, a.id, a.name, coalesce(max(al.image_url), ''), count(*) as plays, count(*) over ()
			from scrobble s
			join track t on t.id = s.track_id
			join artist a on a.id = t.artist_id
			left join album al on al.id = s.album_id
			where ` + where + `
			group by t.id, a.id`
	default:
		return nil, 0, fmt.Errorf("unknown top kind %q", kind)
	}

	rows, err := q.Query(
		query+fmt.Sprintf(` order by plays desc, max(s.played_at) desc limit $%d offset $%d`, len(args)+1, len(args)+2),
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.TopItem, 0)
	total := 0
	for rows.Next() {
		var item models.TopItem
		if err := rows.Scan(&item.Id, &item.Name, &item.ArtistId, &item.Artist, &item.ImageUrl, &item.Count, &total); err != nil {
			return nil, 0, err
		}
		item.Rank = offset + len(items) + 1
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if len(items) == 0 && offset > 0 {
		// the window function gives no total for a page after the end
		if err := q.QueryRow(`select count(*) from (`+query+`) x`, args...).Scan(&total); err != nil {
			return nil, 0, err
		}
	}

	return items, total, nil
}

type Overview struct {
	Scrobbles int        `json:"scrobbles"`
	Artists   int        `json:"artists"`
	Albums    int        `json:"albums"`
	Tracks    int        `json:"tracks"`
	Loved     int        `json:"loved"`
	FirstAt   *time.Time `json:"first_at"`
}

func GetOverview(q core.Querier, userId int) (Overview, error) {
	var o Overview
	err := q.QueryRow(
		`select count(*), count(distinct t.artist_id), count(distinct s.album_id), count(distinct s.track_id), min(s.played_at),
		        (select count(*) from loved_track where user_id=$1)
		 from scrobble s join track t on t.id = s.track_id
		 where s.user_id=$1`,
		userId,
	).Scan(&o.Scrobbles, &o.Artists, &o.Albums, &o.Tracks, &o.FirstAt, &o.Loved)
	return o, err
}

// PeriodPlay is a play of the weekly report.
type PeriodPlay struct {
	PlayedAt time.Time
	TrackId  int
	Track    string
	ArtistId int
	Artist   string
	AlbumId  *int
	Album    string
	ImageUrl string
	Duration int
}

// DefaultDuration is used for the listening time of a track with an unknown length.
const DefaultDuration = 210

func GetPeriodPlays(q core.Querier, userId int, from time.Time, to time.Time) ([]PeriodPlay, error) {
	rows, err := q.Query(
		`select s.played_at, t.id, t.title, a.id, a.name, al.id, coalesce(al.title, ''), coalesce(al.image_url, ''),
		        coalesce(s.duration, t.duration, $4)
		 from scrobble s
		 join track t on t.id = s.track_id
		 join artist a on a.id = t.artist_id
		 left join album al on al.id = s.album_id
		 where s.user_id=$1 and s.played_at >= $2 and s.played_at < $3
		 order by s.played_at`,
		userId, from.UTC(), to.UTC(), DefaultDuration,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	plays := make([]PeriodPlay, 0)
	for rows.Next() {
		var p PeriodPlay
		if err := rows.Scan(&p.PlayedAt, &p.TrackId, &p.Track, &p.ArtistId, &p.Artist, &p.AlbumId, &p.Album, &p.ImageUrl, &p.Duration); err != nil {
			return nil, err
		}
		plays = append(plays, p)
	}

	return plays, rows.Err()
}

// GetKnownArtists returns the artists of the list which were played before.
func GetKnownArtists(q core.Querier, userId int, before time.Time, artistIds []int) (map[int]bool, error) {
	known := make(map[int]bool)
	if len(artistIds) == 0 {
		return known, nil
	}

	ids := make([]int64, len(artistIds))
	for i, id := range artistIds {
		ids[i] = int64(id)
	}

	rows, err := q.Query(
		`select distinct t.artist_id
		 from scrobble s join track t on t.id = s.track_id
		 where s.user_id=$1 and s.played_at < $2 and t.artist_id = any($3)`,
		userId, before.UTC(), pq.Array(ids),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		known[id] = true
	}

	return known, rows.Err()
}

func CountScrobbles(q core.Querier, userId int) (int, error) {
	var count int
	err := q.QueryRow(`select count(*) from scrobble where user_id=$1`, userId).Scan(&count)
	return count, err
}
