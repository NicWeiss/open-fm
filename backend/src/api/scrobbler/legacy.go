package scrobbler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"openfm/src/core"
	"openfm/src/repo/models"
	"openfm/src/services/apperr"
	"openfm/src/services/scrobble_service"
	"openfm/src/services/token_service"
)

// Audioscrobbler 1.2: http://www.audioscrobbler.net/development/protocol/
//
//	GET  /1.2/?hs=true&p=1.2.1&c=..&v=..&u=<user>&t=<unix>&a=md5(md5(<token>)+t)
//	POST /1.2/np      s, a, t, b, l, n, m
//	POST /1.2/submit  s, a[i], t[i], i[i], o[i], r[i], l[i], b[i], n[i], m[i]
//
// The password of the protocol is an API token of the profile.

func plain(c *gin.Context, text string) {
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(text+"\n"))
}

func legacyBase(c *gin.Context) string {
	if core.Cfg.PublicURL != "" {
		return core.Cfg.PublicURL
	}

	protocol := "http"
	if c.Request.TLS != nil {
		protocol = "https"
	}
	if forwarded := c.GetHeader("X-Forwarded-Proto"); forwarded != "" {
		protocol = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}

	host := c.Request.Host
	if forwarded := c.GetHeader("X-Forwarded-Host"); forwarded != "" {
		host = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}

	return protocol + "://" + host
}

func legacyHandshake(c *gin.Context) {
	if c.Query("hs") != "true" {
		plain(c, "open-fm: Audioscrobbler 1.2 endpoint")
		return
	}

	login, timestamp, auth := c.Query("u"), c.Query("t"), c.Query("a")
	if login == "" || timestamp == "" || auth == "" {
		plain(c, "FAILED Missing parameters")
		return
	}

	if unix, err := strconv.ParseInt(timestamp, 10, 64); err != nil || abs(time.Now().Unix()-unix) > 24*3600 {
		plain(c, "BADTIME")
		return
	}

	user, token, err := token_service.LegacyAuthenticate(login, timestamp, auth)
	if err != nil {
		if apperr.IsNoRows(err) {
			plain(c, "BADAUTH")
		} else {
			plain(c, "FAILED Internal error")
		}
		return
	}

	session, err := token_service.CreateLegacySession(user, token)
	if err != nil {
		plain(c, "FAILED Internal error")
		return
	}

	base := legacyBase(c)
	plain(c, "OK\n"+session+"\n"+base+"/1.2/np\n"+base+"/1.2/submit")
}

func abs(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}

func legacyUser(c *gin.Context) (models.User, bool) {
	c.Request.ParseForm()

	user, err := token_service.GetUserByLegacySession(c.Request.PostForm.Get("s"))
	if err != nil {
		if apperr.IsNoRows(err) {
			plain(c, "BADSESSION")
		} else {
			plain(c, "FAILED Internal error")
		}
		return models.User{}, false
	}

	return user, true
}

func legacyInfo(form func(string) string, suffix string) models.TrackInfo {
	duration, _ := strconv.Atoi(form("l" + suffix))

	return models.TrackInfo{
		Artist:    form("a" + suffix),
		Track:     form("t" + suffix),
		Album:     form("b" + suffix),
		Duration:  duration,
		TrackMbid: form("m" + suffix),
	}
}

func legacyNowPlaying(c *gin.Context) {
	user, ok := legacyUser(c)
	if !ok {
		return
	}

	if _, _, err := scrobble_service.NowPlaying(user, legacyInfo(c.Request.PostForm.Get, "")); err != nil {
		plain(c, "FAILED Internal error")
		return
	}

	plain(c, "OK")
}

func legacySubmit(c *gin.Context) {
	user, ok := legacyUser(c)
	if !ok {
		return
	}

	form := c.Request.PostForm.Get
	scrobbles := make([]scrobble_service.Scrobble, 0)
	loved := make([]models.TrackInfo, 0)

	for _, index := range indexes(c.Request.PostForm, "a") {
		suffix := "[" + strconv.Itoa(index) + "]"

		rating := strings.ToUpper(form("r" + suffix))
		if rating == "B" || rating == "S" {
			continue // banned or skipped
		}

		timestamp, err := strconv.ParseInt(form("i"+suffix), 10, 64)
		if err != nil {
			plain(c, "FAILED Bad timestamp "+suffix)
			return
		}

		info := legacyInfo(form, suffix)
		scrobbles = append(scrobbles, scrobble_service.Scrobble{Info: info, PlayedAt: time.Unix(timestamp, 0)})
		if rating == "L" {
			loved = append(loved, info)
		}
	}

	if len(scrobbles) > maxBatch {
		plain(c, "FAILED Too many scrobbles")
		return
	}

	if _, err := scrobble_service.Submit(user, scrobbles, "audioscrobbler"); err != nil {
		plain(c, "FAILED Internal error")
		return
	}
	for _, info := range loved {
		scrobble_service.Love(user, info.Artist, info.Track, true)
	}

	plain(c, "OK")
}
