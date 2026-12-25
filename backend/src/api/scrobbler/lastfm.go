// Package scrobbler implements the protocols of the scrobblers:
//
//	/2.0/  - the last.fm API (scrobbling, auth and the main user.* methods)
//	/1.2/  - the Audioscrobbler 1.2 submission protocol (mpdscribble & co)
//	/1/    - the ListenBrainz API (submit-listens, validate-token)
//
// The token from the profile page is the last.fm "session key" (sk) and the
// ListenBrainz user token. The last.fm api_key/api_sig are accepted, but not
// checked: there are no registered applications.
package scrobbler

import (
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"openfm/src/core"
	"openfm/src/repo/crud"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
	"openfm/src/services/scrobble_service"
	"openfm/src/services/stats_service"
	"openfm/src/services/token_service"
)

const maxBatch = 50

func handleLastfm(c *gin.Context) {
	if strings.HasPrefix(c.ContentType(), "multipart/") {
		c.Request.ParseMultipartForm(1 << 20)
	} else {
		c.Request.ParseForm()
	}

	method := strings.ToLower(c.Request.Form.Get("method"))
	handler, ok := lastfmMethods[method]
	if !ok {
		if method == "" {
			sendError(c, ErrInvalidMethod, "No method specified.")
		} else {
			sendError(c, ErrInvalidMethod, "Invalid Method - No method with that name in this package")
		}
		return
	}

	handler(c)
}

var lastfmMethods map[string]gin.HandlerFunc

func init() {
	lastfmMethods = map[string]gin.HandlerFunc{
		"auth.getmobilesession":  getMobileSession,
		"auth.gettoken":          getToken,
		"auth.getsession":        getSession,
		"track.scrobble":         withSession(scrobble),
		"track.updatenowplaying": withSession(updateNowPlaying),
		"track.love":             withSession(love(true)),
		"track.unlove":           withSession(love(false)),
		"user.getinfo":           withReader(getUserInfo),
		"user.getrecenttracks":   withReader(getRecentTracks),
		"user.gettopartists":     withReader(getTop("artists")),
		"user.gettopalbums":      withReader(getTop("albums")),
		"user.gettoptracks":      withReader(getTop("tracks")),
	}
}

func param(c *gin.Context, name string) string {
	return strings.TrimSpace(c.Request.Form.Get(name))
}

func internalError(c *gin.Context, err error) {
	log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	sendError(c, ErrTemporary, "There was a temporary error processing your request. Please try again")
}

// withSession checks the sk of the write methods.
func withSession(handler func(*gin.Context, models.User)) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionKey := param(c, "sk")
		if sessionKey == "" {
			sendError(c, ErrInvalidParams, "Invalid parameters - Your request is missing a required parameter (sk)")
			return
		}

		user, _, err := token_service.Authenticate(sessionKey)
		if err != nil {
			if apperr.IsNoRows(err) {
				sendError(c, ErrInvalidSessionKey, "Invalid session key - Please re-authenticate")
			} else {
				internalError(c, err)
			}
			return
		}

		handler(c, user)
	}
}

// withReader authorizes the read methods: by the sk or by a token given as
// the api_key (the statistics are private). The user parameter, when it is
// given, must be the owner of the token.
func withReader(handler func(*gin.Context, models.User)) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User
		var err error = crud.ErrNotFound

		for _, name := range []string{"sk", "api_key"} {
			if value := param(c, name); value != "" {
				if user, _, err = token_service.Authenticate(value); err == nil || !apperr.IsNoRows(err) {
					break
				}
			}
		}

		if err != nil {
			if apperr.IsNoRows(err) {
				sendError(c, ErrInvalidApiKey, "Invalid API key - You must be granted a valid key by open-fm (use a token from the profile)")
			} else {
				internalError(c, err)
			}
			return
		}

		if name := param(c, "user"); name != "" && !strings.EqualFold(name, user.Name) && !strings.EqualFold(name, user.Email) {
			sendError(c, ErrInvalidParams, "User not found")
			return
		}

		handler(c, user)
	}
}

// ---- auth ----

func sessionPayload(user models.User, key string) O {
	return O{{"session", O{{"name", user.Name}, {"key", key}, {"subscriber", 0}}}}
}

func getMobileSession(c *gin.Context) {
	login := param(c, "username")
	password := c.Request.Form.Get("password")

	if login == "" || password == "" {
		sendError(c, ErrInvalidParams, "Invalid parameters - Your request is missing a required parameter (username, password)")
		return
	}

	user, key, err := token_service.MobileSession(login, password, param(c, "api_key"))
	if err != nil {
		if _, ok := apperr.As(err); ok {
			sendError(c, ErrAuthFailed, "Authentication Failed - You do not have permissions to access the service")
		} else {
			internalError(c, err)
		}
		return
	}

	sendOk(c, sessionPayload(user, key))
}

func getToken(c *gin.Context) {
	token, err := token_service.CreateAuthRequest(param(c, "api_key"))
	if err != nil {
		internalError(c, err)
		return
	}

	sendOk(c, O{{"token", token}})
}

