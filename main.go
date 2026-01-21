package main

import (
	"chat-app/chat"
	"chat-app/config"
	"chat-app/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Redis connection
	rdb := config.InitRedis()

	// Create a new Hub and inject Redis dependency
	hub := chat.NewHub(rdb)

	// Run Hub in a separate goroutine
	go hub.Run()

	// Create Gin HTTP router with default middleware
	r := gin.Default()

	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) {
		handlers.WSHandler(hub, c)
	})

	// Start HTTP server on port 8080
	r.Run(":8080")
}
