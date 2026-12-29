package stats_service

import (
	"strconv"
	"time"

	"openfm/src/core"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
)

// ---- yearly report ----

type MonthStat struct {
	Month         int             `json:"month"` // 1 - january
	Scrobbles     int             `json:"scrobbles"`
	PrevScrobbles int             `json:"prev_scrobbles"`
	Seconds       int             `json:"seconds"`
	Artists       int             `json:"artists"`
	TopArtist     *models.TopItem `json:"top_artist"`
}

type DayCount struct {
	Date      string `json:"date"`
	Scrobbles int    `json:"scrobbles"`
	Seconds   int    `json:"seconds"`
}

type Streak struct {
	Days int    `json:"days"`
	From string `json:"from"`
	To   string `json:"to"`
}

type YearlyReport struct {
	Year       int    `json:"year"`
	PrevYear   *int   `json:"prev_year"`
	NextYear   *int   `json:"next_year"`
	Years      []int  `json:"years"` // the years with the plays, for the navigation
	IsComplete bool   `json:"is_complete"`
	Timezone   string `json:"timezone"`

	Current  Totals `json:"current"`
	Previous Totals `json:"previous"`

	AvgPerDay  float64 `json:"avg_per_day"`
	ActiveDays int     `json:"active_days"`
	PastDays   int     `json:"past_days"`
	Streak     *Streak `json:"streak"`

	Months       []MonthStat `json:"months"`
	BusiestMonth *MonthStat  `json:"busiest_month"`
	// the plays of every day from the 1st of january
	Days       []int     `json:"days"`
	DaySeconds []int     `json:"day_seconds"`
	BusiestDay *DayCount `json:"busiest_day"`
	// [weekday (0 - monday)][hour]
	WeekdayHours [][]int `json:"weekday_hours"`

	TopArtists      []models.TopItem `json:"top_artists"`
	TopAlbums       []models.TopItem `json:"top_albums"`
	TopTracks       []models.TopItem `json:"top_tracks"`
	NewArtistsCount int              `json:"new_artists_count"`
	NewArtists      []models.TopItem `json:"new_artists"`
}

const yearlyTopSize = 20

// ParseYear returns the year of the report. By default it is the current
// year; in january - the previous one, the new year has almost no plays yet.
func ParseYear(value string, location *time.Location, now time.Time) (int, error) {
	local := now.In(location)
	if value == "" {
		if local.Month() == time.January {
			return local.Year() - 1, nil
		}
		return local.Year(), nil
	}

	year, err := strconv.Atoi(value)
	if err != nil || year < 1970 || year > local.Year() {
		return 0, apperr.Invalid("Bad year")
	}

	return year, nil
}

func dateIndex(at time.Time, from time.Time, location *time.Location) int {
	local := at.In(location)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	// days are counted by dates: a DST day is not 24 hours long
	return int(day.Sub(from).Hours()/24 + 0.5)
}

