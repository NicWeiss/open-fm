// Package stats_service builds the listening statistics.
package stats_service

import (
	"sort"
	"time"

	"openfm/src/core"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
)

// Periods of the tops, the names are the same as in the last.fm API.
var periods = map[string]time.Duration{
	"7day":    7 * 24 * time.Hour,
	"1month":  30 * 24 * time.Hour,
	"3month":  90 * 24 * time.Hour,
	"6month":  180 * 24 * time.Hour,
	"12month": 365 * 24 * time.Hour,
	"overall": 0,
}

// PeriodStart returns the beginning of the period (zero time for "overall").
func PeriodStart(period string, now time.Time) (time.Time, error) {
	if period == "" {
		period = "overall"
	}

	duration, ok := periods[period]
	if !ok {
		return time.Time{}, apperr.Invalid("Unknown period")
	}
	if duration == 0 {
		return time.Time{}, nil
	}

	return now.Add(-duration), nil
}

func ValidTopKind(kind string) bool {
	return kind == "artists" || kind == "albums" || kind == "tracks"
}

type Recent struct {
	NowPlaying *models.Play  `json:"now_playing"`
	Items      []models.Play `json:"items"`
}

func GetRecent(user models.User, limit int) (Recent, error) {
	nowPlaying, err := crud.GetNowPlaying(core.DB, user.Id, time.Now())
	if err != nil {
		return Recent{}, err
	}

	plays, _, err := crud.GetPlays(core.DB, user.Id, time.Time{}, time.Time{}, limit, 0)
	return Recent{NowPlaying: nowPlaying, Items: plays}, err
}

func GetHistory(user models.User, from time.Time, to time.Time, page int, perPage int) ([]models.Play, int, error) {
	return crud.GetPlays(core.DB, user.Id, from, to, perPage, (page-1)*perPage)
}

func GetTop(user models.User, kind string, period string, page int, perPage int) ([]models.TopItem, int, error) {
	if !ValidTopKind(kind) {
		return nil, 0, apperr.NotFound("Unknown top")
	}

	from, err := PeriodStart(period, time.Now())
	if err != nil {
		return nil, 0, err
	}

	return crud.GetTop(core.DB, kind, user.Id, from, time.Time{}, perPage, (page-1)*perPage)
}

func GetOverview(user models.User) (crud.Overview, error) {
	return crud.GetOverview(core.DB, user.Id)
}

// ---- weekly report ----

type DayStat struct {
	Date          string `json:"date"`
	Weekday       int    `json:"weekday"` // 0 - monday
	Scrobbles     int    `json:"scrobbles"`
	PrevScrobbles int    `json:"prev_scrobbles"`
	Seconds       int    `json:"seconds"`
}

type Totals struct {
	Scrobbles int `json:"scrobbles"`
	Seconds   int `json:"seconds"`
	Artists   int `json:"artists"`
	Albums    int `json:"albums"`
	Tracks    int `json:"tracks"`
}

type WeeklyReport struct {
	WeekStart  string  `json:"week_start"`
	WeekEnd    string  `json:"week_end"`
	PrevWeek   string  `json:"prev_week"`
	NextWeek   *string `json:"next_week"`
	IsComplete bool    `json:"is_complete"`
	Timezone   string  `json:"timezone"`

	Current  Totals `json:"current"`
	Previous Totals `json:"previous"`

	AvgPerDay       float64          `json:"avg_per_day"`
	Days            []DayStat        `json:"days"`
	BusiestDay      *DayStat         `json:"busiest_day"`
	Hours           []int            `json:"hours"`
	TopArtists      []models.TopItem `json:"top_artists"`
	TopAlbums       []models.TopItem `json:"top_albums"`
	TopTracks       []models.TopItem `json:"top_tracks"`
	NewArtistsCount int              `json:"new_artists_count"`
	NewArtists      []models.TopItem `json:"new_artists"`
}

const weeklyTopSize = 10

// WeekStart returns the monday 00:00 of the week of the moment in the location.
func WeekStart(moment time.Time, location *time.Location) time.Time {
	local := moment.In(location)
	shift := (int(local.Weekday()) + 6) % 7
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)

	return day.AddDate(0, 0, -shift)
}

// ParseWeek returns the start of the week with the date (YYYY-MM-DD). An
// empty value gives the last complete week, like in the last.fm report.
func ParseWeek(value string, location *time.Location, now time.Time) (time.Time, error) {
	if value == "" {
		return WeekStart(now, location).AddDate(0, 0, -7), nil
	}

	date, err := time.ParseInLocation("2006-01-02", value, location)
	if err != nil {
		return time.Time{}, apperr.Invalid("Bad week, use YYYY-MM-DD")
	}

	return WeekStart(date, location), nil
}

type aggregate struct {
	item models.TopItem
	last time.Time
}

func top(values map[int]*aggregate, size int) []models.TopItem {
	list := make([]*aggregate, 0, len(values))
	for _, value := range values {
		list = append(list, value)
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].item.Count != list[j].item.Count {
			return list[i].item.Count > list[j].item.Count
		}
		return list[i].last.After(list[j].last)
	})

	if size > 0 && len(list) > size {
		list = list[:size]
	}

	items := make([]models.TopItem, len(list))
	for i, value := range list {
		items[i] = value.item
		items[i].Rank = i + 1
	}

	return items
}

