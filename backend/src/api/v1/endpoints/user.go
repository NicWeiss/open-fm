package endpoints

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openfm/src/api/api_utils"
	"openfm/src/api/v1/schemas"
	"openfm/src/core"
	"openfm/src/repo/models"
	"openfm/src/services/token_service"
	"openfm/src/services/user_service"
	"openfm/src/utils/decorators"
)

func getMe(c *gin.Context, user models.User) {
	c.JSON(http.StatusOK, user)
}

func updateMe(c *gin.Context, user models.User) {
	var params schemas.ProfileParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	updated, err := user_service.UpdateProfile(user, params.Name, params.Timezone)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func changePassword(c *gin.Context, user models.User) {
	var params schemas.PasswordParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	if err := user_service.ChangePassword(user, params.CurrentPassword, params.NewPassword); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

func getTokens(c *gin.Context, user models.User) {
	tokens, err := token_service.List(user)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, tokens)
}

func createToken(c *gin.Context, user models.User) {
	var params schemas.TokenParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	token, record, err := token_service.Create(user, params.Name, "")
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, schemas.CreatedTokenResponse{Token: token, Record: record})
}

func revokeToken(c *gin.Context, user models.User) {
	id, ok := pathId(c)
	if !ok {
		return
	}

	if err := token_service.Revoke(user, id); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

func deleteToken(c *gin.Context, user models.User) {
	id, ok := pathId(c)
	if !ok {
		return
	}

	if err := token_service.Delete(user, id); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

// getInfo tells the frontend how the service is set up.
func getInfo(c *gin.Context) {
	base := PublicURL(c)

	c.JSON(http.StatusOK, gin.H{
		"sign_up_disabled":   core.Cfg.DisableSignUp,
		"has_lastfm_api_key": core.Cfg.LastfmApiKey != "",
		"public_url":         base,
		"endpoints": gin.H{
			"lastfm":         base + "/2.0/",
			"audioscrobbler": base + "/1.2/",
			"listenbrainz":   base + "/1/",
			"auth":           base + "/api/auth/",
		},
	})
}

func DefineUsers(router *gin.RouterGroup) {
	router.GET("/info", getInfo)
	router.GET("/user/me", decorators.WithUser(getMe))
	router.PATCH("/user/me", decorators.WithUser(updateMe))
	router.POST("/user/me/password", decorators.WithUser(changePassword))
	router.GET("/user/tokens", decorators.WithUser(getTokens))
	router.POST("/user/tokens", decorators.WithUser(createToken))
	router.POST("/user/tokens/:id/revoke", decorators.WithUser(revokeToken))
	router.DELETE("/user/tokens/:id", decorators.WithUser(deleteToken))
}
