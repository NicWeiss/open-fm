package api

import (
	"github.com/gin-gonic/gin"

	"openfm/src/api/scrobbler"
	v1 "openfm/src/api/v1/endpoints"
)

var Prefix = "/api/v1"

func InitApi(router *gin.Engine) {
	apiRouter := router.Group(Prefix)
	{
		v1.DefineAuth(apiRouter)
		v1.DefineUsers(apiRouter)
		v1.DefineStats(apiRouter)
		v1.DefineImports(apiRouter)
		v1.DefineLastfmAuth(apiRouter)
	}

	// the protocols of the scrobblers
	scrobbler.Define(router)
}
