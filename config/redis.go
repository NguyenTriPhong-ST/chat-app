package config

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func InitRedis() *redis.Client {
	// Create Redis client with default settings
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Redis server address
		Password: "",               // No password
		DB:       0,                // Default database
	})

	// Test Redis connection
	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		// Stop application if Redis is not available
		panic(fmt.Sprintf("Cannot connect to Redis: %v", err))
	}

	fmt.Println("Redis connected!")
	return rdb
}