func getSession(c *gin.Context) {
	token := param(c, "token")
	if token == "" {
		sendError(c, ErrInvalidParams, "Invalid parameters - Your request is missing a required parameter (token)")
		return
	}

	user, key, err := token_service.ExchangeAuthRequest(token)
	switch {
	case errors.Is(err, token_service.ErrNotApproved):
		sendError(c, ErrUnauthorizedToken, "Unauthorized Token - This token has not been authorized")
	case apperr.IsNoRows(err):
		sendError(c, ErrTokenExpired, "This token has expired")
	case err != nil:
		internalError(c, err)
	default:
		sendOk(c, sessionPayload(user, key))
	}
}

// ---- scrobbling ----

func corrected(value string) O {
	return O{{"corrected", "0"}, {"#text", value}}
}

func trackPayload(info models.TrackInfo, ignoredCode int) O {
	return O{
		{"artist", corrected(info.Artist)},
		{"track", corrected(info.Track)},
		{"album", corrected(info.Album)},
		{"albumArtist", corrected(info.AlbumArtist)},
		{"ignoredMessage", O{{"code", strconv.Itoa(ignoredCode)}, {"#text", scrobble_service.IgnoredMessage(ignoredCode)}}},
	}
}

func trackInfo(c *gin.Context, suffix string) models.TrackInfo {
	duration, _ := strconv.Atoi(param(c, "duration"+suffix))

	// albumArt is not in the last.fm API: the cover of the album, it is stored
	// when the album has none yet
	image := param(c, "albumArt"+suffix)
	if image == "" {
		image = param(c, "image"+suffix)
	}

	return models.TrackInfo{
		Artist:      param(c, "artist"+suffix),
		Track:       param(c, "track"+suffix),
		Album:       param(c, "album"+suffix),
		AlbumArtist: param(c, "albumArtist"+suffix),
		Duration:    duration,
		TrackMbid:   param(c, "mbid"+suffix),
		ImageUrl:    image,
	}
}

func scrobble(c *gin.Context, user models.User) {
	suffixes := make([]string, 0)
	for _, index := range indexes(c.Request.Form, "artist") {
		suffixes = append(suffixes, "["+strconv.Itoa(index)+"]")
	}
	if len(suffixes) == 0 && param(c, "artist") != "" {
		suffixes = append(suffixes, "")
	}

	if len(suffixes) == 0 {
		sendError(c, ErrInvalidParams, "Invalid parameters - Your request is missing a required parameter (artist)")
		return
	}
	if len(suffixes) > maxBatch {
		sendError(c, ErrInvalidParams, "Invalid parameters - Too many scrobbles in one batch (max 50)")
		return
	}

	scrobbles := make([]scrobble_service.Scrobble, 0, len(suffixes))
	timestamps := make([]string, 0, len(suffixes))
	for _, suffix := range suffixes {
		timestamp, err := strconv.ParseInt(param(c, "timestamp"+suffix), 10, 64)
		if err != nil {
			sendError(c, ErrInvalidParams, "Invalid parameters - Your request is missing a required parameter (timestamp"+suffix+")")
			return
		}

		scrobbles = append(scrobbles, scrobble_service.Scrobble{Info: trackInfo(c, suffix), PlayedAt: time.Unix(timestamp, 0)})
		timestamps = append(timestamps, strconv.FormatInt(timestamp, 10))
	}

	results, err := scrobble_service.Submit(user, scrobbles, "lastfm")
	if err != nil {
		internalError(c, err)
		return
	}

	accepted, ignored := 0, 0
	items := make([]O, 0, len(results))
	for i, result := range results {
		if result.IgnoredCode == scrobble_service.IgnoredNone {
			accepted++
		} else {
			ignored++
		}

		item := trackPayload(result.Info, result.IgnoredCode)
		item = append(item, KV{"timestamp", timestamps[i]})
		items = append(items, item)
	}

	var scrobbleValue any = items
	if len(items) == 1 {
		// like last.fm: a single scrobble is an object
		scrobbleValue = items[0]
	}

	sendOk(c, O{{"scrobbles", O{
		{"scrobble", scrobbleValue},
		{"@attr", O{{"accepted", accepted}, {"ignored", ignored}}},
	}}})
}

func updateNowPlaying(c *gin.Context, user models.User) {
	info, code, err := scrobble_service.NowPlaying(user, trackInfo(c, ""))
	if err != nil {
		internalError(c, err)
		return
	}

	sendOk(c, O{{"nowplaying", trackPayload(info, code)}})
}

func love(loved bool) func(*gin.Context, models.User) {
	return func(c *gin.Context, user models.User) {
		err := scrobble_service.Love(user, param(c, "artist"), param(c, "track"), loved)
		if _, ok := apperr.As(err); ok {
			sendError(c, ErrInvalidParams, "Invalid parameters - Your request is missing a required parameter (artist, track)")
			return
		}
		if err != nil {
			internalError(c, err)
			return
		}

		sendOk(c, O{})
	}
}

