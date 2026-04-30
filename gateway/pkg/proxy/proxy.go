package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func NewServiceProxy(targetURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		target, err := url.Parse(targetURL)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("invalid service url: %s", targetURL)})
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(target)

		original := proxy.Director
		userID, hasUserID := c.Get("user_id")

		proxy.Director = func(req *http.Request) {
			original(req)

			req.Header.Del("Authorization")
			if hasUserID {
				if id, ok := userID.(uuid.UUID); ok {
					req.Header.Set("X-User-ID", id.String())
				}
			}
		}

		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
