package endpoints

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"openfm/src/api/api_utils"
	"openfm/src/api/v1/schemas"
	"openfm/src/repo/models"
	"openfm/src/services/token_service"
	"openfm/src/utils/decorators"
)

// The page /api/auth of the frontend approves the applications which use the
// last.fm authorization (auth.getToken + auth.getSession).

func getAuthRequest(c *gin.Context, user models.User) {
	request, err := token_service.GetAuthRequest(c.Param("token"))
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"api_key":   request.ApiKey,
		"approved":  request.ApprovedAt != nil,
		"expire_at": request.ExpireAt,
	})
}

func approveAuthRequest(c *gin.Context, user models.User) {
	if err := token_service.ApproveAuthRequest(user, c.Param("token")); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

// approveWebAuth is the web flow: /api/auth?api_key=...&cb=... The approved
// token is given to the callback, the application exchanges it with auth.getSession.
func approveWebAuth(c *gin.Context, user models.User) {
	var params schemas.WebAuthParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	callback, err := url.Parse(strings.TrimSpace(params.Cb))
	if err != nil || callback.Host == "" || (callback.Scheme != "http" && callback.Scheme != "https") {
		api_utils.SendApiError(c, http.StatusUnprocessableEntity, "Bad callback url")
		return
	}

	token, err := token_service.CreateAuthRequest(params.ApiKey)
	if err == nil {
		err = token_service.ApproveAuthRequest(user, token)
	}
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	query := callback.Query()
	query.Set("token", token)
	callback.RawQuery = query.Encode()

	c.JSON(http.StatusOK, gin.H{"redirect": callback.String()})
}

func DefineLastfmAuth(router *gin.RouterGroup) {
	router.GET("/lastfm-auth/:token", decorators.WithUser(getAuthRequest))
	router.POST("/lastfm-auth/:token/approve", decorators.WithUser(approveAuthRequest))
	router.POST("/lastfm-auth-web", decorators.WithUser(approveWebAuth))
}