// ---- reading ----

func images(url string) []O {
	result := make([]O, 0, 4)
	for _, size := range []string{"small", "medium", "large", "extralarge"} {
		result = append(result, O{{"size", size}, {"#text", url}})
	}

	return result
}

func listParams(c *gin.Context, defaultLimit int) (int, int) {
	limit, err := strconv.Atoi(param(c, "limit"))
	if err != nil || limit < 1 {
		limit = defaultLimit
	}
	if limit > 1000 {
		limit = 1000
	}

	page, err := strconv.Atoi(param(c, "page"))
	if err != nil || page < 1 {
		page = 1
	}

	return limit, page
}

func listAttr(user models.User, page int, limit int, total int) O {
	return O{
		{"user", user.Name},
		{"page", strconv.Itoa(page)},
		{"perPage", strconv.Itoa(limit)},
		{"totalPages", strconv.Itoa((total + limit - 1) / limit)},
		{"total", strconv.Itoa(total)},
	}
}

func getUserInfo(c *gin.Context, user models.User) {
	count, err := crud.CountScrobbles(core.DB, user.Id)
	if err != nil {
		internalError(c, err)
		return
	}

	sendOk(c, O{{"user", O{
		{"name", user.Name},
		{"realname", ""},
		{"url", ""},
		{"image", images("")},
		{"country", ""},
		{"playcount", strconv.Itoa(count)},
		{"subscriber", "0"},
		{"type", "user"},
		{"registered", O{
			{"unixtime", strconv.FormatInt(user.CreatedAt.Unix(), 10)},
			{"#text", strconv.FormatInt(user.CreatedAt.Unix(), 10)},
		}},
	}}})
}

func playPayload(play models.Play) O {
	item := O{
		{"artist", O{{"mbid", ""}, {"#text", play.Artist}}},
		{"streamable", "0"},
		{"image", images(play.ImageUrl)},
		{"mbid", ""},
		{"album", O{{"mbid", ""}, {"#text", play.Album}}},
		{"name", play.Track},
		{"loved", map[bool]string{true: "1", false: "0"}[play.Loved]},
		{"url", ""},
	}

	if play.NowPlaying {
		item = append(O{{"@attr", O{{"nowplaying", "true"}}}}, item...)
	} else if play.PlayedAt != nil {
		item = append(item, KV{"date", O{
			{"uts", strconv.FormatInt(play.PlayedAt.Unix(), 10)},
			{"#text", play.PlayedAt.UTC().Format("02 Jan 2006, 15:04")},
		}})
	}

	return item
}

func unixParam(c *gin.Context, name string) time.Time {
	value, err := strconv.ParseInt(param(c, name), 10, 64)
	if err != nil || value <= 0 {
		return time.Time{}
	}

	return time.Unix(value, 0)
}

func getRecentTracks(c *gin.Context, user models.User) {
	limit, page := listParams(c, 50)

	plays, total, err := crud.GetPlays(core.DB, user.Id, unixParam(c, "from"), unixParam(c, "to"), limit, (page-1)*limit)
	if err != nil {
		internalError(c, err)
		return
	}

	items := make([]O, 0, len(plays)+1)
	if page == 1 && param(c, "to") == "" {
		nowPlaying, err := crud.GetNowPlaying(core.DB, user.Id, time.Now())
		if err != nil {
			internalError(c, err)
			return
		}
		if nowPlaying != nil {
			items = append(items, playPayload(*nowPlaying))
		}
	}
	for _, play := range plays {
		items = append(items, playPayload(play))
	}

	sendOk(c, O{{"recenttracks", O{
		{"track", items},
		{"@attr", listAttr(user, page, limit, total)},
	}}})
}

func getTop(kind string) func(*gin.Context, models.User) {
	root, element := "top"+kind, strings.TrimSuffix(kind, "s")

	return func(c *gin.Context, user models.User) {
		limit, page := listParams(c, 50)

		top, total, err := stats_service.GetTop(user, kind, param(c, "period"), page, limit)
		if err != nil {
			if _, ok := apperr.As(err); ok {
				sendError(c, ErrInvalidParams, "Invalid parameters - Unknown period")
			} else {
				internalError(c, err)
			}
			return
		}

		items := make([]O, 0, len(top))
		for _, item := range top {
			entry := O{
				{"@attr", O{{"rank", strconv.Itoa(item.Rank)}}},
				{"name", item.Name},
				{"playcount", strconv.Itoa(item.Count)},
				{"mbid", ""},
				{"url", ""},
			}
			if kind != "artists" {
				entry = append(entry, KV{"artist", O{{"name", item.Artist}, {"mbid", ""}, {"url", ""}}})
			}
			entry = append(entry, KV{"image", images(item.ImageUrl)})
			items = append(items, entry)
		}

		sendOk(c, O{{root, O{
			{element, items},
			{"@attr", listAttr(user, page, limit, total)},
		}}})
	}
}
