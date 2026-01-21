package chat

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func TrackUserOnline(rdb *redis.Client, userID string) int64 {
	ctx := context.Background()

	// Add user ID to Redis Set (online users)
	rdb.SAdd(ctx, "chat:online_users", userID)

	// Get total number of online users
	count, _ := rdb.SCard(ctx, "chat:online_users").Result()

	fmt.Printf("User online: %s | Total: %d\n", userID, count)
	return count
}

func TrackUserOffline(rdb *redis.Client, userID string) int64 {
	ctx := context.Background()

	// Remove user ID from Redis Set
	rdb.SRem(ctx, "chat:online_users", userID)

	// Get total number of online users
	count, _ := rdb.SCard(ctx, "chat:online_users").Result()

	fmt.Printf("User offline: %s | Total: %d\n", userID, count)
	return count
}
