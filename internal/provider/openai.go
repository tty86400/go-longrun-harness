package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"longrunharness/internal/config"
)

type OpenAICompatibleProvider struct {
	cfg    config.ProviderConfig
	client *http.Client
	url    string
	name   string
}

func NewOpenAICompatibleProvider(cfg config.ProviderConfig) (*OpenAICompatibleProvider, error) {
	url := strings.TrimRight(cfg.BaseURL, "/") + "/" + strings.TrimLeft(defaultString(cfg.ChatPath, "/v1/chat/completions"), "/")
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, fmt.Errorf("openai_compatible provider requires base_url")
	}
	name := cfg.Name
	if strings.TrimSpace(name) == "" {
		name = "openai_compatible"
	}
	return &OpenAICompatibleProvider{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.TimeoutDuration(),
		},
		url:  url,
		name: name,
	}, nil
}

func (p *OpenAICompatibleProvider) Name() string { return p.name }

func (p *OpenAICompatibleProvider) Generate(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	body := map[string]any{
		"model":       p.cfg.Model,
		"messages":    req.Messages,
		"temperature": valueOrDefault(req.Temperature, p.cfg.Temperature),
		"max_tokens":  valueOrDefaultInt(req.MaxOutputTokens, p.cfg.MaxOutputTokens),
		"stream":      false,
	}
	if p.cfg.JSONMode || req.ForceJSON {
		body["response_format"] = map[string]any{"type": "json_object"}
	}
	for k, v := range p.cfg.Headers {
		_ = k
		_ = v
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return ChatResponse{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(payload))
	if err != nil {
		return ChatResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	applyAuthHeaders(httpReq, p.cfg)
	for k, v := range p.cfg.Headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return ChatResponse{}, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return ChatResponse{}, err
	}
	if resp.StatusCode >= 300 {
		return ChatResponse{}, fmt.Errorf("provider %s HTTP %d: %s", p.name, resp.StatusCode, string(raw))
	}

	var decoded struct {
		ID      string `json:"id"`
		Choices []struct {
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return ChatResponse{}, fmt.Errorf("decode provider response: %w; raw=%s", err, string(raw))
	}
	if len(decoded.Choices) == 0 {
		return ChatResponse{}, fmt.Errorf("provider returned no choices")
	}

	text := extractContent(decoded.Choices[0].Message.Content)
	return ChatResponse{
		ID:           decoded.ID,
		Text:         text,
		FinishReason: decoded.Choices[0].FinishReason,
		Usage: Usage{
			PromptTokens:     decoded.Usage.PromptTokens,
			CompletionTokens: decoded.Usage.CompletionTokens,
			TotalTokens:      decoded.Usage.TotalTokens,
		},
		Raw: raw,
	}, nil
}

func applyAuthHeaders(req *http.Request, cfg config.ProviderConfig) {
	if strings.TrimSpace(cfg.APIKeyEnv) == "" {
		return
	}
	apiKey := os.Getenv(cfg.APIKeyEnv)
	if strings.TrimSpace(apiKey) == "" {
		return
	}
	header := defaultString(cfg.AuthHeader, "Authorization")
	prefix := cfg.AuthPrefix
	if header == "Authorization" && prefix == "" {
		prefix = "Bearer "
	}
	req.Header.Set(header, prefix+apiKey)
}

func defaultString(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func valueOrDefault(v, fallback float64) float64 {
	if v == 0 {
		return fallback
	}
	return v
}

func valueOrDefaultInt(v, fallback int) int {
	if v == 0 {
		return fallback
	}
	return v
}

func extractContent(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		return asString
	}

	var parts []map[string]any
	if err := json.Unmarshal(raw, &parts); err == nil {
		var chunks []string
		for _, part := range parts {
			if t, ok := part["text"].(string); ok {
				chunks = append(chunks, t)
				continue
			}
			if partType, ok := part["type"].(string); ok && strings.EqualFold(partType, "output_text") {
				if t, ok := part["text"].(string); ok {
					chunks = append(chunks, t)
				}
			}
		}
		return strings.Join(chunks, "")
	}
	return string(raw)
}

var _ = time.Second
