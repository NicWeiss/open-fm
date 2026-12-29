package endpoints

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"openfm/src/api/api_utils"
	"openfm/src/api/v1/schemas"
	"openfm/src/repo/models"
	"openfm/src/services/cover_service"
	"openfm/src/services/scrobble_service"
	"openfm/src/services/stats_service"
	"openfm/src/utils/decorators"
)

func getOverview(c *gin.Context, user models.User) {
	overview, err := stats_service.GetOverview(user)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, overview)
}

func getRecent(c *gin.Context, user models.User) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}

	recent, err := stats_service.GetRecent(user, limit)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, recent)
}

// parseDay reads a YYYY-MM-DD date in the time zone of the user.
func parseDay(value string, user models.User) (time.Time, bool) {
	if value == "" {
		return time.Time{}, true
	}

	day, err := time.ParseInLocation("2006-01-02", value, user.Location())
	return day, err == nil
}

func getHistory(c *gin.Context, user models.User) {
	page, perPage := api_utils.Pagination(c, 50, 200)

	from, okFrom := parseDay(c.Query("from"), user)
	to, okTo := parseDay(c.Query("to"), user)
	if !okFrom || !okTo {
		api_utils.SendApiError(c, http.StatusUnprocessableEntity, "Bad date, use YYYY-MM-DD")
		return
	}
	if !to.IsZero() {
		to = to.AddDate(0, 0, 1) // the day is included
	}

	plays, total, err := stats_service.GetHistory(user, from, to, page, perPage)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, api_utils.NewPage(plays, page, perPage, total))
}

func getTop(c *gin.Context, user models.User) {
	page, perPage := api_utils.Pagination(c, 50, 200)

	items, total, err := stats_service.GetTop(user, c.Param("kind"), c.DefaultQuery("period", "7day"), page, perPage)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, api_utils.NewPage(items, page, perPage, total))
}

func getWeekly(c *gin.Context, user models.User) {
	report, err := stats_service.GetWeeklyReport(user, c.Query("week"))
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, report)
}

func getYearly(c *gin.Context, user models.User) {
	report, err := stats_service.GetYearlyReport(user, c.Query("year"))
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, report)
}

func deleteScrobble(c *gin.Context, user models.User) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		api_utils.SendApiError(c, http.StatusNotFound, "Not found")
		return
	}

	if err = scrobble_service.Delete(user, id); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

func loveTrack(c *gin.Context, user models.User) {
	var params schemas.LoveParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	if err := scrobble_service.LoveById(user, params.TrackId, params.Loved); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

func getCoverStats(c *gin.Context, user models.User) {
	stats, err := cover_service.Stats()
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, stats)
}

func DefineStats(router *gin.RouterGroup) {
	router.GET("/stats/covers", decorators.WithUser(getCoverStats))
	router.GET("/stats/overview", decorators.WithUser(getOverview))
	router.GET("/stats/recent", decorators.WithUser(getRecent))
	router.GET("/stats/history", decorators.WithUser(getHistory))
	router.GET("/stats/top/:kind", decorators.WithUser(getTop))
	router.GET("/stats/weekly", decorators.WithUser(getWeekly))
	router.GET("/stats/yearly", decorators.WithUser(getYearly))
	router.DELETE("/scrobbles/:id", decorators.WithUser(deleteScrobble))
	router.POST("/tracks/love", decorators.WithUser(loveTrack))
}