func GetYearlyReport(user models.User, year string) (YearlyReport, error) {
	location := user.Location()
	now := time.Now()

	number, err := ParseYear(year, location, now)
	if err != nil {
		return YearlyReport{}, err
	}

	start := time.Date(number, time.January, 1, 0, 0, 0, 0, location)
	end := start.AddDate(1, 0, 0)
	prevStart := start.AddDate(-1, 0, 0)

	plays, err := crud.GetPeriodPlays(core.DB, user.Id, start, end)
	if err != nil {
		return YearlyReport{}, err
	}
	prevPlays, err := crud.GetPeriodPlays(core.DB, user.Id, prevStart, start)
	if err != nil {
		return YearlyReport{}, err
	}
	first, err := crud.FirstScrobbleTime(core.DB, user.Id)
	if err != nil {
		return YearlyReport{}, err
	}

	daysInYear := dateIndex(end, start, location)

	report := YearlyReport{
		Year:         number,
		IsComplete:   !end.After(now),
		Timezone:     location.String(),
		Current:      totals(plays),
		Previous:     totals(prevPlays),
		Months:       make([]MonthStat, 12),
		Days:         make([]int, daysInYear),
		DaySeconds:   make([]int, daysInYear),
		WeekdayHours: make([][]int, 7),
		Years:        []int{},
	}

	thisYear := now.In(location).Year()
	if first != nil {
		for y := first.In(location).Year(); y <= thisYear; y++ {
			report.Years = append(report.Years, y)
		}
		if first.Before(start) {
			prev := number - 1
			report.PrevYear = &prev
		}
	}
	if number < thisYear {
		next := number + 1
		report.NextYear = &next
	}

	for i := range report.Months {
		report.Months[i].Month = i + 1
	}
	for i := range report.WeekdayHours {
		report.WeekdayHours[i] = make([]int, 24)
	}

	artists, albums, tracks := map[int]*aggregate{}, map[int]*aggregate{}, map[int]*aggregate{}
	monthArtists := make([]map[int]*aggregate, 12)
	for i := range monthArtists {
		monthArtists[i] = map[int]*aggregate{}
	}
	artistIds := make([]int, 0)

	for _, play := range plays {
		local := play.PlayedAt.In(location)

		month := &report.Months[local.Month()-1]
		month.Scrobbles++
		month.Seconds += play.Duration

		if index := dateIndex(play.PlayedAt, start, location); index >= 0 && index < daysInYear {
			report.Days[index]++
			report.DaySeconds[index] += play.Duration
		}
		report.WeekdayHours[(int(local.Weekday())+6)%7][local.Hour()]++

		if _, seen := artists[play.ArtistId]; !seen {
			artistIds = append(artistIds, play.ArtistId)
		}
		artist := models.TopItem{Id: play.ArtistId, Name: play.Artist, ImageUrl: play.ImageUrl}
		count(artists, play.ArtistId, artist, play.PlayedAt)
		count(monthArtists[local.Month()-1], play.ArtistId, artist, play.PlayedAt)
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
		report.Months[play.PlayedAt.In(location).Month()-1].PrevScrobbles++
	}

	for i := range report.Months {
		month := &report.Months[i]
		month.Artists = len(monthArtists[i])
		if best := top(monthArtists[i], 1); len(best) > 0 {
			month.TopArtist = &best[0]
		}
		if month.Scrobbles > 0 && (report.BusiestMonth == nil || month.Scrobbles > report.BusiestMonth.Scrobbles) {
			report.BusiestMonth = month
		}
	}

	// the days of the current year are counted till today
	report.PastDays = daysInYear
	if !report.IsComplete {
		report.PastDays = min(daysInYear, max(1, dateIndex(now, start, location)+1))
	}

	run, runStart := 0, 0
	for i, dayPlays := range report.Days {
		if dayPlays == 0 {
			run = 0
			continue
		}

		report.ActiveDays++
		if run == 0 {
			runStart = i
		}
		run++
		if report.Streak == nil || run > report.Streak.Days {
			report.Streak = &Streak{
				Days: run,
				From: start.AddDate(0, 0, runStart).Format("2006-01-02"),
				To:   start.AddDate(0, 0, i).Format("2006-01-02"),
			}
		}

		if report.BusiestDay == nil || dayPlays > report.BusiestDay.Scrobbles {
			report.BusiestDay = &DayCount{
				Date: start.AddDate(0, 0, i).Format("2006-01-02"), Scrobbles: dayPlays, Seconds: report.DaySeconds[i],
			}
		}
	}

	report.AvgPerDay = float64(report.Current.Scrobbles) / float64(report.PastDays)

	report.TopArtists = top(artists, yearlyTopSize)
	report.TopAlbums = top(albums, yearlyTopSize)
	report.TopTracks = top(tracks, yearlyTopSize)

	known, err := crud.GetKnownArtists(core.DB, user.Id, start, artistIds)
	if err != nil {
		return YearlyReport{}, err
	}

	newArtists := map[int]*aggregate{}
	for id, value := range artists {
		if !known[id] {
			newArtists[id] = value
		}
	}
	report.NewArtistsCount = len(newArtists)
	report.NewArtists = top(newArtists, yearlyTopSize)

	return report, nil
}
