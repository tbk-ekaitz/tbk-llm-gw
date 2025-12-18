package gateway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/tbk-ekaitz/tbk-llm-gw/internal/config"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/models"
)

// OpenRouterClient handles communication with OpenRouter API
type OpenRouterClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	controller *Controller
}

// NewOpenRouterClient creates a new OpenRouter client
func NewOpenRouterClient(cfg *config.Config) *OpenRouterClient {
	return &OpenRouterClient{
		apiKey:  cfg.OpenRouterAPIKey,
		baseURL: cfg.OpenRouterURL,
		httpClient: &http.Client{
			Timeout: 120 * time.Second, // LLM requests can be slow
		},
		controller: NewController(),
	}
}

// ChatCompletion sends a chat completion request to OpenRouter
func (c *OpenRouterClient) ChatCompletion(req *models.ChatRequest, account *models.Account) (*models.ChatResponse, error) {
	// Apply control (filtering, modification, etc.)
	controlledReq := c.controller.Control(req, account)
	if controlledReq == nil {
		return nil, fmt.Errorf("request rejected by controller")
	}

	// Marshal request
	body, err := json.Marshal(controlledReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequest("POST", c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("HTTP-Referer", "https://github.com/tbk-ekaitz/tbk-llm-gw")
	httpReq.Header.Set("X-Title", "TBK LLM Gateway")

	// Send request
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer httpResp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check for errors
	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenRouter error (status %d): %s", httpResp.StatusCode, string(respBody))
	}

	// Parse response
	var resp models.ChatResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Apply response control
	controlledResp := c.controller.ControlResponse(&resp, account)
	if controlledResp == nil {
		return nil, fmt.Errorf("response rejected by controller")
	}

	return controlledResp, nil
}

// StreamChatCompletion handles streaming responses (placeholder for future)
func (c *OpenRouterClient) StreamChatCompletion(req *models.ChatRequest, account *models.Account) (io.ReadCloser, error) {
	// Apply control
	controlledReq := c.controller.Control(req, account)
	if controlledReq == nil {
		return nil, fmt.Errorf("request rejected by controller")
	}

	controlledReq.Stream = true

	// Marshal request
	body, err := json.Marshal(controlledReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequest("POST", c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("HTTP-Referer", "https://github.com/tbk-ekaitz/tbk-llm-gw")
	httpReq.Header.Set("X-Title", "TBK LLM Gateway")

	// Send request
	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(httpResp.Body)
		httpResp.Body.Close()
		return nil, fmt.Errorf("OpenRouter error (status %d): %s", httpResp.StatusCode, string(body))
	}

	return httpResp.Body, nil
}

// ListModels fetches available models from OpenRouter
func (c *OpenRouterClient) ListModels() ([]byte, error) {
	httpReq, err := http.NewRequest("GET", c.baseURL+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer httpResp.Body.Close()

	return io.ReadAll(httpResp.Body)
}
