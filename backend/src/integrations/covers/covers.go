// Package covers looks for the album covers in the free sources:
//
//	Cover Art Archive - by the MusicBrainz id of the release (it comes from last.fm)
//	iTunes Search API - by the artist and the album name
//	MusicBrainz       - search of the release group, the image is from Cover Art Archive
//
// Every source has its own rate limit; the limits of the services are
// respected (MusicBrainz: 1 request per second, iTunes: about 20 per minute).
package covers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const userAgent = "open-fm/1.2 ( self-hosted scrobbler )"

// ErrLimited: the source asks to slow down, the album should be retried later.
var ErrLimited = errors.New("rate limited")

type limiter struct {
	mu    sync.Mutex
	every time.Duration
	next  time.Time
}

func (l *limiter) wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	start := l.next
	if start.Before(now) {
		start = now
	}
	l.next = start.Add(l.every)
	l.mu.Unlock()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Until(start)):
		return nil
	}
}

// paused tells that the source has asked to slow down and is still waiting.
func (l *limiter) paused() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	return time.Until(l.next) > 5*time.Second
}

// pause delays the next requests of the source (after 429/503).
func (l *limiter) pause(duration time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if until := time.Now().Add(duration); until.After(l.next) {
		l.next = until
	}
}

type Client struct {
	HTTP *http.Client

	caa         *limiter
	itunes      *limiter
	musicbrainz *limiter

	// the addresses can be changed by the tests
	CAAURL         string
	ITunesURL      string
	MusicBrainzURL string
}

func NewClient() *Client {
	return &Client{
		HTTP: &http.Client{
			Timeout: 20 * time.Second,
			// the redirect of Cover Art Archive is the answer itself
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		caa:            &limiter{every: 300 * time.Millisecond},
		itunes:         &limiter{every: 3200 * time.Millisecond},
		musicbrainz:    &limiter{every: 1100 * time.Millisecond},
		CAAURL:         "https://coverartarchive.org",
		ITunesURL:      "https://itunes.apple.com",
		MusicBrainzURL: "https://musicbrainz.org",
	}
}

func (c *Client) request(ctx context.Context, rate *limiter, method string, address string) (*http.Response, error) {
	if err := rate.wait(ctx); err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, method, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")

	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, err
	}

	if response.StatusCode == http.StatusTooManyRequests || response.StatusCode == http.StatusServiceUnavailable ||
		response.StatusCode == http.StatusForbidden {
		response.Body.Close()
		rate.pause(time.Minute)
		return nil, fmt.Errorf("%w: http %d", ErrLimited, response.StatusCode)
	}

	return response, nil
}

func (c *Client) getJson(ctx context.Context, rate *limiter, address string, destination any) error {
	response, err := c.request(ctx, rate, http.MethodGet, address)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("http %d", response.StatusCode)
	}

	return json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(destination)
}

// caaExists checks that the front cover exists (kind: release or release-group).
func (c *Client) caaExists(ctx context.Context, kind string, mbid string) (string, bool, error) {
	address := fmt.Sprintf("%s/%s/%s/front-500", c.CAAURL, kind, url.PathEscape(mbid))

	response, err := c.request(ctx, c.caa, http.MethodHead, address)
	if err != nil {
		return "", false, err
	}
	response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK, http.StatusFound, http.StatusTemporaryRedirect, http.StatusMovedPermanently, http.StatusSeeOther:
		// the address of the archive is stable, it redirects to the image
		return address, true, nil
	case http.StatusNotFound, http.StatusBadRequest:
		return "", false, nil
	}

	return "", false, fmt.Errorf("cover art archive: http %d", response.StatusCode)
}

// FromCoverArtArchive looks for the cover by the MusicBrainz id of the album.
func (c *Client) FromCoverArtArchive(ctx context.Context, mbid string) (string, error) {
	mbid = strings.TrimSpace(mbid)
	if mbid == "" {
		return "", nil
	}

	// last.fm gives the id of the release, sometimes of the release group
	for _, kind := range []string{"release", "release-group"} {
		address, found, err := c.caaExists(ctx, kind, mbid)
		if err != nil || found {
			return address, err
		}
	}

	return "", nil
}

type itunesItem struct {
	ArtistName     string `json:"artistName"`
	CollectionName string `json:"collectionName"`
	ArtworkUrl100  string `json:"artworkUrl100"`
}

