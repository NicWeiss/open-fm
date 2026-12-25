package endpoints

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"openfm/src/api/api_utils"
	"openfm/src/core"
)

// pathId reads the :id path parameter.
func pathId(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		api_utils.SendApiError(c, http.StatusNotFound, "Not found")
		return 0, false
	}

	return id, true
}

// PublicAddress returns protocol and domain of the site.
func PublicAddress(c *gin.Context) (string, string) {
	if core.Cfg.PublicURL != "" {
		if parsed, err := url.Parse(core.Cfg.PublicURL); err == nil && parsed.Host != "" {
			return parsed.Scheme, parsed.Host
		}
	}

	protocol := "http"
	if c.Request.TLS != nil {
		protocol = "https"
	}
	if forwarded := c.GetHeader("X-Forwarded-Proto"); forwarded != "" {
		protocol = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}

	domain := c.Request.Host
	if forwarded := c.GetHeader("X-Forwarded-Host"); forwarded != "" {
		domain = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}

	return protocol, domain
}

func PublicURL(c *gin.Context) string {
	protocol, domain := PublicAddress(c)
	return protocol + "://" + domain
}
