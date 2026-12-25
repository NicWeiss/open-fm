// Package scrobble_service stores the plays sent by the scrobblers.
package scrobble_service

import (
	"database/sql"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"openfm/src/core"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
)

// Codes of the ignored scrobbles, the same as in the last.fm API.
const (
	IgnoredNone         = 0
	IgnoredArtist       = 1
	IgnoredTrack        = 2
	IgnoredTimestampOld = 3
	IgnoredTimestampNew = 4
)

var ignoredMessages = map[int]string{
	IgnoredArtist:       "Artist name failed filter",
	IgnoredTrack:        "Track name failed filter",
	IgnoredTimestampOld: "Timestamp failed filter",
	IgnoredTimestampNew: "Timestamp failed filter",
}

func IgnoredMessage(code int) string {
	return ignoredMessages[code]
}

const (
	maxNameLength = 512
	// a play from the future is a clock problem of the client
	maxFuture = 10 * time.Minute
	// unknown length of a "now playing" track
	defaultNowPlaying = 10 * time.Minute
)

// minimal valid timestamp: last.fm started in 2002, older ones are broken
var minTimestamp = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func clean(value string) string {
	value = strings.TrimSpace(strings.ToValidUTF8(value, ""))
	value = strings.Join(strings.Fields(value), " ")

	if utf8.RuneCountInString(value) > maxNameLength {
		value = string([]rune(value)[:maxNameLength])
	}

	return value
}

const maxImageUrlLength = 1024

// cleanImageUrl keeps only http(s) links of a sane length.
func cleanImageUrl(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "//") {
		value = "https:" + value
	}

	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || len(value) > maxImageUrlLength {
		return ""
	}

	return value
}

// Normalize cleans the names. The album artist is empty when it equals the artist.
func Normalize(info models.TrackInfo) models.TrackInfo {
	info.Artist = clean(info.Artist)
	info.Track = clean(info.Track)
	info.Album = clean(info.Album)
	info.AlbumArtist = clean(info.AlbumArtist)
	info.TrackMbid = clean(info.TrackMbid)
	info.ArtistMbid = clean(info.ArtistMbid)
	info.AlbumMbid = clean(info.AlbumMbid)
	info.ImageUrl = cleanImageUrl(info.ImageUrl)

	if strings.EqualFold(info.AlbumArtist, info.Artist) {
		info.AlbumArtist = ""
	}
	if info.Duration < 0 || info.Duration > 24*3600 {
		info.Duration = 0
	}

	return info
}

// Validate returns the code of the reason why a play is ignored.
func Validate(info models.TrackInfo, playedAt time.Time, now time.Time) int {
	switch {
	case info.Artist == "":
		return IgnoredArtist
	case info.Track == "":
		return IgnoredTrack
	case playedAt.Before(minTimestamp):
		return IgnoredTimestampOld
	case playedAt.After(now.Add(maxFuture)):
		return IgnoredTimestampNew
	}

	return IgnoredNone
}

// Resolver finds (or creates) the catalog records of a track. It caches the
// ids, so the import of a long history does not ask the database every time.
type Resolver struct {
	q       core.Querier
	artists map[string]int
	albums  map[string]int
	tracks  map[string]int
}

func NewResolver(q core.Querier) *Resolver {
	return &Resolver{q: q, artists: map[string]int{}, albums: map[string]int{}, tracks: map[string]int{}}
}

// Use switches the resolver to another transaction (the cache is kept, so
// the ids must be committed already).
func (r *Resolver) Use(q core.Querier) {
	r.q = q
}

func (r *Resolver) artist(name string, mbid string) (int, error) {
	key := strings.ToLower(name)
	if id, ok := r.artists[key]; ok {
		return id, nil
	}

	id, err := crud.UpsertArtist(r.q, name, mbid)
	if err == nil {
		r.artists[key] = id
	}
	return id, err
}

