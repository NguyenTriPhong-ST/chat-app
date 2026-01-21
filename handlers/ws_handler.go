package handlers

import (
	"chat-app/chat"
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow all connections (for development)
		return true
	},
}

func WSHandler(hub *chat.Hub, c *gin.Context) {
	// Upgrade HTTP request to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	// Load chat history from Redis (last 50 messages)
	ctx := context.Background()
	messages, _ := hub.Redis.LRange(ctx, "chat:messages", 0, 49).Result()

	// Send old messages to client (oldest first)
	for i := len(messages) - 1; i >= 0; i-- {
		conn.WriteMessage(websocket.TextMessage, []byte(messages[i]))
	}

	// Generate unique user ID
	clientID := fmt.Sprintf("user_%d", time.Now().UnixNano())

	// Create new client instance
	client := &chat.Client{
		ID:   clientID,               // User identifier
		Hub:  hub,                    // Reference to Hub
		Conn: conn,                   // WebSocket connection
		Send: make(chan []byte, 256), // Outgoing message buffer
	}

	// Register client with the Hub
	client.Hub.Register <- client

	// Start read and write goroutines
	go client.WritePump()
	go client.ReadPump()
}
