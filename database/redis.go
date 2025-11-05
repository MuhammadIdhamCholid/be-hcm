package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"hcmosi-backend/config"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

func ConnectRedis() {
	cfg := config.Cfg

	addr := fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort)

	RedisClient = redis.NewClient(&redis.Options{
		Addr:        addr,
		Password:    cfg.RedisPass, 
		DB:          0,             
		ReadTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := RedisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping failed: %v", err)
	}

	fmt.Println("✅ Redis initialized successfully")
}
