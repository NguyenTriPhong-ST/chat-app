package chat

// Message represents a chat message sent to clients
type Message struct {
	Content string `json:"content"` // Message text
	Time    int64  `json:"time"`    // Unix timestamp (seconds)
}
