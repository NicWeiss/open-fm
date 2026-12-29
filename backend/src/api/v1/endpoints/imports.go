package endpoints

import (
	"io"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"openfm/src/api/api_utils"
	"openfm/src/api/v1/schemas"
	"openfm/src/repo/models"
	"openfm/src/services/import_service"
	"openfm/src/utils/decorators"
)

func getImports(c *gin.Context, user models.User) {
	jobs, err := import_service.List(user)
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, jobs)
}

func startLastfmImport(c *gin.Context, user models.User) {
	var params schemas.LastfmImportParams
	if !api_utils.BindJSON(c, &params) {
		return
	}

	job, err := import_service.StartLastfm(user, import_service.LastfmParams{
		LastfmUser: params.LastfmUser,
		ApiKey:     params.ApiKey,
		ApiUrl:     params.ApiUrl,
		OnlyNew:    params.OnlyNew,
	})
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, job)
}

func importFile(c *gin.Context, user models.User) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		api_utils.SendApiError(c, http.StatusUnprocessableEntity, "File is required")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, import_service.MaxFileSize+1))
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}
	if len(data) > import_service.MaxFileSize {
		api_utils.SendApiError(c, http.StatusUnprocessableEntity, "File is too big")
		return
	}

	job, err := import_service.ImportFile(user, filepath.Base(header.Filename), data, c.PostForm("target"))
	if err != nil {
		api_utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, job)
}

func cancelImport(c *gin.Context, user models.User) {
	id, ok := pathId(c)
	if !ok {
		return
	}

	if err := import_service.Cancel(user, id); err != nil {
		api_utils.HandleError(c, err)
		return
	}

	api_utils.SendStatusOk(c)
}

func DefineImports(router *gin.RouterGroup) {
	router.GET("/imports", decorators.WithUser(getImports))
	router.POST("/imports/lastfm", decorators.WithUser(startLastfmImport))
	router.POST("/imports/file", decorators.WithUser(importFile))
	router.POST("/imports/:id/cancel", decorators.WithUser(cancelImport))
}
