package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ecommerce/backend/internal/user-service/config"
	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client

// ConnectRedis establishes Redis connection
func ConnectRedis(config *config.Config) error {
	RedisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", config.Redis.Host, config.Redis.Port),
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test connection
	if err := RedisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Redis connected successfully")
	return nil
}

// CloseRedis closes Redis connection
func CloseRedis() error {
	if RedisClient != nil {
		return RedisClient.Close()
	}
	return nil
}

// HealthCheckRedis checks Redis health
func HealthCheckRedis() error {
	if RedisClient == nil {
		return fmt.Errorf("Redis not connected")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return RedisClient.Ping(ctx).Err()
}
