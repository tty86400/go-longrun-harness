package provider

import (
	"context"
	"fmt"
	"strings"

	"longrunharness/internal/config"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Messages        []Message
	Temperature     float64
	MaxOutputTokens int
	ForceJSON       bool
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens,omitempty"`
	CompletionTokens int `json:"completion_tokens,omitempty"`
	TotalTokens      int `json:"total_tokens,omitempty"`
}

type ChatResponse struct {
	ID           string `json:"id,omitempty"`
	Text         string `json:"text"`
	FinishReason string `json:"finish_reason,omitempty"`
	Usage        Usage  `json:"usage,omitempty"`
	Raw          []byte `json:"raw,omitempty"`
}

type Provider interface {
	Name() string
	Generate(ctx context.Context, req ChatRequest) (ChatResponse, error)
}

func New(cfg config.ProviderConfig) (Provider, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Kind)) {
	case "openai_compatible", "openai-compatible", "openai":
		return NewOpenAICompatibleProvider(cfg)
	case "generic_json", "generic-json":
		return NewGenericJSONProvider(cfg)
	case "mock":
		return NewMockProvider(cfg)
	default:
		return nil, fmt.Errorf("unsupported provider kind: %s", cfg.Kind)
	}
}
