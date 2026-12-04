package middleware

import (
	ratelimit "aiApiCaller/internal/ratelimiter"
	"context"
	"log"
	"net/http"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
)

func RateLimitMiddleware(limiter *ratelimit.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDString, ok := GetUserID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			return
		}

		userID, err := uuid.Parse(userIDString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authenticated user",
			})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
		defer cancel()

		allowed, err := limiter.Allow(ctx, userID)
		if err != nil {
			// Fail closed: don't call Gemini when the limit cannot be checked.
			log.Printf("rate limit check failed for user %s: %v", userID, err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "rate limiter unavailable",
			})
			return
		}

		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded; try again later",
			})
			return
		}

		c.Next()
	}
}
