package gateway

import (
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/models"
)

// Controller handles request filtering and modification
// This is a placeholder that will be expanded for rate limiting, content filtering, etc.
type Controller struct {
	// Future fields: rate limiters, content filters, spending limits, etc.
}

// NewController creates a new request controller
func NewController() *Controller {
	return &Controller{}
}

// Control processes a request and returns it (possibly modified) or nil if rejected
// Currently a placeholder that just passes through all requests
func (c *Controller) Control(req *models.ChatRequest, account *models.Account) *models.ChatRequest {
	// TODO: Future implementations:
	// - Rate limiting per account
	// - Spending limits
	// - Content filtering
	// - Model restrictions
	// - Token limits

	// For now, just pass through the request unchanged
	return req
}

// ControlResponse processes a response before returning to client
// Currently a placeholder
func (c *Controller) ControlResponse(resp *models.ChatResponse, account *models.Account) *models.ChatResponse {
	// TODO: Future implementations:
	// - Response filtering
	// - Usage tracking
	// - Cost calculation

	return resp
}
