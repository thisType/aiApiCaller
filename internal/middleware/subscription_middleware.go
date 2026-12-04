package middleware

import (
	"aiApiCaller/internal/repository"
	"context"
	"errors"
	"log"
	"net/http"
	"time"
	"uuid"

	"github.com/gin-gonic/gin"
)

func SubscriptionMiddleware(repo *repository.SubscriptionRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Authentication middleware must have set UserIDKey.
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

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		err = repo.CheckSubscription(ctx, userID)

		switch {
		case err == nil:
			c.Next()

		case errors.Is(err, repository.ErrNoSubscription),
			errors.Is(err, repository.ErrSubscriptionInactive),
			errors.Is(err, repository.ErrSubscriptionNotStarted),
			errors.Is(err, repository.ErrSubscriptionExpired):
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": err.Error(),
			})
			return

		default:
			log.Printf("subscription check failed for user %s: %v", userID, err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "subscription service unavailable",
			})
			return
		}
	}
}
