package chat

import (
	"github.com/gorilla/websocket"
)

type Client struct {
	ID   string          // Unique user ID
	Hub  *Hub            // Reference to the central Hub
	Conn *websocket.Conn // WebSocket connection
	Send chan []byte     // Outgoing message channel
}

func (c *Client) ReadPump() {
	// Ensure client is unregistered and connection closed on exit
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		// Read message from WebSocket
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			// Exit loop when client disconnects
			break
		}

		// Send message to Hub with sender information
		c.Hub.Broadcast <- IncomingMessage{
			Client: c,
			Data:   message,
		}
	}
}

func (c *Client) WritePump() {
	// Close connection when write loop ends
	defer func() {
		c.Conn.Close()
	}()

	for {
		select {
		// Receive message from Hub
		case message, ok := <-c.Send:
			if !ok {
				// Hub closed the channel
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Write message to WebSocket
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Close writer to flush message
			if err := w.Close(); err != nil {
				return
			}
		}
	}
}