func count(values map[int]*aggregate, id int, item models.TopItem, at time.Time) {
	value, ok := values[id]
	if !ok {
		value = &aggregate{item: item}
		values[id] = value
	}

	value.item.Count++
	if value.item.ImageUrl == "" {
		value.item.ImageUrl = item.ImageUrl
	}
	if at.After(value.last) {
		value.last = at
	}
}

func totals(plays []crud.PeriodPlay) Totals {
	artists, albums, tracks := map[int]bool{}, map[int]bool{}, map[int]bool{}
	result := Totals{Scrobbles: len(plays)}

	for _, play := range plays {
		result.Seconds += play.Duration
		artists[play.ArtistId] = true
		tracks[play.TrackId] = true
		if play.AlbumId != nil {
			albums[*play.AlbumId] = true
		}
	}

	result.Artists, result.Albums, result.Tracks = len(artists), len(albums), len(tracks)
	return result
}

func GetWeeklyReport(user models.User, week string) (WeeklyReport, error) {
	location := user.Location()
	now := time.Now()

	start, err := ParseWeek(week, location, now)
	if err != nil {
		return WeeklyReport{}, err
	}
	end := start.AddDate(0, 0, 7)
	prevStart := start.AddDate(0, 0, -7)

	plays, err := crud.GetPeriodPlays(core.DB, user.Id, start, end)
	if err != nil {
		return WeeklyReport{}, err
	}
	prevPlays, err := crud.GetPeriodPlays(core.DB, user.Id, prevStart, start)
	if err != nil {
		return WeeklyReport{}, err
	}

	report := WeeklyReport{
		WeekStart:  start.Format("2006-01-02"),
		WeekEnd:    end.AddDate(0, 0, -1).Format("2006-01-02"),
		PrevWeek:   prevStart.Format("2006-01-02"),
		IsComplete: !end.After(now),
		Timezone:   location.String(),
		Current:    totals(plays),
		Previous:   totals(prevPlays),
		Hours:      make([]int, 24),
		Days:       make([]DayStat, 7),
	}

	if end.Before(now) {
		next := end.Format("2006-01-02")
		report.NextWeek = &next
	}

	for i := range report.Days {
		report.Days[i] = DayStat{Date: start.AddDate(0, 0, i).Format("2006-01-02"), Weekday: i}
	}

	dayIndex := func(at time.Time, from time.Time) int {
		local := at.In(location)
		day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
		// days are counted by dates: a DST day is not 24 hours long
		index := int(day.Sub(from).Hours()/24 + 0.5)
		if index < 0 {
			index = 0
		}
		if index > 6 {
			index = 6
		}
		return index
	}

	artists, albums, tracks := map[int]*aggregate{}, map[int]*aggregate{}, map[int]*aggregate{}
	artistIds := make([]int, 0)

	for _, play := range plays {
		day := &report.Days[dayIndex(play.PlayedAt, start)]
		day.Scrobbles++
		day.Seconds += play.Duration
		report.Hours[play.PlayedAt.In(location).Hour()]++

		if _, seen := artists[play.ArtistId]; !seen {
			artistIds = append(artistIds, play.ArtistId)
		}
		count(artists, play.ArtistId, models.TopItem{Id: play.ArtistId, Name: play.Artist, ImageUrl: play.ImageUrl}, play.PlayedAt)
		count(tracks, play.TrackId, models.TopItem{
			Id: play.TrackId, Name: play.Track, ArtistId: play.ArtistId, Artist: play.Artist, ImageUrl: play.ImageUrl,
		}, play.PlayedAt)
		if play.AlbumId != nil {
			count(albums, *play.AlbumId, models.TopItem{
				Id: *play.AlbumId, Name: play.Album, ArtistId: play.ArtistId, Artist: play.Artist, ImageUrl: play.ImageUrl,
			}, play.PlayedAt)
		}
	}

	for _, play := range prevPlays {
		report.Days[dayIndex(play.PlayedAt, prevStart)].PrevScrobbles++
	}

	for i := range report.Days {
		if report.Days[i].Scrobbles > 0 && (report.BusiestDay == nil || report.Days[i].Scrobbles > report.BusiestDay.Scrobbles) {
			report.BusiestDay = &report.Days[i]
		}
	}

	// the current week is not over: the average is counted by the past days
	days := 7.0
	if !report.IsComplete {
		days = float64(dayIndex(now, start) + 1)
	}
	report.AvgPerDay = float64(report.Current.Scrobbles) / days

	report.TopArtists = top(artists, weeklyTopSize)
	report.TopAlbums = top(albums, weeklyTopSize)
	report.TopTracks = top(tracks, weeklyTopSize)

	known, err := crud.GetKnownArtists(core.DB, user.Id, start, artistIds)
	if err != nil {
		return WeeklyReport{}, err
	}

	newArtists := map[int]*aggregate{}
	for id, value := range artists {
		if !known[id] {
			newArtists[id] = value
		}
	}
	report.NewArtistsCount = len(newArtists)
	report.NewArtists = top(newArtists, weeklyTopSize)

	return report, nil
}
