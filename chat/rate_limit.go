package chat

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func AllowMessage(rdb *redis.Client, userID string) bool {
	ctx := context.Background()

	// Redis key for rate limiting this user
	key := fmt.Sprintf("chat:rate_limit:%s", userID)

	// Increase message counter
	count, err := rdb.Incr(ctx, key).Result()
	if err != nil {
		// Allow message if Redis fails (fail-safe)
		fmt.Println("Redis error:", err)
		return true
	}

	// Set expiration on first message
	if count == 1 {
		rdb.Expire(ctx, key, 10*time.Second)
	}

	// Block user if limit exceeded
	if count > 5 {
		return false
	}

	return true
}
