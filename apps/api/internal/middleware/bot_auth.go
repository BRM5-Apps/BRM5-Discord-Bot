package middleware

import (
	"crypto/subtle"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

func BotAuthMiddleware() gin.HandlerFunc {
	expected := os.Getenv("BOT_API_KEY")
	return func(c *gin.Context) {
		provided := c.GetHeader("X-API-Key")
		if expected == "" || provided == "" {
			apiresponse.Error(c, http.StatusUnauthorized, "BOT_API_KEY_INVALID", "invalid bot api key")
			c.Abort()
			return
		}

		if subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			apiresponse.Error(c, http.StatusUnauthorized, "BOT_API_KEY_INVALID", "invalid bot api key")
			c.Abort()
			return
		}

		c.Set("is_bot", true)
		c.Next()
	}
}
