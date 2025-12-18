package api

import (
	"github.com/gin-gonic/gin"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/config"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/gateway"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/storage"
)

// SetupRouter configures the Gin router with all routes
func SetupRouter(cfg *config.Config, store *storage.Storage, openRouter *gateway.OpenRouterClient) *gin.Engine {
	router := gin.Default()

	// Global middleware
	router.Use(RequestLogger())
	router.Use(LocalNetworkMiddleware(cfg.AllowedNetwork))

	handlers := NewHandlers(store, openRouter)

	// Public routes (still require local network)
	router.GET("/health", handlers.Health)

	// Auth routes - use POST to protect credentials
	auth := router.Group("/auth")
	{
		// POST /auth/key - Create/replace permanent key (creates account if new)
		auth.POST("/key", handlers.RegisterOrLogin)
		// POST /auth/key/volatile - Create volatile key
		auth.POST("/key/volatile", handlers.RegisterOrLogin)
	}

	// Protected routes (require API key)
	api := router.Group("/v1")
	api.Use(AuthMiddleware(store))
	{
		// Account management
		api.GET("/account", handlers.GetAccountInfo)
		api.DELETE("/keys/:key", handlers.RevokeKey)

		// OpenRouter proxy (OpenAI-compatible API)
		api.POST("/chat/completions", handlers.ChatCompletion)
		api.GET("/models", handlers.ListModels)
	}

	return router
}
