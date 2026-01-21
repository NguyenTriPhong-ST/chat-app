package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// IncomingMessage wraps a message received from a client
type IncomingMessage struct {
	Client *Client // Sender client
	Data   []byte  // Raw message data
}

// Hub is the central coordinator of the chat system
type Hub struct {
	Clients    map[*Client]bool     // All connected clients
	Broadcast  chan IncomingMessage // Incoming messages from clients
	Register   chan *Client         // New client connections
	Unregister chan *Client         // Client disconnections
	Redis      *redis.Client        // Redis client (history, presence, rate limit)
}

// NewHub creates a new Hub instance
func NewHub(rdb *redis.Client) *Hub {
	// Clear old online users when server starts
	rdb.Del(context.Background(), "chat:online_users")

	return &Hub{
		Broadcast:  make(chan IncomingMessage),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Clients:    make(map[*Client]bool),
		Redis:      rdb,
	}
}

// Run starts the main Hub event loop
func (h *Hub) Run() {
	for {
		select {

		// --- Client connected ---
		case client := <-h.Register:
			h.Clients[client] = true

			// Track user online in Redis
			count := TrackUserOnline(h.Redis, client.ID)

			// Broadcast system message to all clients
			sysMsg := fmt.Sprintf(
				`{"type":"system", "content":"User joined", "count":%d}`,
				count,
			)
			for c := range h.Clients {
				c.Send <- []byte(sysMsg)
			}

		// --- Client disconnected ---
		case client := <-h.Unregister:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)

				// Track user offline in Redis
				count := TrackUserOffline(h.Redis, client.ID)

				// Broadcast system message
				sysMsg := fmt.Sprintf(
					`{"type":"system", "content":"User left", "count":%d}`,
					count,
				)
				for c := range h.Clients {
					c.Send <- []byte(sysMsg)
				}
			}

		// --- New message received ---
		case inbound := <-h.Broadcast:
			client := inbound.Client
			message := inbound.Data

			// Check rate limit for this user
			if !AllowMessage(h.Redis, client.ID) {
				// Send warning only to the spammer
				warning := `{"type":"system", "content":"You are sending messages too fast"}`
				select {
				case client.Send <- []byte(warning):
				default:
					close(client.Send)
					delete(h.Clients, client)
				}
				continue
			}

			// Wrap message with timestamp
			msgStruct := Message{
				Content: string(message),
				Time:    time.Now().Unix(),
			}
			jsonMsg, _ := json.Marshal(msgStruct)

			// Save message to Redis (chat history)
			ctx := context.Background()
			h.Redis.LPush(ctx, "chat:messages", jsonMsg)
			h.Redis.LTrim(ctx, "chat:messages", 0, 49) // Keep last 50 messages

			// Broadcast message to all connected clients
			for c := range h.Clients {
				select {
				case c.Send <- jsonMsg:
				default:
					close(c.Send)
					delete(h.Clients, c)
				}
			}
		}
	}
}
