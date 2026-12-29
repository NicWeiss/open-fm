package models

import (
	"encoding/json"
	"time"
)

// All timestamps are stored in UTC.

type User struct {
	Id        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Timezone  string    `json:"timezone"`
	CreatedAt time.Time `json:"created_at"`
}

// Location returns the time zone of the user (UTC when it is unknown).
func (u User) Location() *time.Location {
	if location, err := time.LoadLocation(u.Timezone); err == nil {
		return location
	}

	return time.UTC
}

type RegCode struct {
	Id       int
	Code     string
	Email    string
	ExpireAt time.Time
}

type ClientInfo struct {
	Name    *string `json:"name,omitempty"`
	Version *string `json:"version,omitempty"`
	Os      *string `json:"os,omitempty"`
}

type Session struct {
	Id        int             `json:"id"`
	Session   string          `json:"-"`
	UserId    int             `json:"user_id"`
	Client    json.RawMessage `json:"client"`
	ExpireAt  time.Time       `json:"expire_at"`
	CreatedAt time.Time       `json:"created_at"`
}

type ApiToken struct {
	Id         int        `json:"id"`
	UserId     int        `json:"user_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	TokenMd5   string     `json:"-"`
	TokenHint  string     `json:"hint"`
	Client     string     `json:"client"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
}

type AuthRequest struct {
	Id         int
	Token      string
	ApiKey     string
	UserId     *int
	ApprovedAt *time.Time
	ExpireAt   time.Time
}

// TrackInfo is a track as the scrobblers send it.
type TrackInfo struct {
	Artist      string
	Track       string
	Album       string
	AlbumArtist string
	Duration    int // seconds, 0 - unknown
	TrackMbid   string
	ArtistMbid  string
	AlbumMbid   string
	ImageUrl    string
}

// Play is a scrobble with the names of the track, artist and album.
type Play struct {
	Id         int64      `json:"id"`
	PlayedAt   *time.Time `json:"played_at"`
	NowPlaying bool       `json:"now_playing,omitempty"`
	TrackId    int        `json:"track_id"`
	Track      string     `json:"track"`
	ArtistId   int        `json:"artist_id"`
	Artist     string     `json:"artist"`
	AlbumId    *int       `json:"album_id"`
	Album      string     `json:"album"`
	ImageUrl   string     `json:"image_url"`
	Loved      bool       `json:"loved"`
}

// TopItem is a line of the top of artists, albums or tracks.
type TopItem struct {
	Rank     int    `json:"rank"`
	Id       int    `json:"id"`
	Name     string `json:"name"`
	ArtistId int    `json:"artist_id,omitempty"`
	Artist   string `json:"artist,omitempty"`
	ImageUrl string `json:"image_url,omitempty"`
	Count    int    `json:"count"`
}

type ImportJob struct {
	Id         int        `json:"id"`
	UserId     int        `json:"user_id"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"`
	LastfmUser string     `json:"lastfm_user"`
	ApiKey     string     `json:"-"`
	ApiUrl     string     `json:"api_url"`
	FileName   string     `json:"file_name"`
	Target     string     `json:"target"` // scrobbles or loved
	FromTs     *int64     `json:"from_ts"`
	ToTs       *int64     `json:"to_ts"`
	Page       int        `json:"page"`
	TotalPages int        `json:"total_pages"`
	Total      int        `json:"total"`
	Imported   int        `json:"imported"`
	Skipped    int        `json:"skipped"`
	Error      string     `json:"error"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

const (
	ImportPending  = "pending"
	ImportRunning  = "running"
	ImportDone     = "done"
	ImportFailed   = "failed"
	ImportCanceled = "canceled"

	ImportScrobbles = "scrobbles"
	ImportLoved     = "loved"
)
