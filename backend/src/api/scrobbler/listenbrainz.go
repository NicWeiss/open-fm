package scrobbler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"openfm/src/repo/models"
	"openfm/src/services/apperr"
	"openfm/src/services/scrobble_service"
	"openfm/src/services/token_service"
)

// ListenBrainz API: https://listenbrainz.readthedocs.io/en/latest/users/api/
// The user token is an API token of the profile.

func lbError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"code": status, "error": message})
}

func lbToken(c *gin.Context) string {
	header := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(header) > 6 && strings.EqualFold(header[:6], "token ") {
		return strings.TrimSpace(header[6:])
	}
	if len(header) > 7 && strings.EqualFold(header[:7], "bearer ") {
		return strings.TrimSpace(header[7:])
	}

	return c.Query("token")
}

func lbValidateToken(c *gin.Context) {
	user, _, err := token_service.Authenticate(lbToken(c))
	if err != nil {
		if !apperr.IsNoRows(err) {
			lbError(c, http.StatusInternalServerError, "Internal server error")
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Token invalid.", "valid": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Token valid.", "valid": true, "user_name": user.Name})
}

type lbListen struct {
	ListenedAt    *int64 `json:"listened_at"`
	TrackMetadata struct {
		ArtistName     string         `json:"artist_name"`
		TrackName      string         `json:"track_name"`
		ReleaseName    string         `json:"release_name"`
		AdditionalInfo map[string]any `json:"additional_info"`
	} `json:"track_metadata"`
}

type lbSubmission struct {
	ListenType string     `json:"listen_type"`
	Payload    []lbListen `json:"payload"`
}

func infoString(info map[string]any, keys ...string) string {
	for _, key := range keys {
		switch value := info[key].(type) {
		case string:
			if value != "" {
				return value
			}
		case []any:
			if len(value) > 0 {
				if first, ok := value[0].(string); ok {
					return first
				}
			}
		}
	}

	return ""
}

func infoNumber(info map[string]any, key string) float64 {
	switch value := info[key].(type) {
	case float64:
		return value
	case json.Number:
		number, _ := value.Float64()
		return number
	}

	return 0
}

func (l lbListen) info() models.TrackInfo {
	additional := l.TrackMetadata.AdditionalInfo
	duration := int(infoNumber(additional, "duration"))
	if milliseconds := infoNumber(additional, "duration_ms"); milliseconds > 0 {
		duration = int(milliseconds / 1000)
	}

	return models.TrackInfo{
		Artist:      l.TrackMetadata.ArtistName,
		Track:       l.TrackMetadata.TrackName,
		Album:       l.TrackMetadata.ReleaseName,
		AlbumArtist: infoString(additional, "release_artist_name", "album_artist", "albumartist"),
		Duration:    duration,
		TrackMbid:   infoString(additional, "recording_mbid"),
		ArtistMbid:  infoString(additional, "artist_mbids"),
		AlbumMbid:   infoString(additional, "release_mbid"),
		// not in the ListenBrainz API: the cover of the album
		ImageUrl: infoString(additional, "release_cover_url", "cover_art_url", "album_art_url"),
	}
}

func lbSubmitListens(c *gin.Context) {
	user, _, err := token_service.Authenticate(lbToken(c))
	if err != nil {
		if apperr.IsNoRows(err) {
			lbError(c, http.StatusUnauthorized, "Invalid authorization token.")
		} else {
			lbError(c, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	var submission lbSubmission
	if err := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)).Decode(&submission); err != nil {
		lbError(c, http.StatusBadRequest, "Cannot parse JSON document")
		return
	}

	switch submission.ListenType {
	case "playing_now":
		if len(submission.Payload) != 1 {
			lbError(c, http.StatusBadRequest, "JSON document must contain exactly one listen for playing_now")
			return
		}
		if _, _, err := scrobble_service.NowPlaying(user, submission.Payload[0].info()); err != nil {
			lbError(c, http.StatusInternalServerError, "Internal server error")
			return
		}

	case "single", "import":
		if len(submission.Payload) == 0 {
			lbError(c, http.StatusBadRequest, "JSON document does not contain any listens")
			return
		}
		if submission.ListenType == "single" && len(submission.Payload) != 1 {
			lbError(c, http.StatusBadRequest, "JSON document must contain exactly one listen for single")
			return
		}

		scrobbles := make([]scrobble_service.Scrobble, 0, len(submission.Payload))
		for _, listen := range submission.Payload {
			if listen.ListenedAt == nil {
				lbError(c, http.StatusBadRequest, "JSON document must contain listened_at")
				return
			}
			scrobbles = append(scrobbles, scrobble_service.Scrobble{Info: listen.info(), PlayedAt: time.Unix(*listen.ListenedAt, 0)})
		}

		if _, err := scrobble_service.Submit(user, scrobbles, "listenbrainz"); err != nil {
			lbError(c, http.StatusInternalServerError, "Internal server error")
			return
		}

	default:
		lbError(c, http.StatusBadRequest, "JSON document has invalid listen_type")
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func Define(router *gin.Engine) {
	for _, path := range []string{"/2.0", "/2.0/"} {
		router.GET(path, handleLastfm)
		router.POST(path, handleLastfm)
	}

	router.GET("/1.2/", legacyHandshake)
	router.POST("/1.2/np", legacyNowPlaying)
	router.POST("/1.2/submit", legacySubmit)

	router.GET("/1/validate-token", lbValidateToken)
	router.POST("/1/submit-listens", lbSubmitListens)
}
