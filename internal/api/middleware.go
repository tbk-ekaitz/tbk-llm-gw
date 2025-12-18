package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/auth"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/storage"
)

// AuthMiddleware validates API keys for protected endpoints
func AuthMiddleware(store *storage.Storage) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get API key from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing Authorization header",
				"code":  401,
			})
			c.Abort()
			return
		}

		// Support "Bearer <key>" format
		apiKey := strings.TrimPrefix(authHeader, "Bearer ")
		if apiKey == authHeader {
			// Try without Bearer prefix
			apiKey = authHeader
		}

		// Validate API key
		account := store.GetAccountByAPIKey(apiKey)
		if account == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid API key",
				"code":  401,
			})
			c.Abort()
			return
		}

		// Store account in context for handlers
		c.Set("account", account)
		c.Set("api_key", apiKey)

		c.Next()
	}
}

// LocalNetworkMiddleware restricts access to local network only
func LocalNetworkMiddleware(allowedNetwork string) gin.HandlerFunc {
	return func(c *gin.Context) {
		clientIP := c.ClientIP()

		// Allow localhost for development
		if clientIP == "127.0.0.1" || clientIP == "::1" {
			c.Next()
			return
		}

		// Check if IP is in allowed network
		allowed, err := auth.IsIPInNetwork(clientIP, allowedNetwork)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "failed to validate IP",
				"code":    500,
				"details": err.Error(),
			})
			c.Abort()
			return
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "access denied: not in allowed network",
				"code":    403,
				"details": "only local network access is permitted",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequestLogger logs incoming requests
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Log before request
		path := c.Request.URL.Path
		method := c.Request.Method
		clientIP := c.ClientIP()

		c.Next()

		// Log after request
		status := c.Writer.Status()
		gin.DefaultWriter.Write([]byte(
			method + " " + path + " " + clientIP + " -> " + http.StatusText(status) + "\n",
		))
	}
}
