package server

import (
	"aiApiCaller/internal/config"
	"aiApiCaller/internal/handlers"
	"aiApiCaller/internal/middleware"
	ratelimit "aiApiCaller/internal/ratelimiter"
	"aiApiCaller/internal/repository"
	"aiApiCaller/internal/services"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"google.golang.org/genai"
	"gorm.io/gorm"
)

func GinRouter(db *gorm.DB, cfg *config.Config, redisClient *redis.Client, genAiClient *genai.Client) *gin.Engine {

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:4200",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"Idempotency-Key",
		},
		MaxAge: 12 * time.Hour,
	}))

	userRepo := repository.GetUserRepo(db)
	userService := services.GetUserService(userRepo)
	userHandler := handlers.GetSignInHandler(userService, cfg.JwtSecret, cfg.Audience,
		cfg.Issuerer)

	r.POST("/register", userHandler.Register)
	r.POST("/login", userHandler.Login)

	subscriptionRepo := repository.GetSubscriptionRepo(db, redisClient)
	subscriptionService := services.GetSubscriptionService(subscriptionRepo)
	subscriptionHandler := handlers.GetSubscriptonHandler(subscriptionService)
	authMiddleware := middleware.AuthMiddleware(cfg.JwtSecret, cfg.Audience, cfg.Audience)

	subscription := r.Group("/subscription")
	subscription.Use(authMiddleware)
	{
		subscription.POST("/create", subscriptionHandler.Create)
		subscription.GET("/plans", subscriptionHandler.Plans)
	}

	aiApiRepo := repository.GetAiApiRepo(db, cfg.ApiModel, genAiClient)
	aiApiService := services.GetAiRequestService(aiApiRepo)
	aiApiHandler := handlers.GetAiApiHandler(aiApiService)

	subscriptionMiddleware := middleware.SubscriptionMiddleware(subscriptionRepo)
	// rate limiter
	limiter := &ratelimit.Limiter{
		Redis:  redisClient,
		Limit:  10,
		Window: time.Minute,
	}
	rateLimiterMiddleware := middleware.RateLimitMiddleware(limiter)

	aiGroup := r.Group("ai")
	aiGroup.Use(subscriptionMiddleware)
	aiGroup.Use(rateLimiterMiddleware)

	{
		aiGroup.POST("/gemini", aiApiHandler.PromptAi)
	}

	return r
}
