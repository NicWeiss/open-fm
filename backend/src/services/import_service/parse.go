package import_service

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"openfm/src/integrations/lastfm"
	"openfm/src/repo/models"
	"openfm/src/services/scrobble_service"
)

// ParseFile reads the history exported from last.fm by the popular tools:
//
//   - CSV of lastfm-to-csv: artist,album,track,date (no header)
//   - CSV with a header, e.g. of lastfm.ghan.nl/export:
//     uts,utc_time,artist,artist_mbid,album,album_mbid,track,track_mbid
//   - JSON of lastfm.ghan.nl/export: the pages of user.getRecentTracks
//     (or just a list of the tracks)
func ParseFile(data []byte) ([]scrobble_service.Scrobble, int, error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if len(trimmed) == 0 {
		return nil, 0, errors.New("the file is empty")
	}

	if trimmed[0] == '[' || trimmed[0] == '{' {
		return parseJson(trimmed)
	}

	return parseCsv(trimmed)
}

func fromLastfm(tracks []lastfm.Track) ([]scrobble_service.Scrobble, int) {
	result := make([]scrobble_service.Scrobble, 0, len(tracks))
	skipped := 0

	for _, track := range tracks {
		if track.IsNowPlaying() {
			continue
		}

		timestamp := track.Timestamp()
		if timestamp <= 0 {
			skipped++
			continue
		}

		result = append(result, scrobble_service.Scrobble{
			PlayedAt: time.Unix(timestamp, 0).UTC(),
			Info: models.TrackInfo{
				Artist:     track.Artist.Value(),
				ArtistMbid: track.Artist.Mbid,
				Track:      track.Name,
				TrackMbid:  track.Mbid,
				Album:      track.Album.Value(),
				AlbumMbid:  track.Album.Mbid,
				ImageUrl:   track.ImageUrl(),
			},
		})
	}

	return result, skipped
}

func parseJson(data []byte) ([]scrobble_service.Scrobble, int, error) {
	type page struct {
		Track        lastfm.Tracks        `json:"track"`
		RecentTracks *lastfm.RecentTracks `json:"recenttracks"`
	}

	var pages []page
	if data[0] == '{' {
		var single page
		if err := json.Unmarshal(data, &single); err != nil {
			return nil, 0, err
		}
		pages = []page{single}
	} else {
		if err := json.Unmarshal(data, &pages); err != nil {
			return nil, 0, err
		}
	}

	tracks := make([]lastfm.Track, 0)
	for _, p := range pages {
		switch {
		case p.RecentTracks != nil:
			tracks = append(tracks, p.RecentTracks.Track...)
		case len(p.Track) > 0:
			tracks = append(tracks, p.Track...)
		}
	}

	// a plain list of the tracks
	if len(tracks) == 0 && data[0] == '[' {
		var list lastfm.Tracks
		if err := json.Unmarshal(data, &list); err == nil {
			tracks = list
		}
	}

	if len(tracks) == 0 {
		return nil, 0, errors.New("no tracks found in the file")
	}

	result, skipped := fromLastfm(tracks)
	return result, skipped, nil
}

var dateLayouts = []string{
	"02 Jan 2006 15:04",
	"2 Jan 2006 15:04",
	"02 Jan 2006, 15:04",
	"2 Jan 2006, 15:04",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"02.01.2006 15:04",
	"02.01.2006 15:04:05",
}

func parseDate(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}

	if number, err := strconv.ParseInt(value, 10, 64); err == nil {
		if number > 1e11 { // milliseconds
			number /= 1000
		}
		return time.Unix(number, 0).UTC(), number > 0
	}

	for _, layout := range dateLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC(), true
		}
	}

	return time.Time{}, false
}

func detectDelimiter(data []byte) rune {
	line, _, _ := bufio.NewReader(bytes.NewReader(data)).ReadLine()
	best, bestCount := ',', -1
	for _, candidate := range []rune{',', ';', '\t'} {
		if count := strings.Count(string(line), string(candidate)); count > bestCount {
			best, bestCount = candidate, count
		}
	}

	return best
}

func parseCsv(data []byte) ([]scrobble_service.Scrobble, int, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = detectDelimiter(data)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	columns := map[string]int{"artist": 0, "album": 1, "track": 2, "date": 3}
	first := true

	result := make([]scrobble_service.Scrobble, 0)
	skipped := 0

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, err
		}

		if first {
			first = false
			if header := headerColumns(record); header != nil {
				columns = header
				continue
			}
		}

		get := func(name string) string {
			index, ok := columns[name]
			if !ok || index >= len(record) {
				return ""
			}
			return strings.TrimSpace(record[index])
		}

		playedAt, ok := parseDate(get("uts"))
		if !ok {
			playedAt, ok = parseDate(get("date"))
		}
		if !ok {
			skipped++
			continue
		}

		result = append(result, scrobble_service.Scrobble{
			PlayedAt: playedAt,
			Info: models.TrackInfo{
				Artist:      get("artist"),
				ArtistMbid:  get("artist_mbid"),
				Album:       get("album"),
				AlbumMbid:   get("album_mbid"),
				AlbumArtist: get("album_artist"),
				Track:       get("track"),
				TrackMbid:   get("track_mbid"),
			},
		})
	}

	if len(result) == 0 {
		return nil, skipped, errors.New("no scrobbles found in the file")
	}

	return result, skipped, nil
}

var headerAliases = map[string]string{
	"uts":          "uts",
	"timestamp":    "uts",
	"utc_time":     "date",
	"date":         "date",
	"time":         "date",
	"played_at":    "date",
	"artist":       "artist",
	"artist_name":  "artist",
	"artist_mbid":  "artist_mbid",
	"album":        "album",
	"album_name":   "album",
	"release_name": "album",
	"album_mbid":   "album_mbid",
	"album_artist": "album_artist",
	"albumartist":  "album_artist",
	"track":        "track",
	"track_name":   "track",
	"title":        "track",
	"name":         "track",
	"track_mbid":   "track_mbid",
}

// headerColumns maps the known columns of a header line (nil - not a header).
func headerColumns(record []string) map[string]int {
	columns := map[string]int{}
	for i, name := range record {
		name = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\xef\xbb\xbf")))
		if alias, ok := headerAliases[name]; ok {
			if _, exists := columns[alias]; !exists {
				columns[alias] = i
			}
		}
	}

	_, hasArtist := columns["artist"]
	_, hasTrack := columns["track"]
	if !hasArtist || !hasTrack {
		return nil
	}

	return columns
}
