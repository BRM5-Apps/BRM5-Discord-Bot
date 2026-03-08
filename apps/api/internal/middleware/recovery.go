package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	apiresponse "github.com/faction-hub/api/pkg/response"
	"go.uber.org/zap"
)

func RecoveryMiddleware(log *zap.Logger, environment string) gin.HandlerFunc {
	isProd := environment == "prod" || environment == "production"

	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("panic recovered", zap.Any("panic", rec), zap.ByteString("stack", debug.Stack()))

				if isProd {
					apiresponse.Error(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
				} else {
					apiresponse.Error(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", fmt.Sprintf("panic: %v", rec))
				}
				c.Abort()
			}
		}()

		c.Next()
	}
}
