package models

import (
	"time"
)

// Account represents a user account tied to a local IP
type Account struct {
	ID             string    `json:"id"`
	IPNetwork      string    `json:"ip_network"`      // Base IP for the /24 network
	PasswordHash   string    `json:"-"`               // Never expose in JSON
	PermanentKey   *APIKey   `json:"permanent_key"`   // One permanent key per account
	VolatileKeys   []APIKey  `json:"volatile_keys"`   // Multiple volatile keys
	TotalSpent     float64   `json:"total_spent"`     // Total spending in USD
	CreatedAt      time.Time `json:"created_at"`
	LastAccessedAt time.Time `json:"last_accessed_at"`
}

// APIKey represents an API key (volatile or permanent)
type APIKey struct {
	Key       string    `json:"key"`
	Name      string    `json:"name,omitempty"`
	IsVolatile bool     `json:"is_volatile"`
	CreatedAt time.Time `json:"created_at"`
	LastUsed  time.Time `json:"last_used"`
	Usage     Usage     `json:"usage"`
}

// Usage tracks API usage statistics
type Usage struct {
	RequestCount   int64   `json:"request_count"`
	TokensIn       int64   `json:"tokens_in"`
	TokensOut      int64   `json:"tokens_out"`
	TotalCost      float64 `json:"total_cost"`
}

// ChatRequest represents an OpenRouter-compatible chat request
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Stream      bool          `json:"stream,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
	// Add more fields as needed
}

// ChatMessage represents a single message in a chat
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse represents an OpenRouter-compatible response
type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// AuthRequest for creating/authenticating accounts
type AuthRequest struct {
	Password string `json:"password"`
	KeyName  string `json:"key_name,omitempty"` // Optional name for the key
}

// AuthResponse returned after successful authentication
type AuthResponse struct {
	APIKey      string `json:"api_key"`
	IsNew       bool   `json:"is_new"`       // True if account was just created
	IsPermanent bool   `json:"is_permanent"`
	Message     string `json:"message"`
}

// ErrorResponse for API errors
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}
