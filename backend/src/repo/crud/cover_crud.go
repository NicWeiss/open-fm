package crud

import (
	"time"

	"openfm/src/core"
)

// AlbumToCover is an album without a cover for the background search.
type AlbumToCover struct {
	Id     int
	Title  string
	Artist string
	Mbid   string
}

// GetAlbumsWithoutCover returns the albums which were never checked or were
// checked before the time. The most played go first.
func GetAlbumsWithoutCover(q core.Querier, checkedBefore time.Time, limit int) ([]AlbumToCover, error) {
	rows, err := q.Query(
		`select al.id, al.title, a.name, coalesce(al.mbid, '')
		 from album al
		 join artist a on a.id = al.artist_id
		 left join (select album_id, count(*) as plays from scrobble group by album_id) p on p.album_id = al.id
		 where (al.image_url is null or al.image_url = '')
		   and (al.cover_checked_at is null or al.cover_checked_at < $1)
		 order by al.cover_checked_at nulls first, coalesce(p.plays, 0) desc, al.id
		 limit $2`,
		checkedBefore.UTC(), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	albums := make([]AlbumToCover, 0)
	for rows.Next() {
		var album AlbumToCover
		if err := rows.Scan(&album.Id, &album.Title, &album.Artist, &album.Mbid); err != nil {
			return nil, err
		}
		albums = append(albums, album)
	}

	return albums, rows.Err()
}

// SetAlbumCover stores the found cover (unless a scrobbler has given one meanwhile).
func SetAlbumCover(q core.Querier, id int, imageUrl string, source string, now time.Time) error {
	_, err := q.Exec(
		`update album set image_url=coalesce(nullif(image_url, ''), $2), cover_source=$3, cover_checked_at=$4 where id=$1`,
		id, imageUrl, source, now.UTC(),
	)
	return err
}

func MarkCoverChecked(q core.Querier, id int, now time.Time) error {
	_, err := q.Exec(`update album set cover_checked_at=$2 where id=$1`, id, now.UTC())
	return err
}

type CoverStats struct {
	Albums    int            `json:"albums"`
	WithCover int            `json:"with_cover"`
	Checked   int            `json:"checked"`
	BySource  map[string]int `json:"by_source"`
}

func GetCoverStats(q core.Querier) (CoverStats, error) {
	stats := CoverStats{BySource: map[string]int{}}
	err := q.QueryRow(
		`select count(*), count(*) filter (where coalesce(image_url, '') <> ''), count(*) filter (where cover_checked_at is not null) from album`,
	).Scan(&stats.Albums, &stats.WithCover, &stats.Checked)
	if err != nil {
		return stats, err
	}

	rows, err := q.Query(`select coalesce(cover_source, 'scrobbler'), count(*) from album where coalesce(image_url, '') <> '' group by 1`)
	if err != nil {
		return stats, err
	}
	defer rows.Close()

	for rows.Next() {
		var source string
		var count int
		if err := rows.Scan(&source, &count); err != nil {
			return stats, err
		}
		stats.BySource[source] = count
	}

	return stats, rows.Err()
}
