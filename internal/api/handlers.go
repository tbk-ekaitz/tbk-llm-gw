package api

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/auth"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/gateway"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/models"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/storage"
)

// Handlers holds all HTTP handlers
type Handlers struct {
	store      *storage.Storage
	openRouter *gateway.OpenRouterClient
}

// NewHandlers creates a new handlers instance
func NewHandlers(store *storage.Storage, openRouter *gateway.OpenRouterClient) *Handlers {
	return &Handlers{
		store:      store,
		openRouter: openRouter,
	}
}

// Health returns server health status
func (h *Handlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

// RegisterOrLogin handles account registration/login and API key generation
// POST /auth/key - Creates permanent key (first call creates account)
// POST /auth/key/volatile - Creates volatile key
func (h *Handlers) RegisterOrLogin(c *gin.Context) {
	var req models.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "invalid request body",
			Code:  400,
		})
		return
	}

	if req.Password == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "password is required",
			Code:  400,
		})
		return
	}

	// Get client's network base
	clientIP := c.ClientIP()
	networkBase, err := auth.GetNetworkBase(clientIP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to determine network",
			Code:    500,
			Details: err.Error(),
		})
		return
	}

	// Reload to sync with external changes (admin CLI deletions, etc.)
	if err := h.store.Reload(); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to sync storage",
			Code:    500,
			Details: err.Error(),
		})
		return
	}

	// Check if account exists
	account := h.store.GetAccount(networkBase)
	isNew := account == nil

	if isNew {
		// Create new account
		passwordHash, err := auth.HashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{
				Error:   "invalid password",
				Code:    400,
				Details: err.Error(),
			})
			return
		}

		account, err = h.store.CreateAccount(networkBase, passwordHash)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "failed to create account",
				Code:    500,
				Details: err.Error(),
			})
			return
		}
	} else {
		// Verify password for existing account
		if !auth.VerifyPassword(req.Password, account.PasswordHash) {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Error: "invalid password",
				Code:  401,
			})
			return
		}
	}

	// Generate new API key
	apiKey, err := auth.GenerateAPIKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error: "failed to generate API key",
			Code:  500,
		})
		return
	}

	// Determine if volatile or permanent
	isVolatile := c.Request.URL.Path == "/auth/key/volatile"

	key := models.APIKey{
		Key:        apiKey,
		Name:       req.KeyName,
		IsVolatile: isVolatile,
		CreatedAt:  time.Now(),
	}

	if isVolatile {
		if err := h.store.AddVolatileKey(networkBase, key); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "failed to create volatile key",
				Code:    500,
				Details: err.Error(),
			})
			return
		}
	} else {
		if err := h.store.SetPermanentKey(networkBase, key); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{
				Error:   "failed to create permanent key",
				Code:    500,
				Details: err.Error(),
			})
			return
		}
	}

	message := "API key created"
	if isNew {
		message = "Account created with API key"
	} else if !isVolatile {
		message = "Permanent API key replaced"
	}

	c.JSON(http.StatusOK, models.AuthResponse{
		APIKey:      apiKey,
		IsNew:       isNew,
		IsPermanent: !isVolatile,
		Message:     message,
	})
}

// GetAccountInfo returns account information
func (h *Handlers) GetAccountInfo(c *gin.Context) {
	account, exists := c.Get("account")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Error: "not authenticated",
			Code:  401,
		})
		return
	}

	c.JSON(http.StatusOK, account)
}

// RevokeKey revokes a specific API key
func (h *Handlers) RevokeKey(c *gin.Context) {
	keyToRevoke := c.Param("key")
	if keyToRevoke == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "key parameter is required",
			Code:  400,
		})
		return
	}

	// Verify the key belongs to the authenticated account
	account := c.MustGet("account").(*models.Account)
	currentKey := c.MustGet("api_key").(string)

	// Can't revoke the key you're using
	if keyToRevoke == currentKey {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error: "cannot revoke the key you're currently using",
			Code:  400,
		})
		return
	}

	// Check if key belongs to this account
	keyBelongsToAccount := false
	if account.PermanentKey != nil && account.PermanentKey.Key == keyToRevoke {
		keyBelongsToAccount = true
	}
	for _, k := range account.VolatileKeys {
		if k.Key == keyToRevoke {
			keyBelongsToAccount = true
			break
		}
	}

	if !keyBelongsToAccount {
		c.JSON(http.StatusForbidden, models.ErrorResponse{
			Error: "key does not belong to your account",
			Code:  403,
		})
		return
	}

	if err := h.store.RevokeAPIKey(keyToRevoke); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "failed to revoke key",
			Code:    500,
			Details: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "key revoked successfully",
	})
}

// ChatCompletion proxies chat completion requests to OpenRouter
func (h *Handlers) ChatCompletion(c *gin.Context) {
	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid request body",
			Code:    400,
			Details: err.Error(),
		})
		return
	}

	account := c.MustGet("account").(*models.Account)
	apiKey := c.MustGet("api_key").(string)

	// Handle streaming
	if req.Stream {
		h.handleStreamingResponse(c, &req, account)
		return
	}

	// Non-streaming request
	resp, err := h.openRouter.ChatCompletion(&req, account)
	if err != nil {
		c.JSON(http.StatusBadGateway, models.ErrorResponse{
			Error:   "upstream request failed",
			Code:    502,
			Details: err.Error(),
		})
		return
	}

	// Update usage statistics
	h.store.UpdateUsage(
		apiKey,
		int64(resp.Usage.PromptTokens),
		int64(resp.Usage.CompletionTokens),
		0, // TODO: Calculate cost based on model
	)

	c.JSON(http.StatusOK, resp)
}

func (h *Handlers) handleStreamingResponse(c *gin.Context, req *models.ChatRequest, account *models.Account) {
	body, err := h.openRouter.StreamChatCompletion(req, account)
	if err != nil {
		c.JSON(http.StatusBadGateway, models.ErrorResponse{
			Error:   "upstream request failed",
			Code:    502,
			Details: err.Error(),
		})
		return
	}
	defer body.Close()

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	// Stream the response
	c.Stream(func(w io.Writer) bool {
		buf := make([]byte, 1024)
		n, err := body.Read(buf)
		if err != nil {
			return false
		}
		w.Write(buf[:n])
		return true
	})
}

// ListModels returns available models from OpenRouter
func (h *Handlers) ListModels(c *gin.Context) {
	models, err := h.openRouter.ListModels()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error":   "failed to fetch models",
			"code":    502,
			"details": err.Error(),
		})
		return
	}

	c.Data(http.StatusOK, "application/json", models)
}
