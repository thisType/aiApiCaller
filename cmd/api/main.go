package main

import (
	"aiApiCaller/internal/config"
	"aiApiCaller/internal/database"
	"aiApiCaller/internal/server"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/genai"
)

func main() {
	fmt.Println("App dropping ......")
	// read the enviroment
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Error reading the enviroment: %s", err.Error())
	}
	// update the database url
	db, err := database.ConnectToDatabase(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("Error connecting to the Postgres database! %s", err.Error())
	}
	// run migrations
	err = database.RunMigrations(db)
	if err != nil {
		log.Fatalf("Error running the Postgres migrations!%s", err.Error())
	}
	// seed the database
	err = database.RunMigrations(db)
	if err != nil {
		log.Fatalf("Error seeding the subscription plans! %s", err.Error())
	}

	ctx := context.Background()

	// connect to redist
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		// Client-level safety limits.
		DialTimeout:  2 * time.Second,
		ReadTimeout:  1 * time.Second,
		WriteTimeout: 1 * time.Second,

		// Apply per-request context deadlines to socket I/O.
		ContextTimeoutEnabled: true,
	})
	defer func() {
		err := rdb.Close()
		if err != nil {
			log.Fatalf("Error closing the Redis database! %s", err.Error())
		}
	}()

	result, err := rdb.Ping(ctx).Result()

	if !errors.Is(err, nil) {
		log.Fatalf("Error ping the database! %s", err.Error())
	}

	fmt.Printf("Redis says %v \n", result)

	// setup gemini client
	geminiClient, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:  cfg.Gemini_Api_Key,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatal("creating Gemini client:", err)
	}

	// setup server
	engine := server.GinRouter(db, cfg, rdb, geminiClient)

	err = engine.Run(":" + cfg.Port)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}

}
