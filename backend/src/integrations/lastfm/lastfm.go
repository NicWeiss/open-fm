// Package lastfm reads the history of a user from the last.fm API (or from
// any service with a compatible user.getRecentTracks, open-fm included).
package lastfm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DefaultURL = "https://ws.audioscrobbler.com/2.0/"

type Client struct {
	BaseURL string
	ApiKey  string
	HTTP    *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{BaseURL: DefaultURL, ApiKey: apiKey, HTTP: &http.Client{Timeout: 30 * time.Second}}
}

// ApiError is an error answered by the API.
type ApiError struct {
	Code    int
	Message string
}

func (e *ApiError) Error() string {
	return fmt.Sprintf("last.fm error %d: %s", e.Code, e.Message)
}

// IsTemporary tells that the request can be repeated later.
func IsTemporary(err error) bool {
	var apiError *ApiError
	if errors.As(err, &apiError) {
		// 8 operation failed, 11 service offline, 16 temporary error, 29 rate limit
		return apiError.Code == 8 || apiError.Code == 11 || apiError.Code == 16 || apiError.Code == 29
	}

	return true // network problems, 5xx
}

// Text is the {"#text": "...", "mbid": "..."} of the last.fm json.
type Text struct {
	Text string `json:"#text"`
	Mbid string `json:"mbid"`
	Name string `json:"name"` // extended=1 artists
}

func (t *Text) UnmarshalJSON(data []byte) error {
	// sometimes it is a plain string
	var plain string
	if json.Unmarshal(data, &plain) == nil {
		t.Text = plain
		return nil
	}

	type raw Text
	return json.Unmarshal(data, (*raw)(t))
}

func (t Text) Value() string {
	if t.Text != "" {
		return t.Text
	}
	return t.Name
}

type Image struct {
	Size string `json:"size"`
	Url  string `json:"#text"`
}

type Track struct {
	Name   string  `json:"name"`
	Mbid   string  `json:"mbid"`
	Artist Text    `json:"artist"`
	Album  Text    `json:"album"`
	Image  []Image `json:"image"`
	Date   *struct {
		Uts string `json:"uts"`
	} `json:"date"`
	Attr *struct {
		NowPlaying string `json:"nowplaying"`
	} `json:"@attr"`
}

func (t Track) IsNowPlaying() bool {
	return t.Attr != nil && t.Attr.NowPlaying == "true"
}

// Timestamp returns the unix time of the play (0 - unknown).
func (t Track) Timestamp() int64 {
	if t.Date == nil {
		return 0
	}

	value, _ := strconv.ParseInt(strings.TrimSpace(t.Date.Uts), 10, 64)
	return value
}

// placeholder of the last.fm images ("star")
const noImage = "2a96cbd8b46e442fc41c2b86b821562f"

// ImageUrl returns the biggest image.
func (t Track) ImageUrl() string {
	best := ""
	for _, image := range t.Image {
		if image.Url != "" && !strings.Contains(image.Url, noImage) {
			best = image.Url
		}
	}

	return best
}

// Tracks is a list which is an object when there is only one item.
type Tracks []Track

func (t *Tracks) UnmarshalJSON(data []byte) error {
	var list []Track
	if err := json.Unmarshal(data, &list); err == nil {
		*t = list
		return nil
	}

	var single Track
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	*t = Tracks{single}
	return nil
}

type RecentTracks struct {
	Track Tracks `json:"track"`
	Attr  struct {
		Page       string `json:"page"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

func (r RecentTracks) TotalPages() int {
	value, _ := strconv.Atoi(r.Attr.TotalPages)
	return value
}

func (r RecentTracks) Total() int {
	value, _ := strconv.Atoi(r.Attr.Total)
	return value
}

// GetRecentTracks reads a page of the history (the newest first). from/to
// are unix timestamps, 0 - not limited.
func (c *Client) GetRecentTracks(ctx context.Context, user string, page int, limit int, from int64, to int64) (RecentTracks, error) {
	params := url.Values{}
	params.Set("method", "user.getrecenttracks")
	params.Set("user", user)
	params.Set("api_key", c.ApiKey)
	params.Set("format", "json")
	params.Set("page", strconv.Itoa(page))
	params.Set("limit", strconv.Itoa(limit))
	if from > 0 {
		params.Set("from", strconv.FormatInt(from, 10))
	}
	if to > 0 {
		params.Set("to", strconv.FormatInt(to, 10))
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"?"+params.Encode(), nil)
	if err != nil {
		return RecentTracks{}, err
	}
	request.Header.Set("User-Agent", "open-fm importer")

	response, err := c.HTTP.Do(request)
	if err != nil {
		return RecentTracks{}, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 32<<20))
	if err != nil {
		return RecentTracks{}, err
	}

	var answer struct {
		Error        int           `json:"error"`
		Message      string        `json:"message"`
		RecentTracks *RecentTracks `json:"recenttracks"`
	}
	if err = json.Unmarshal(body, &answer); err != nil {
		return RecentTracks{}, fmt.Errorf("bad answer (http %d): %w", response.StatusCode, err)
	}
	if answer.Error != 0 {
		return RecentTracks{}, &ApiError{Code: answer.Error, Message: answer.Message}
	}
	if answer.RecentTracks == nil {
		return RecentTracks{}, fmt.Errorf("bad answer (http %d): no recenttracks", response.StatusCode)
	}

	return *answer.RecentTracks, nil
}