func (c *Client) searchITunes(ctx context.Context, params url.Values, matches func(itunesItem) bool) (string, error) {
	var answer struct {
		Results []itunesItem `json:"results"`
	}
	if err := c.getJson(ctx, c.itunes, c.ITunesURL+"/search?"+params.Encode(), &answer); err != nil {
		return "", err
	}

	for _, item := range answer.Results {
		if item.ArtworkUrl100 != "" && matches(item) {
			return strings.Replace(item.ArtworkUrl100, "100x100bb", "600x600bb", 1), nil
		}
	}

	return "", nil
}

// FromITunes looks for the album in the iTunes store.
func (c *Client) FromITunes(ctx context.Context, artist string, title string) (string, error) {
	params := url.Values{}
	params.Set("entity", "album")
	params.Set("limit", "10")
	params.Set("term", artist+" "+title)

	return c.searchITunes(ctx, params, func(item itunesItem) bool {
		return SameArtist(item.ArtistName, artist) && SameTitle(item.CollectionName, title)
	})
}

// FromITunesSongs is the relaxed search: some albums are found only by
// their tracks, the cover is taken from the album of the track.
func (c *Client) FromITunesSongs(ctx context.Context, artist string, title string) (string, error) {
	params := url.Values{}
	params.Set("entity", "song")
	params.Set("limit", "25")
	params.Set("term", artist+" "+title)

	return c.searchITunes(ctx, params, func(item itunesItem) bool {
		return SameArtist(item.ArtistName, artist) && SimilarTitle(item.CollectionName, title)
	})
}

// FromITunesArtist is the relaxed search among all the albums of the artist.
func (c *Client) FromITunesArtist(ctx context.Context, artist string, title string) (string, error) {
	params := url.Values{}
	params.Set("entity", "album")
	params.Set("attribute", "artistTerm")
	params.Set("limit", "200")
	params.Set("term", artist)

	return c.searchITunes(ctx, params, func(item itunesItem) bool {
		return SameArtist(item.ArtistName, artist) && SimilarTitle(item.CollectionName, title)
	})
}

// lucene escapes a value for the query of the MusicBrainz search.
func lucene(value string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value)
}

type releaseGroup struct {
	Id           string `json:"id"`
	Title        string `json:"title"`
	Score        int    `json:"score"`
	ArtistCredit []struct {
		Name string `json:"name"`
	} `json:"artist-credit"`
}

func (g releaseGroup) artist() string {
	names := make([]string, 0, len(g.ArtistCredit))
	for _, credit := range g.ArtistCredit {
		names = append(names, credit.Name)
	}

	return strings.Join(names, ", ")
}

func (c *Client) searchMusicBrainz(ctx context.Context, query string, matches func(releaseGroup) bool) (string, error) {
	// the service is often busy: do not wait for it, the album is checked later
	if c.musicbrainz.paused() {
		return "", ErrLimited
	}

	params := url.Values{}
	params.Set("fmt", "json")
	params.Set("limit", "10")
	params.Set("query", query)

	var answer struct {
		ReleaseGroups []releaseGroup `json:"release-groups"`
	}
	if err := c.getJson(ctx, c.musicbrainz, c.MusicBrainzURL+"/ws/2/release-group/?"+params.Encode(), &answer); err != nil {
		return "", err
	}

	for _, group := range answer.ReleaseGroups {
		if !matches(group) {
			continue
		}

		address, found, err := c.caaExists(ctx, "release-group", group.Id)
		if err != nil || found {
			return address, err
		}
	}

	return "", nil
}

// FromMusicBrainz finds the release group by the names and takes its cover
// from Cover Art Archive.
func (c *Client) FromMusicBrainz(ctx context.Context, artist string, title string) (string, error) {
	query := fmt.Sprintf(`releasegroup:"%s" AND artist:"%s"`, lucene(title), lucene(artist))

	return c.searchMusicBrainz(ctx, query, func(group releaseGroup) bool {
		return group.Score >= 90 && SameTitle(group.Title, title) && SameArtist(group.artist(), artist)
	})
}

// FromMusicBrainzRelaxed searches by the album name only (the artist can be
// written differently) and compares the names softly.
func (c *Client) FromMusicBrainzRelaxed(ctx context.Context, artist string, title string) (string, error) {
	query := fmt.Sprintf(`releasegroup:"%s"`, lucene(title))

	return c.searchMusicBrainz(ctx, query, func(group releaseGroup) bool {
		return group.Score >= 80 && SimilarTitle(group.Title, title) && SameArtist(group.artist(), artist)
	})
}
