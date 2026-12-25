package endpoints

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"openfm/src/api/api_utils"
	"openfm/src/api/v1/schemas"
	"openfm/src/services/auth_service"
	"openfm/src/services/session_service"
	"openfm/src/services/user_service"
)

func login(c *gin.Context) {
	var params schemas.LoginParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	user, err := user_service.GetByPasswordAndEmail(params.Password, params.Email)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	session, err := session_service.SetSession(user.Id, params.Client)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, schemas.SessionResponse{Session: session})
}

func logout(c *gin.Context) {
	if session := c.GetHeader("Session"); session != "" {
		if err := session_service.Logout(session); err != nil {
			api_utils.HandleError(c, err)
			return
		}
	}

	api_utils.SendStatusOk(c)
}

func signUp(c *gin.Context) {
	var params schemas.SignUpParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	if err := auth_service.VerifyCodeAndEmail(params.Code, params.Email); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	user, err := user_service.Register(params.Name, params.Email, params.Password, params.Timezone)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	auth_service.ClearRegCode(params.Code, params.Email)

	session, err := session_service.SetSession(user.Id, params.Client)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, schemas.SessionResponse{Session: session})
}

func getCode(c *gin.Context) {
	var params schemas.CodeRequestParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	if err := auth_service.SendVerifyCode(params.Email); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

func restore(c *gin.Context) {
	var params schemas.RestoreParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	protocol, domain := PublicAddress(c)
	if err := auth_service.SendRestoreCode(protocol, domain, params.Email); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

func verifyRestoreCode(c *gin.Context) {
	var params schemas.RestoreVerifyCodeParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	if _, err := auth_service.VerifyRestoreCode(params.Code); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

func restorePassword(c *gin.Context) {
	var params schemas.RestorePasswordParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	regCode, err := auth_service.VerifyRestoreCode(params.Code)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	if err = user_service.ChangePasswordByEmail(regCode.Email, params.Password); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	auth_service.ClearRegCode(params.Code, regCode.Email)
	api_utils.SendStatusOk(c)
}

func DefineAuth(router *gin.RouterGroup) {
	router.POST("/auth/login", login)
	router.POST("/auth/logout", logout)
	router.POST("/auth/sign_up", signUp)
	router.POST("/auth/get_code", getCode)
	router.POST("/auth/restore", restore)
	router.POST("/auth/restore/verify-restore-code", verifyRestoreCode)
	router.POST("/auth/restore/restore-password", restorePassword)
}
