package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"longrunharness/internal/config"
)

type GenericJSONProvider struct {
	cfg    config.ProviderConfig
	client *http.Client
	url    string
	method string
	name   string
}

func NewGenericJSONProvider(cfg config.ProviderConfig) (*GenericJSONProvider, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" && strings.TrimSpace(cfg.BaseURL) == "" {
		return nil, fmt.Errorf("generic_json provider requires endpoint or base_url")
	}
	url := cfg.Endpoint
	if strings.TrimSpace(url) == "" {
		url = cfg.BaseURL
	}
	name := cfg.Name
	if strings.TrimSpace(name) == "" {
		name = "generic_json"
	}
	method := strings.ToUpper(strings.TrimSpace(cfg.Method))
	if method == "" {
		method = http.MethodPost
	}
	return &GenericJSONProvider{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.TimeoutDuration(),
		},
		url:    url,
		method: method,
		name:   name,
	}, nil
}

func (p *GenericJSONProvider) Name() string { return p.name }

func (p *GenericJSONProvider) Generate(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	body := copyMap(p.cfg.Body)
	if body == nil {
		body = map[string]any{}
	}

	messagePath := p.cfg.MessageFieldPath
	if strings.TrimSpace(messagePath) == "" {
		messagePath = "messages"
	}
	if err := setPath(body, messagePath, req.Messages); err != nil {
		return ChatResponse{}, fmt.Errorf("set message_field_path: %w", err)
	}
	if strings.TrimSpace(p.cfg.Model) != "" {
		if _, ok := body["model"]; !ok {
			body["model"] = p.cfg.Model
		}
	}
	if _, ok := body["temperature"]; !ok {
		body["temperature"] = valueOrDefault(req.Temperature, p.cfg.Temperature)
	}
	if _, ok := body["max_tokens"]; !ok && req.MaxOutputTokens > 0 {
		body["max_tokens"] = req.MaxOutputTokens
	}
	if req.ForceJSON {
		body["response_format"] = "json"
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return ChatResponse{}, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, p.method, p.url, bytes.NewReader(payload))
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

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return ChatResponse{}, fmt.Errorf("decode provider response: %w; raw=%s", err, string(raw))
	}

	textPath := p.cfg.ResponseTextPath
	if strings.TrimSpace(textPath) == "" {
		textPath = "choices.0.message.content"
	}
	textValue, err := getPath(decoded, textPath)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("read response_text_path=%q: %w", textPath, err)
	}

	idValue := ""
	if strings.TrimSpace(p.cfg.ResponseIDPath) != "" {
		if v, err := getPath(decoded, p.cfg.ResponseIDPath); err == nil {
			idValue = stringifyAny(v)
		}
	}

	return ChatResponse{
		ID:   idValue,
		Text: stringifyAny(textValue),
		Raw:  raw,
	}, nil
}

func copyMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	payload, _ := json.Marshal(in)
	var out map[string]any
	_ = json.Unmarshal(payload, &out)
	return out
}

func setPath(root map[string]any, path string, value any) error {
	parts := strings.Split(path, ".")
	current := root
	for i, part := range parts {
		if strings.TrimSpace(part) == "" {
			return fmt.Errorf("empty path component")
		}
		if i == len(parts)-1 {
			current[part] = value
			return nil
		}
		next, ok := current[part]
		if !ok {
			child := map[string]any{}
			current[part] = child
			current = child
			continue
		}
		child, ok := next.(map[string]any)
		if !ok {
			return fmt.Errorf("path component %q is not an object", part)
		}
		current = child
	}
	return nil
}

func getPath(value any, path string) (any, error) {
	current := value
	for _, part := range strings.Split(path, ".") {
		if strings.TrimSpace(part) == "" {
			return nil, fmt.Errorf("empty path component")
		}
		switch typed := current.(type) {
		case map[string]any:
			next, ok := typed[part]
			if !ok {
				return nil, fmt.Errorf("missing object key %q", part)
			}
			current = next
		case []any:
			idx, err := indexFromString(part)
			if err != nil {
				return nil, fmt.Errorf("path component %q is not an array index", part)
			}
			if idx < 0 || idx >= len(typed) {
				return nil, fmt.Errorf("array index %d out of range", idx)
			}
			current = typed[idx]
		default:
			return nil, fmt.Errorf("cannot descend into %T", current)
		}
	}
	return current, nil
}

func indexFromString(s string) (int, error) {
	var idx int
	_, err := fmt.Sscanf(s, "%d", &idx)
	return idx, err
}

func stringifyAny(v any) string {
	switch typed := v.(type) {
	case string:
		return typed
	case []any:
		chunks := make([]string, 0, len(typed))
		for _, part := range typed {
			switch p := part.(type) {
			case string:
				chunks = append(chunks, p)
			case map[string]any:
				if text, ok := p["text"].(string); ok {
					chunks = append(chunks, text)
				} else if content, ok := p["content"].(string); ok {
					chunks = append(chunks, content)
				} else {
					payload, _ := json.Marshal(p)
					chunks = append(chunks, string(payload))
				}
			default:
				payload, _ := json.Marshal(p)
				chunks = append(chunks, string(payload))
			}
		}
		return strings.Join(chunks, "")
	default:
		payload, _ := json.Marshal(v)
		return string(payload)
	}
}