// Resolve returns the ids of the track and of the album (nil - no album).
func (r *Resolver) Resolve(info models.TrackInfo) (int, *int, error) {
	artistId, err := r.artist(info.Artist, info.ArtistMbid)
	if err != nil {
		return 0, nil, err
	}

	trackKey := strings.ToLower(info.Track) + "\x00" + strconv.Itoa(artistId)
	trackId, ok := r.tracks[trackKey]
	if !ok || info.Duration > 0 {
		if trackId, err = crud.UpsertTrack(r.q, artistId, info.Track, info.TrackMbid, info.Duration); err != nil {
			return 0, nil, err
		}
		r.tracks[trackKey] = trackId
	}

	if info.Album == "" {
		return trackId, nil, nil
	}

	albumArtistId := artistId
	if info.AlbumArtist != "" {
		if albumArtistId, err = r.artist(info.AlbumArtist, ""); err != nil {
			return 0, nil, err
		}
	}

	albumKey := strings.ToLower(info.Album) + "\x00" + strconv.Itoa(albumArtistId)
	albumId, ok := r.albums[albumKey]
	if !ok {
		if albumId, err = crud.UpsertAlbum(r.q, albumArtistId, info.Album, info.AlbumMbid, info.ImageUrl); err != nil {
			return 0, nil, err
		}
		r.albums[albumKey] = albumId
	}

	return trackId, &albumId, nil
}

// Scrobble is one play to store.
type Scrobble struct {
	Info     models.TrackInfo
	PlayedAt time.Time
}

// Result of a scrobble: IgnoredCode is 0 for an accepted play.
type Result struct {
	Info        models.TrackInfo
	PlayedAt    time.Time
	IgnoredCode int
	Duplicate   bool
}

// Submit stores the plays of the user.
func Submit(user models.User, scrobbles []Scrobble, source string) ([]Result, error) {
	now := time.Now()
	results := make([]Result, 0, len(scrobbles))

	err := core.InTx(func(tx *sql.Tx) error {
		resolver := NewResolver(tx)

		for _, scrobble := range scrobbles {
			info := Normalize(scrobble.Info)
			result := Result{Info: info, PlayedAt: scrobble.PlayedAt}

			if result.IgnoredCode = Validate(info, scrobble.PlayedAt, now); result.IgnoredCode != IgnoredNone {
				results = append(results, result)
				continue
			}

			trackId, albumId, err := resolver.Resolve(info)
			if err != nil {
				return err
			}

			created, err := crud.CreateScrobble(tx, user.Id, trackId, albumId, scrobble.PlayedAt, info.Duration, source)
			if err != nil {
				return err
			}
			result.Duplicate = !created

			if err = crud.ClearNowPlaying(tx, user.Id, trackId); err != nil {
				return err
			}

			results = append(results, result)
		}

		return nil
	})

	return results, err
}

// NowPlaying marks the track which is playing now. It returns the
// normalized track and the ignore code.
func NowPlaying(user models.User, info models.TrackInfo) (models.TrackInfo, int, error) {
	now := time.Now()
	info = Normalize(info)

	if code := Validate(info, now, now); code != IgnoredNone {
		return info, code, nil
	}

	err := core.InTx(func(tx *sql.Tx) error {
		trackId, albumId, err := NewResolver(tx).Resolve(info)
		if err != nil {
			return err
		}

		lifetime := defaultNowPlaying
		if info.Duration > 0 {
			lifetime = time.Duration(info.Duration)*time.Second + 30*time.Second
		}

		return crud.SetNowPlaying(tx, user.Id, trackId, albumId, now, now.Add(lifetime))
	})

	return info, IgnoredNone, err
}

// Love marks (or unmarks) a track as loved.
func Love(user models.User, artist string, track string, loved bool) error {
	info := Normalize(models.TrackInfo{Artist: artist, Track: track})
	if info.Artist == "" || info.Track == "" {
		return apperr.Invalid("Artist and track are required")
	}

	return core.InTx(func(tx *sql.Tx) error {
		trackId, _, err := NewResolver(tx).Resolve(info)
		if err != nil {
			return err
		}

		return crud.SetLoved(tx, user.Id, trackId, loved)
	})
}

func LoveById(user models.User, trackId int, loved bool) error {
	return crud.SetLoved(core.DB, user.Id, trackId, loved)
}

func Delete(user models.User, id int64) error {
	found, err := crud.DeleteScrobble(core.DB, id, user.Id)
	if err != nil {
		return err
	}
	if !found {
		return apperr.NotFound("Scrobble not found")
	}

	return nil
}

func ClearExpiredNowPlaying() error {
	return crud.ClearNowPlayingExpired(core.DB, time.Now())
}
