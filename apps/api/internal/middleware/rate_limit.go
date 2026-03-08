package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	limiter "github.com/ulule/limiter/v3"
	memory "github.com/ulule/limiter/v3/drivers/store/memory"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

func RateLimitMiddleware() gin.HandlerFunc {
	store := memory.NewStore()
	authEndpoints := limiter.New(store, limiter.Rate{Period: time.Minute, Limit: 10})
	authenticated := limiter.New(store, limiter.Rate{Period: time.Minute, Limit: 100})
	anonymous := limiter.New(store, limiter.Rate{Period: time.Minute, Limit: 20})

	return func(c *gin.Context) {
		var selected *limiter.Limiter
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/auth") {
			selected = authEndpoints
		} else if _, ok := c.Get("user_id"); ok {
			selected = authenticated
		} else {
			selected = anonymous
		}

		key := c.ClientIP()
		if uid, ok := c.Get("user_id"); ok {
			if s, cast := uid.(string); cast && s != "" {
				key = "user:" + s
			}
		}

		res, err := selected.Get(context.Background(), key)
		if err != nil {
			apiresponse.Error(c, http.StatusInternalServerError, "RATE_LIMITER_ERROR", "rate limiter unavailable")
			c.Abort()
			return
		}

		c.Header("X-RateLimit-Remaining", strconv.FormatInt(res.Remaining, 10))
		if res.Reached {
			retryAfter := int(res.Reset / int64(time.Second))
			if retryAfter < 1 {
				retryAfter = 1
			}
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			apiresponse.Error(c, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many requests")
			c.Abort()
			return
		}

		c.Next()
	}
}
